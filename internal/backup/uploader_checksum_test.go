package backup

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type storedObject struct {
	body     []byte
	metadata map[string]string
	crc64    *string
	ckType   types.ChecksumType
}

type fakeS3 struct {
	objects  map[string]storedObject
	putAlgos []string
	// hooks to simulate corruption
	headSizeOverride *int64
	headSHAOverride  *string
	omitChecksum     bool
	omitSHA          bool
	wrongChecksum    bool
	rejectCRC64      bool
}

func newFakeS3() *fakeS3 {
	return &fakeS3{objects: map[string]storedObject{}}
}

func (f *fakeS3) PutObject(
	_ context.Context,
	in *s3.PutObjectInput,
	_ ...func(*s3.Options),
) (*s3.PutObjectOutput, error) {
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
	crc := aws.String("fake-crc64nvme")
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
	obj, ok := f.objects[aws.ToString(in.Key)]
	if !ok {
		return nil, fmt.Errorf("NoSuchKey")
	}
	return &s3.GetObjectOutput{
		Body:          io.NopCloser(bytes.NewReader(obj.body)),
		ContentLength: aws.Int64(int64(len(obj.body))),
		Metadata:      obj.metadata,
	}, nil
}

func (f *fakeS3) DeleteObject(
	_ context.Context,
	in *s3.DeleteObjectInput,
	_ ...func(*s3.Options),
) (*s3.DeleteObjectOutput, error) {
	delete(f.objects, aws.ToString(in.Key))
	return &s3.DeleteObjectOutput{}, nil
}

func (f *fakeS3) ListObjectsV2(
	_ context.Context,
	in *s3.ListObjectsV2Input,
	_ ...func(*s3.Options),
) (*s3.ListObjectsV2Output, error) {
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
	context.Context,
	*s3.CreateMultipartUploadInput,
	...func(*s3.Options),
) (*s3.CreateMultipartUploadOutput, error) {
	return nil, fmt.Errorf("multipart should not trigger for small test files")
}

func (f *fakeS3) UploadPart(context.Context, *s3.UploadPartInput, ...func(*s3.Options)) (*s3.UploadPartOutput, error) {
	return nil, fmt.Errorf("multipart should not trigger for small test files")
}

func (f *fakeS3) CompleteMultipartUpload(
	context.Context,
	*s3.CompleteMultipartUploadInput,
	...func(*s3.Options),
) (*s3.CompleteMultipartUploadOutput, error) {
	return nil, fmt.Errorf("multipart should not trigger for small test files")
}

func (f *fakeS3) AbortMultipartUpload(
	context.Context,
	*s3.AbortMultipartUploadInput,
	...func(*s3.Options),
) (*s3.AbortMultipartUploadOutput, error) {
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
