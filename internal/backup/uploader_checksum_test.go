package backup

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"hash/crc64"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type storedObject struct {
	body     []byte
	metadata map[string]string
	crc64    *string
	ckType   types.ChecksumType
}

type multipartState struct {
	bucket   string
	key      string
	metadata map[string]string
	parts    map[int32][]byte
}

type fakeS3 struct {
	mu        sync.Mutex
	objects   map[string]storedObject
	putAlgos  []string
	uploads   map[string]*multipartState
	partCalls int
	// hooks to simulate corruption
	headSizeOverride *int64
	headSHAOverride  *string
	omitChecksum     bool
	omitSHA          bool
	wrongChecksum    bool
	rejectCRC64      bool
	// storedCRCOverride makes S3 store (and report on upload and Head) this
	// CRC64NVME instead of the one of the uploaded bytes.
	storedCRCOverride *string
	// tamperGet corrupts the bytes GetObject returns for dump (non-sidecar) keys.
	tamperGet bool
	getCalls  map[string]int
}

// crc64NVMEOf returns the base64 CRC64NVME of b, as S3 reports it.
func crc64NVMEOf(b []byte) string {
	h := crc64.New(crc64NVME)
	_, _ = h.Write(b)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func (f *fakeS3) storedCRC(body []byte) *string {
	if f.storedCRCOverride != nil {
		return aws.String(*f.storedCRCOverride)
	}
	return aws.String(crc64NVMEOf(body))
}

func newFakeS3() *fakeS3 {
	return &fakeS3{
		objects:  map[string]storedObject{},
		uploads:  map[string]*multipartState{},
		getCalls: map[string]int{},
	}
}

func (f *fakeS3) PutObject(
	_ context.Context,
	in *s3.PutObjectInput,
	_ ...func(*s3.Options),
) (*s3.PutObjectOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.rejectCRC64 && in.ChecksumAlgorithm == types.ChecksumAlgorithmCrc64nvme {
		return nil, fmt.Errorf(
			"operation error S3: PutObject, StatusCode: 400, " +
				"api error InvalidRequest: checksum CRC64NVME not supported",
		)
	}
	body, err := io.ReadAll(in.Body)
	if err != nil {
		return nil, err
	}
	f.putAlgos = append(f.putAlgos, string(in.ChecksumAlgorithm))
	crc := f.storedCRC(body)
	if f.omitChecksum {
		crc = nil
	}
	meta := map[string]string{}
	for k, v := range in.Metadata {
		meta[k] = v
	}
	f.objects[aws.ToString(in.Key)] = storedObject{
		body: body, metadata: meta, crc64: crc, ckType: types.ChecksumTypeFullObject,
	}
	return &s3.PutObjectOutput{ChecksumCRC64NVME: crc, ChecksumType: types.ChecksumTypeFullObject}, nil
}

func (f *fakeS3) HeadObject(
	_ context.Context,
	in *s3.HeadObjectInput,
	_ ...func(*s3.Options),
) (*s3.HeadObjectOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	obj, ok := f.objects[aws.ToString(in.Key)]
	if !ok {
		return nil, fmt.Errorf("NoSuchKey")
	}
	size := int64(len(obj.body))
	if f.headSizeOverride != nil {
		size = *f.headSizeOverride
	}
	meta := map[string]string{}
	for k, v := range obj.metadata {
		meta[k] = v
	}
	if f.headSHAOverride != nil {
		meta[SHA256MetadataKey] = *f.headSHAOverride
	}
	if f.omitSHA {
		delete(meta, SHA256MetadataKey)
	}
	crc := obj.crc64
	if f.wrongChecksum {
		crc = aws.String("different-checksum")
	}
	if f.omitChecksum {
		crc = nil
	}
	return &s3.HeadObjectOutput{
		ContentLength:     aws.Int64(size),
		Metadata:          meta,
		ChecksumCRC64NVME: crc,
		ChecksumType:      obj.ckType,
	}, nil
}

func (f *fakeS3) GetObject(
	_ context.Context,
	in *s3.GetObjectInput,
	_ ...func(*s3.Options),
) (*s3.GetObjectOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	obj, ok := f.objects[aws.ToString(in.Key)]
	if !ok {
		return nil, fmt.Errorf("NoSuchKey")
	}
	f.getCalls[aws.ToString(in.Key)]++
	body := obj.body
	if f.tamperGet && !strings.HasSuffix(aws.ToString(in.Key), SidecarSuffix) {
		body = append(append([]byte{}, body...), 'X')
	}
	return &s3.GetObjectOutput{
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: aws.Int64(int64(len(obj.body))),
		Metadata:      obj.metadata,
	}, nil
}

func (f *fakeS3) DeleteObject(
	_ context.Context,
	in *s3.DeleteObjectInput,
	_ ...func(*s3.Options),
) (*s3.DeleteObjectOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.objects, aws.ToString(in.Key))
	return &s3.DeleteObjectOutput{}, nil
}

func (f *fakeS3) ListObjectsV2(
	_ context.Context,
	in *s3.ListObjectsV2Input,
	_ ...func(*s3.Options),
) (*s3.ListObjectsV2Output, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var contents []types.Object
	for k, v := range f.objects {
		if prefix := aws.ToString(in.Prefix); prefix != "" && !strings.HasPrefix(k, prefix) {
			continue
		}
		k2 := k
		contents = append(contents, types.Object{Key: &k2, Size: aws.Int64(int64(len(v.body)))})
	}
	return &s3.ListObjectsV2Output{Contents: contents}, nil
}

func (f *fakeS3) CreateMultipartUpload(
	_ context.Context,
	in *s3.CreateMultipartUploadInput,
	_ ...func(*s3.Options),
) (*s3.CreateMultipartUploadOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.rejectCRC64 && in.ChecksumAlgorithm == types.ChecksumAlgorithmCrc64nvme {
		return nil, fmt.Errorf(
			"operation error S3: CreateMultipartUpload, StatusCode: 400, " +
				"api error InvalidRequest: checksum CRC64NVME not supported",
		)
	}
	id := fmt.Sprintf("upload-%d", len(f.uploads)+1)
	meta := map[string]string{}
	for k, v := range in.Metadata {
		meta[k] = v
	}
	f.uploads[id] = &multipartState{
		bucket:   aws.ToString(in.Bucket),
		key:      aws.ToString(in.Key),
		metadata: meta,
		parts:    map[int32][]byte{},
	}
	return &s3.CreateMultipartUploadOutput{UploadId: aws.String(id)}, nil
}

func (f *fakeS3) UploadPart(
	_ context.Context,
	in *s3.UploadPartInput,
	_ ...func(*s3.Options),
) (*s3.UploadPartOutput, error) {
	body, err := io.ReadAll(in.Body)
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	up, ok := f.uploads[aws.ToString(in.UploadId)]
	if !ok {
		return nil, fmt.Errorf("NoSuchUpload")
	}
	if f.rejectCRC64 && in.ChecksumAlgorithm == types.ChecksumAlgorithmCrc64nvme {
		return nil, fmt.Errorf(
			"operation error S3: UploadPart, StatusCode: 400, " +
				"api error InvalidRequest: checksum CRC64NVME not supported",
		)
	}
	up.parts[aws.ToInt32(in.PartNumber)] = body
	f.partCalls++
	etag := fmt.Sprintf("etag-%d", aws.ToInt32(in.PartNumber))
	return &s3.UploadPartOutput{
		ETag:              aws.String(etag),
		ChecksumCRC64NVME: aws.String("fake-mpu-part-crc"),
	}, nil
}

func (f *fakeS3) CompleteMultipartUpload(
	_ context.Context,
	in *s3.CompleteMultipartUploadInput,
	_ ...func(*s3.Options),
) (*s3.CompleteMultipartUploadOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	up, ok := f.uploads[aws.ToString(in.UploadId)]
	if !ok {
		return nil, fmt.Errorf("NoSuchUpload")
	}
	nums := make([]int, 0, len(up.parts))
	for n := range up.parts {
		nums = append(nums, int(n))
	}
	sort.Ints(nums)
	var body []byte
	for _, n := range nums {
		body = append(body, up.parts[int32(n)]...)
	}
	crc := f.storedCRC(body)
	f.objects[up.key] = storedObject{
		body: body, metadata: up.metadata, crc64: crc, ckType: types.ChecksumTypeFullObject,
	}
	delete(f.uploads, aws.ToString(in.UploadId))
	return &s3.CompleteMultipartUploadOutput{
		Bucket:            aws.String(up.bucket),
		Key:               aws.String(up.key),
		ChecksumCRC64NVME: crc,
		ChecksumType:      types.ChecksumTypeFullObject,
	}, nil
}

func (f *fakeS3) AbortMultipartUpload(
	_ context.Context,
	in *s3.AbortMultipartUploadInput,
	_ ...func(*s3.Options),
) (*s3.AbortMultipartUploadOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.uploads, aws.ToString(in.UploadId))
	return &s3.AbortMultipartUploadOutput{}, nil
}

func writeTempFile(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dump")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestUploadStoresSHA256AndVerifies(t *testing.T) {
	fake := newFakeS3()
	u := NewS3UploaderWithClient("b", fake)
	local := writeTempFile(t, "dump-bytes")

	size, err := u.Upload(context.Background(), local, "logical/app.dump")
	if err != nil {
		t.Fatal(err)
	}
	if size != int64(len("dump-bytes")) {
		t.Fatalf("size %d", size)
	}

	main, ok := fake.objects["logical/app.dump"]
	if !ok {
		t.Fatal("main object missing")
	}
	wantSHA, _, _ := ComputeFileSHA256Hex(local)
	if main.metadata[SHA256MetadataKey] != wantSHA {
		t.Fatalf("metadata sha %q, want %q", main.metadata[SHA256MetadataKey], wantSHA)
	}
	if len(fake.putAlgos) == 0 || fake.putAlgos[0] != string(types.ChecksumAlgorithmCrc64nvme) {
		t.Fatalf("checksum algorithms %v, want CRC64NVME first", fake.putAlgos)
	}

	sidecar, ok := fake.objects["logical/app.dump.sha256"]
	if !ok {
		t.Fatal("sidecar missing")
	}
	parsed, err := ParseSidecar(sidecar.body)
	if err != nil {
		t.Fatal(err)
	}
	if parsed != wantSHA {
		t.Fatalf("sidecar sha %q, want %q", parsed, wantSHA)
	}
}

func TestUploadFailsOnSizeMismatch(t *testing.T) {
	fake := newFakeS3()
	wrong := int64(1)
	fake.headSizeOverride = &wrong
	u := NewS3UploaderWithClient("b", fake)
	local := writeTempFile(t, "data")

	_, err := u.Upload(context.Background(), local, "k.dump")
	if err == nil || !strings.Contains(err.Error(), "size mismatch") {
		t.Fatalf("expected size mismatch, got %v", err)
	}
	if _, ok := fake.objects["k.dump"]; ok {
		t.Fatal("corrupt main object should be deleted")
	}
	if _, ok := fake.objects["k.dump.sha256"]; ok {
		t.Fatal("corrupt sidecar should be deleted")
	}
}

func TestUploadFailsWhenSHAMetadataMissing(t *testing.T) {
	fake := newFakeS3()
	fake.omitSHA = true
	u := NewS3UploaderWithClient("b", fake)
	local := writeTempFile(t, "data")

	// omitSHA affects HeadObject metadata, but PutObject stores metadata;
	// simulate S3 stripping metadata by clearing after upload via hook:
	// easiest: set omitSHA so Head returns no sha.
	if _, err := u.Upload(context.Background(), local, "k.dump"); err == nil || !strings.Contains(err.Error(), "sha256") {
		t.Fatalf("expected sha256 error, got %v", err)
	}
}

func TestDownloadVerifiesSHA256(t *testing.T) {
	fake := newFakeS3()
	u := NewS3UploaderWithClient("b", fake)
	local := writeTempFile(t, "restore-me")
	if _, err := u.Upload(context.Background(), local, "a.dump"); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "out.dump")
	n, err := u.Download(context.Background(), "a.dump", dest)
	if err != nil {
		t.Fatal(err)
	}
	if n != int64(len("restore-me")) {
		t.Fatalf("downloaded %d", n)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "restore-me" {
		t.Fatalf("content %q", got)
	}
}

func TestDownloadRejectsTamperedContent(t *testing.T) {
	fake := newFakeS3()
	u := NewS3UploaderWithClient("b", fake)
	local := writeTempFile(t, "original")
	if _, err := u.Upload(context.Background(), local, "a.dump"); err != nil {
		t.Fatal(err)
	}
	// Tamper stored bytes without updating metadata/sidecar.
	obj := fake.objects["a.dump"]
	obj.body = []byte("tampered")
	fake.objects["a.dump"] = obj

	dest := filepath.Join(t.TempDir(), "out.dump")
	if _, err := u.Download(context.Background(), "a.dump", dest); err == nil || !strings.Contains(err.Error(), "sha256") {
		t.Fatalf("expected sha256 mismatch, got %v", err)
	}
}

func TestUploadFallsBackWhenCRC64Unsupported(t *testing.T) {
	fake := newFakeS3()
	fake.rejectCRC64 = true
	u := NewS3UploaderWithClient("b", fake)
	local := writeTempFile(t, "old-ceph-data")

	size, err := u.Upload(context.Background(), local, "k.dump")
	if err != nil {
		t.Fatalf("fallback upload should succeed, got %v", err)
	}
	if size != int64(len("old-ceph-data")) {
		t.Fatalf("size %d", size)
	}
	main, ok := fake.objects["k.dump"]
	if !ok {
		t.Fatal("main object missing after fallback")
	}
	wantSHA, _, _ := ComputeFileSHA256Hex(local)
	if main.metadata[SHA256MetadataKey] != wantSHA {
		t.Fatalf("metadata sha %q, want %q", main.metadata[SHA256MetadataKey], wantSHA)
	}
	if _, ok := fake.objects["k.dump.sha256"]; !ok {
		t.Fatal("sidecar missing after fallback")
	}
}

func TestIsChecksumUnsupportedError(t *testing.T) {
	unsupported := []string{
		"operation error S3: PutObject, StatusCode: 400, " +
			"api error InvalidRequest: checksum CRC64NVME not supported",
		"api error NotImplemented: checksum not implemented",
		"XAmzContentSHA256Mismatch: UnknownError",
	}
	for _, msg := range unsupported {
		if !isChecksumUnsupportedError(fmt.Errorf("%s", msg)) {
			t.Fatalf("should be unsupported: %q", msg)
		}
	}
	corrupt := []string{
		"BadDigest: The CRC64NVME you specified did not match the calculated checksum",
		"ChecksumMismatch: checksum mismatch",
	}
	for _, msg := range corrupt {
		if isChecksumUnsupportedError(fmt.Errorf("%s", msg)) {
			t.Fatalf("corruption must not fallback: %q", msg)
		}
	}
}

func TestUploadMultipartLargeFile(t *testing.T) {
	fake := newFakeS3()
	//nolint:staticcheck // manager supports CRC64NVME, transfermanager does not
	u := NewS3UploaderWithClient("b", fake, func(u *manager.Uploader) {
		u.PartSize = 5 * 1024 * 1024
	})
	const size = 6 * 1024 * 1024
	path := filepath.Join(t.TempDir(), "big.dump")
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), size), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := u.Upload(context.Background(), path, "big/app.dump")
	if err != nil {
		t.Fatal(err)
	}
	if got != size {
		t.Fatalf("size %d, want %d", got, size)
	}
	if fake.partCalls < 2 {
		t.Fatalf("expected multipart with >=2 parts, got %d UploadPart calls", fake.partCalls)
	}
	stored, ok := fake.objects["big/app.dump"]
	if !ok {
		t.Fatal("multipart object missing")
	}
	if int64(len(stored.body)) != size {
		t.Fatalf("stored size %d, want %d", len(stored.body), size)
	}
	wantSHA, _, _ := ComputeFileSHA256Hex(path)
	if stored.metadata[SHA256MetadataKey] != wantSHA {
		t.Fatalf("metadata sha mismatch")
	}
	if _, ok := fake.objects["big/app.dump.sha256"]; !ok {
		t.Fatal("sidecar missing for multipart upload")
	}
}

func TestUploadFailsOnLocalCRCMismatch(t *testing.T) {
	fake := newFakeS3()
	// S3 reports the same CRC on upload and Head, but not the local one.
	fake.storedCRCOverride = aws.String(crc64NVMEOf([]byte("other-bytes")))
	u := NewS3UploaderWithClient("b", fake)

	_, err := u.Upload(context.Background(), writeTempFile(t, "dump-bytes"), "logical/app.dump")
	if err == nil || !strings.Contains(err.Error(), "crc64nvme mismatch") || !strings.Contains(err.Error(), "local") {
		t.Fatalf("expected local crc64nvme mismatch, got %v", err)
	}
	if _, ok := fake.objects["logical/app.dump"]; ok {
		t.Fatal("mismatching main object not deleted")
	}
	if _, ok := fake.objects["logical/app.dump.sha256"]; ok {
		t.Fatal("mismatching sidecar not deleted")
	}
}

func TestUploadVerifiesLocalCRC(t *testing.T) {
	fake := newFakeS3()
	u := NewS3UploaderWithClient("b", fake)
	if !u.verifyLocalCRC {
		t.Fatal("local crc verification disabled by default")
	}
	if _, err := u.Upload(context.Background(), writeTempFile(t, "dump-bytes"), "logical/app.dump"); err != nil {
		t.Fatal(err)
	}
	if got, want := aws.ToString(fake.objects["logical/app.dump"].crc64), crc64NVMEOf([]byte("dump-bytes")); got != want {
		t.Fatalf("stored crc64nvme %q, want %q", got, want)
	}
	if fake.getCalls["logical/app.dump"] != 0 {
		t.Fatal("dump downloaded although S3 reported its crc64nvme")
	}
}

func TestUploadSkipsLocalCRCWhenDisabled(t *testing.T) {
	fake := newFakeS3()
	fake.storedCRCOverride = aws.String(crc64NVMEOf([]byte("other-bytes")))
	u := NewS3UploaderWithClient("b", fake)
	u.verifyLocalCRC = false
	if _, err := u.Upload(context.Background(), writeTempFile(t, "dump-bytes"), "logical/app.dump"); err != nil {
		t.Fatal(err)
	}
}

func TestUploadDownloadsWhenS3OmitsCRC(t *testing.T) {
	fake := newFakeS3()
	fake.omitChecksum = true // neither the upload response nor Head carry a CRC
	u := NewS3UploaderWithClient("b", fake)
	if _, err := u.Upload(context.Background(), writeTempFile(t, "dump-bytes"), "logical/app.dump"); err != nil {
		t.Fatal(err)
	}
	if fake.getCalls["logical/app.dump"] != 1 {
		t.Fatalf("dump downloaded %d times, want 1", fake.getCalls["logical/app.dump"])
	}
}

func TestUploadFailsWhenS3OmitsCRCAndBytesDiffer(t *testing.T) {
	fake := newFakeS3()
	fake.omitChecksum = true
	fake.tamperGet = true
	u := NewS3UploaderWithClient("b", fake)

	_, err := u.Upload(context.Background(), writeTempFile(t, "dump-bytes"), "logical/app.dump")
	if err == nil || !strings.Contains(err.Error(), "sha256 mismatch after upload") {
		t.Fatalf("expected sha256 mismatch after upload, got %v", err)
	}
	if _, ok := fake.objects["logical/app.dump"]; ok {
		t.Fatal("corrupt main object not deleted")
	}
	if _, ok := fake.objects["logical/app.dump.sha256"]; ok {
		t.Fatal("corrupt sidecar not deleted")
	}
}
