package backup

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/odit-services/cnpg-plugin-pgdump/internal/config"
)

type Object struct {
	Key  string
	Size int64
}

type Uploader interface {
	Upload(ctx context.Context, localPath, key string) (int64, error)
	Download(ctx context.Context, key, localPath string) (int64, error)
	List(ctx context.Context, prefix string) ([]Object, error)
	Delete(ctx context.Context, key string) error
}

// s3API covers every S3 operation used by S3Uploader. *s3.Client satisfies
// it, and tests can substitute an in-memory fake.
type s3API interface {
	manager.UploadAPIClient
	GetObject(
		ctx context.Context,
		params *s3.GetObjectInput,
		optFns ...func(*s3.Options),
	) (*s3.GetObjectOutput, error)
	HeadObject(
		ctx context.Context,
		params *s3.HeadObjectInput,
		optFns ...func(*s3.Options),
	) (*s3.HeadObjectOutput, error)
	DeleteObject(
		ctx context.Context,
		params *s3.DeleteObjectInput,
		optFns ...func(*s3.Options),
	) (*s3.DeleteObjectOutput, error)
	ListObjectsV2(
		ctx context.Context,
		params *s3.ListObjectsV2Input,
		optFns ...func(*s3.Options),
	) (*s3.ListObjectsV2Output, error)
}

type S3Uploader struct {
	bucket string
	client s3API
	tm     *manager.Uploader //nolint:staticcheck // manager supports CRC64NVME
	// verifyLocalCRC compares the CRC64NVME S3 stored with the one of the local file.
	verifyLocalCRC bool
}

func NewS3Uploader(ctx context.Context, backupConfig config.BackupConfig) (*S3Uploader, error) {
	options := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(backupConfig.Region),
	}
	if backupConfig.AccessKeyID != "" || backupConfig.SecretAccessKey != "" {
		options = append(options, awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			backupConfig.AccessKeyID,
			backupConfig.SecretAccessKey,
			"",
		)))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, options...)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if backupConfig.EndpointURL != "" {
			o.BaseEndpoint = aws.String(backupConfig.EndpointURL)
			o.UsePathStyle = true
		}
	})

	uploader := NewS3UploaderWithClient(backupConfig.Bucket, client)
	uploader.verifyLocalCRC = backupConfig.VerifyLocalCRC // overrides the default true
	return uploader, nil
}

// NewS3UploaderWithClient injects a custom S3 API implementation. Tests use it
// to substitute an in-memory fake. Local CRC64NVME verification is enabled, as
// with config.DefaultVerifyLocalCRC.
//
//nolint:staticcheck // manager supports CRC64NVME
func NewS3UploaderWithClient(
	bucket string,
	client s3API,
	optFns ...func(*manager.Uploader), //nolint:staticcheck // manager Uploader type
) *S3Uploader {
	return &S3Uploader{
		bucket:         bucket,
		client:         client,
		tm:             manager.NewUploader(client, optFns...), //nolint:staticcheck // manager supports CRC64NVME
		verifyLocalCRC: true,
	}
}

// Upload streams localPath to key, stores its SHA-256 as object metadata and
// as a "<key>.sha256" sidecar, sends a full-object CRC64NVME checksum so S3
// rejects a corrupted transfer, then verifies the stored object with HeadObject.
//
// Compatibility: CRC64NVME requires recent S3 implementations (AWS, MinIO
// >= Jan 2025, RustFS, Wasabi API, Ceph Tentacle >= 20.2 e.g. recent IONOS).
// When the backend rejects the checksum algorithm, Upload falls back to a
// checksum-less upload (SDK auto-checksums disabled) still carrying SHA-256
// metadata + sidecar, and verifies content by streaming the stored object back
// and comparing its SHA-256. This keeps IONOS/Ceph-old, old MinIO and similar
// working with best-available integrity.
func (u *S3Uploader) Upload(ctx context.Context, localPath, key string) (int64, error) {
	key = cleanKey(key)

	shaHex, crcBase64, size, err := ComputeFileChecksums(localPath)
	if err != nil {
		return 0, err
	}

	uploadOut, err := u.uploadMainWithCRC(ctx, localPath, key, shaHex)
	if err != nil {
		if !isChecksumUnsupportedError(err) {
			return 0, fmt.Errorf("upload %s to s3://%s/%s: %w", localPath, u.bucket, key, err)
		}
		return u.uploadWithoutChecksum(ctx, localPath, key, shaHex, size)
	}

	sidecar := SidecarKey(key)
	if err := u.putSidecar(ctx, sidecar, shaHex, key, false); err != nil {
		if isChecksumUnsupportedError(err) {
			_ = u.deleteQuietly(ctx, key)
			return u.uploadWithoutChecksum(ctx, localPath, key, shaHex, size)
		}
		_ = u.deleteQuietly(ctx, key)
		return 0, err
	}

	if err := u.verifyUploadedObject(ctx, key, sidecar, shaHex, crcBase64, size, uploadOut); err != nil {
		_ = u.deleteQuietly(ctx, key)
		_ = u.deleteQuietly(ctx, sidecar)
		return 0, err
	}

	return size, nil
}

func (u *S3Uploader) uploadMainWithCRC(
	ctx context.Context,
	localPath, key, shaHex string,
) (*manager.UploadOutput, error) {
	file, err := os.Open(localPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	// manager.Uploader transparently uses single-part PutObject for small
	// dumps and multipart for large ones (>5GB S3 single-PUT limit, see
	// issue #20). ChecksumAlgorithm CRC64NVME is always a full-object
	// checksum, so it works for both paths and S3 rejects a mismatch.
	// manager is used instead of the newer transfermanager because
	// transfermanager v0.5.15 does not expose CRC64NVME yet.
	//nolint:staticcheck // manager supports CRC64NVME, transfermanager does not
	return u.tm.Upload(ctx, &s3.PutObjectInput{
		Bucket:            aws.String(u.bucket),
		Key:               aws.String(key),
		Body:              file,
		Metadata:          map[string]string{SHA256MetadataKey: shaHex},
		ChecksumAlgorithm: types.ChecksumAlgorithmCrc64nvme,
	})
}

func (u *S3Uploader) putSidecar(ctx context.Context, sidecar, shaHex, key string, withoutChecksum bool) error {
	body := FormatSidecar(shaHex, key)
	in := &s3.PutObjectInput{
		Bucket:      aws.String(u.bucket),
		Key:         aws.String(sidecar),
		Body:        bytes.NewReader(body),
		ContentType: aws.String("text/plain"),
		Metadata:    map[string]string{SHA256MetadataKey: shaHex},
	}
	var optFns []func(*s3.Options)
	if withoutChecksum {
		optFns = append(optFns, func(o *s3.Options) {
			o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		})
	}
	_, err := u.client.PutObject(ctx, in, optFns...)
	if err != nil {
		return fmt.Errorf("upload sha256 sidecar s3://%s/%s: %w", u.bucket, sidecar, err)
	}
	return nil
}

// uploadWithoutChecksum is the compatibility fallback for S3 implementations
// without CRC64NVME (old Ceph/IONOS, old MinIO, ...). It disables SDK
// auto-checksums, uploads with SHA-256 metadata + sidecar, verifies via Head
// and by streaming the stored object back and comparing SHA-256.
func (u *S3Uploader) uploadWithoutChecksum(
	ctx context.Context,
	localPath, key, shaHex string,
	size int64,
) (int64, error) {
	sidecar := SidecarKey(key)

	//nolint:staticcheck // manager supports CRC64NVME, transfermanager does not
	fallbackTM := manager.NewUploader(u.client,
		func(m *manager.Uploader) { //nolint:staticcheck // fallback needs Uploader type
			m.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		})
	file, err := os.Open(localPath)
	if err != nil {
		return 0, err
	}
	defer func() { _ = file.Close() }()

	//nolint:staticcheck // manager supports CRC64NVME, transfermanager does not
	if _, err := fallbackTM.Upload(ctx, &s3.PutObjectInput{
		Bucket:   aws.String(u.bucket),
		Key:      aws.String(key),
		Body:     file,
		Metadata: map[string]string{SHA256MetadataKey: shaHex},
	}, manager.WithUploaderRequestOptions(func(o *s3.Options) {
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
	})); err != nil {
		return 0, fmt.Errorf("upload %s to s3://%s/%s without checksum (fallback): %w", localPath, u.bucket, key, err)
	}
	if err := u.putSidecar(ctx, sidecar, shaHex, key, true); err != nil {
		_ = u.deleteQuietly(ctx, key)
		return 0, err
	}

	head, err := u.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		_ = u.deleteQuietly(ctx, key)
		_ = u.deleteQuietly(ctx, sidecar)
		return 0, fmt.Errorf("head s3://%s/%s after upload: %w", u.bucket, key, err)
	}
	if got := aws.ToInt64(head.ContentLength); got != size {
		_ = u.deleteQuietly(ctx, key)
		_ = u.deleteQuietly(ctx, sidecar)
		return 0, fmt.Errorf("size mismatch for s3://%s/%s: uploaded %d bytes, S3 reports %d", u.bucket, key, size, got)
	}

	if err := u.verifyContentByDownload(ctx, key, shaHex); err != nil {
		_ = u.deleteQuietly(ctx, key)
		_ = u.deleteQuietly(ctx, sidecar)
		return 0, err
	}
	return size, nil
}

func (u *S3Uploader) verifyContentByDownload(ctx context.Context, key, wantSHA string) error {
	get, err := u.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("verify download s3://%s/%s: %w", u.bucket, key, err)
	}
	defer func() { _ = get.Body.Close() }()
	gotSHA, _, err := HashReaderSHA256Hex(get.Body)
	if err != nil {
		return fmt.Errorf("verify download s3://%s/%s: %w", u.bucket, key, err)
	}
	if gotSHA != strings.ToLower(wantSHA) {
		return fmt.Errorf("sha256 mismatch after upload for s3://%s/%s: local %s, stored %s", u.bucket, key, wantSHA, gotSHA)
	}
	return nil
}

// isChecksumUnsupportedError reports whether err indicates the backend does
// not support the requested checksum algorithm (as opposed to a real integrity
// mismatch, which must fail, not fall back).
func isChecksumUnsupportedError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "baddigest") ||
		strings.Contains(msg, "checksummismatch") ||
		strings.Contains(msg, "did not match") ||
		strings.Contains(msg, "mismatch") && strings.Contains(msg, "checksum") && strings.Contains(msg, "crc") {
		// Real integrity failure: S3 computed a different checksum -> must fail.
		// Careful: "XAmzContentSHA256Mismatch" from old Ceph is about the
		// SDK's default SHA256 header, not our CRC -> treat as unsupported below.
		if !strings.Contains(msg, "xamzcontentsha256mismatch") {
			return false
		}
	}
	if strings.Contains(msg, "notimplemented") ||
		strings.Contains(msg, "not implemented") {
		return true
	}
	if strings.Contains(msg, "xamzcontentsha256mismatch") {
		return true
	}
	if strings.Contains(msg, "invalidrequest") && strings.Contains(msg, "checksum") {
		return true
	}
	if strings.Contains(msg, "checksum") &&
		(strings.Contains(msg, "unsupported") ||
			strings.Contains(msg, "not supported") ||
			strings.Contains(msg, "invalid") ||
			strings.Contains(msg, "400")) {
		return true
	}
	return false
}

func (u *S3Uploader) verifyUploadedObject(
	ctx context.Context, key, sidecar, wantSHA256, wantCRC string, wantSize int64, uploadOut *manager.UploadOutput,
) error {
	head, err := u.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket:       aws.String(u.bucket),
		Key:          aws.String(key),
		ChecksumMode: types.ChecksumModeEnabled,
	})
	if err != nil {
		return fmt.Errorf("head s3://%s/%s after upload: %w", u.bucket, key, err)
	}

	if got := aws.ToInt64(head.ContentLength); got != wantSize {
		return fmt.Errorf("size mismatch for s3://%s/%s: uploaded %d bytes, S3 reports %d", u.bucket, key, wantSize, got)
	}

	gotSHA := ""
	for k, v := range head.Metadata {
		if strings.EqualFold(k, SHA256MetadataKey) {
			gotSHA = strings.ToLower(v)
			break
		}
	}
	if gotSHA == "" {
		return fmt.Errorf("sha256 metadata missing for s3://%s/%s", u.bucket, key)
	}
	if gotSHA != strings.ToLower(wantSHA256) {
		return fmt.Errorf("sha256 mismatch for s3://%s/%s: local %s, S3 metadata %s", u.bucket, key, wantSHA256, gotSHA)
	}

	if uploadOut != nil && uploadOut.ChecksumCRC64NVME != nil {
		if head.ChecksumCRC64NVME == nil {
			return fmt.Errorf("crc64nvme checksum missing in HeadObject for s3://%s/%s", u.bucket, key)
		}
		if aws.ToString(head.ChecksumCRC64NVME) != aws.ToString(uploadOut.ChecksumCRC64NVME) {
			return fmt.Errorf("crc64nvme mismatch for s3://%s/%s", u.bucket, key)
		}
	}
	if u.verifyLocalCRC {
		gotCRC := aws.ToString(head.ChecksumCRC64NVME)
		if gotCRC == "" {
			// S3 stored no CRC64NVME to compare with the local one: verify the
			// stored bytes by streaming them back instead of skipping the check.
			if err := u.verifyContentByDownload(ctx, key, wantSHA256); err != nil {
				return err
			}
		} else if gotCRC != wantCRC {
			return fmt.Errorf("crc64nvme mismatch for s3://%s/%s: local %s, S3 %s", u.bucket, key, wantCRC, gotCRC)
		}
	}
	if head.ChecksumCRC64NVME != nil && head.ChecksumType != "" && head.ChecksumType != types.ChecksumTypeFullObject {
		return fmt.Errorf("unexpected checksum type %q for s3://%s/%s: want FULL_OBJECT", head.ChecksumType, u.bucket, key)
	}

	sidecarOut, err := u.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(sidecar),
	})
	if err != nil {
		return fmt.Errorf("read sha256 sidecar s3://%s/%s: %w", u.bucket, sidecar, err)
	}
	sidecarBody, err := io.ReadAll(sidecarOut.Body)
	_ = sidecarOut.Body.Close()
	if err != nil {
		return fmt.Errorf("read sha256 sidecar s3://%s/%s: %w", u.bucket, sidecar, err)
	}
	sidecarSHA, err := ParseSidecar(sidecarBody)
	if err != nil {
		return fmt.Errorf("invalid sha256 sidecar s3://%s/%s: %w", u.bucket, sidecar, err)
	}
	if sidecarSHA != strings.ToLower(wantSHA256) {
		return fmt.Errorf("sha256 sidecar mismatch for s3://%s/%s", u.bucket, sidecar)
	}

	return nil
}

func (u *S3Uploader) deleteQuietly(ctx context.Context, key string) error {
	_, err := u.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(cleanKey(key)),
	})
	return err
}

// Download fetches key to localPath and verifies its SHA-256 against the
// object metadata and the "<key>.sha256" sidecar (when present).
func (u *S3Uploader) Download(ctx context.Context, key, localPath string) (int64, error) {
	key = cleanKey(key)

	head, err := u.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket:       aws.String(u.bucket),
		Key:          aws.String(key),
		ChecksumMode: types.ChecksumModeEnabled,
	})
	if err != nil {
		return 0, fmt.Errorf("head s3://%s/%s: %w", u.bucket, key, err)
	}
	wantSHA := ""
	for k, v := range head.Metadata {
		if strings.EqualFold(k, SHA256MetadataKey) {
			wantSHA = strings.ToLower(v)
			break
		}
	}

	get, err := u.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return 0, fmt.Errorf("download s3://%s/%s: %w", u.bucket, key, err)
	}
	defer func() { _ = get.Body.Close() }()

	out, err := os.Create(localPath)
	if err != nil {
		return 0, err
	}
	gotSHA, written, hashErr := hashCopy(out, get.Body)
	closeErr := out.Close()
	if hashErr != nil {
		_ = os.Remove(localPath)
		return 0, fmt.Errorf("download s3://%s/%s: %w", u.bucket, key, hashErr)
	}
	if closeErr != nil {
		_ = os.Remove(localPath)
		return 0, closeErr
	}

	if wantSHA != "" && gotSHA != wantSHA {
		_ = os.Remove(localPath)
		return 0, fmt.Errorf("sha256 mismatch for s3://%s/%s: S3 metadata %s, downloaded %s", u.bucket, key, wantSHA, gotSHA)
	}

	if sidecarSHA, err := u.fetchSidecarSHA(ctx, SidecarKey(key)); err != nil {
		_ = os.Remove(localPath)
		return 0, err
	} else if sidecarSHA != "" && gotSHA != sidecarSHA {
		_ = os.Remove(localPath)
		return 0, fmt.Errorf("sha256 sidecar mismatch for s3://%s/%s", u.bucket, key)
	} else if wantSHA == "" && sidecarSHA == "" {
		_ = os.Remove(localPath)
		return 0, fmt.Errorf("no sha256 metadata or sidecar for s3://%s/%s: refusing to trust download", u.bucket, key)
	}

	return written, nil
}

func (u *S3Uploader) fetchSidecarSHA(ctx context.Context, sidecar string) (string, error) {
	get, err := u.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(sidecar),
	})
	if err != nil {
		return "", nil
	}
	defer func() { _ = get.Body.Close() }()
	body, err := io.ReadAll(get.Body)
	if err != nil {
		return "", fmt.Errorf("read sha256 sidecar s3://%s/%s: %w", u.bucket, sidecar, err)
	}
	sha, err := ParseSidecar(body)
	if err != nil {
		return "", fmt.Errorf("invalid sha256 sidecar s3://%s/%s: %w", u.bucket, sidecar, err)
	}
	return sha, nil
}

func (u *S3Uploader) List(ctx context.Context, prefix string) ([]Object, error) {
	var objects []Object
	paginator := s3.NewListObjectsV2Paginator(u.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(u.bucket),
		Prefix: aws.String(cleanPrefix(prefix)),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, object := range page.Contents {
			if object.Key == nil {
				continue
			}
			var size int64
			if object.Size != nil {
				size = *object.Size
			}
			objects = append(objects, Object{Key: *object.Key, Size: size})
		}
	}

	return objects, nil
}

func (u *S3Uploader) Delete(ctx context.Context, key string) error {
	_, err := u.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(cleanKey(key)),
	})
	return err
}

func ObjectKey(prefix, template, namespace, cluster, database, backupID string) string {
	return cleanKey(path.Join(prefix, renderObjectKeyTemplate(template, namespace, cluster, database, backupID)))
}

func DatabasePrefix(prefix, template, namespace, cluster, database string) string {
	beforeBackupID, _, _ := strings.Cut(template, "{backup_id}")
	return cleanPrefix(path.Join(prefix, renderObjectKeyTemplate(beforeBackupID, namespace, cluster, database, "")))
}

func renderObjectKeyTemplate(template, namespace, cluster, database, backupID string) string {
	replacements := map[string]string{
		"{namespace}": namespace,
		"{cluster}":   cluster,
		"{database}":  database,
		"{backup_id}": backupID,
		"{timestamp}": backupTimestamp(backupID),
	}
	for placeholder, value := range replacements {
		template = strings.ReplaceAll(template, placeholder, value)
	}
	return template
}

func backupTimestamp(backupID string) string {
	backupID = strings.TrimSpace(backupID)
	if lastDash := strings.LastIndex(backupID, "-"); lastDash >= 0 && lastDash < len(backupID)-1 {
		return backupID[lastDash+1:]
	}
	return backupID
}

func cleanKey(key string) string {
	return strings.TrimLeft(path.Clean("/"+strings.TrimSpace(key)), "/")
}

func cleanPrefix(prefix string) string {
	prefix = cleanKey(prefix)
	if prefix == "." || prefix == "" {
		return ""
	}
	return strings.TrimRight(prefix, "/") + "/"
}
