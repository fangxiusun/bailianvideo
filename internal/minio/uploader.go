package minio

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"bailianvideo/internal/log"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Uploader struct {
	endpoint  string
	accessKey string
	secretKey string
	bucket    string
	useSSL    bool
	client    *minio.Client
}

type UploadResult struct {
	ObjectName string `json:"object_name"`
	URL        string `json:"url"`
}

func sanitizeEndpoint(endpoint string) string {
	ep := strings.TrimSpace(endpoint)
	ep = strings.TrimPrefix(ep, "https://")
	ep = strings.TrimPrefix(ep, "http://")
	ep = strings.TrimPrefix(ep, "HTTPS://")
	ep = strings.TrimPrefix(ep, "HTTP://")
	ep = strings.TrimRight(ep, "/")
	// Remove any path component
	if idx := strings.Index(ep, "/"); idx != -1 {
		ep = ep[:idx]
	}
	return ep
}

func NewUploader(endpoint, accessKey, secretKey, bucket string, useSSL bool) *Uploader {
	return &Uploader{
		endpoint:  sanitizeEndpoint(endpoint),
		accessKey: accessKey,
		secretKey: secretKey,
		bucket:    bucket,
		useSSL:    useSSL,
	}
}

func (u *Uploader) connect() error {
	if u.client != nil {
		return nil
	}
	client, err := minio.New(u.endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(u.accessKey, u.secretKey, ""),
		Secure: u.useSSL,
	})
	if err != nil {
		return fmt.Errorf("failed to create minio client: %w", err)
	}
	u.client = client
	return nil
}

func (u *Uploader) TestConnection() error {
	log.Info("MinIO TestConnection: endpoint=%s bucket=%s", u.endpoint, u.bucket)
	if err := u.connect(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	exists, err := u.client.BucketExists(ctx, u.bucket)
	if err != nil {
		return fmt.Errorf("failed to check bucket: %w", err)
	}
	if !exists {
		return fmt.Errorf("bucket %s does not exist", u.bucket)
	}
	log.Info("MinIO TestConnection succeeded")
	return nil
}

// ObjectExists checks if an object already exists in the bucket
func (u *Uploader) ObjectExists(objectName string) (bool, error) {
	if err := u.connect(); err != nil {
		return false, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := u.client.StatObject(ctx, u.bucket, objectName, minio.StatObjectOptions{})
	if err != nil {
		// Check if error is "not found"
		errResponse := minio.ToErrorResponse(err)
		if errResponse.Code == "NoSuchKey" || errResponse.Code == "NotFound" {
			return false, nil
		}
		return false, fmt.Errorf("failed to check object existence: %w", err)
	}
	return true, nil
}

func (u *Uploader) UploadFile(filePath, sha256Hash string) (*UploadResult, error) {
	if err := u.connect(); err != nil {
		return nil, err
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	objectName := sha256Hash + ext

	// Check if file already exists
	exists, err := u.ObjectExists(objectName)
	if err != nil {
		log.Error("MinIO check existence failed: object=%s err=%v", objectName, err)
		// Continue with upload even if check fails
	} else if exists {
		// File already exists, return URL directly
		scheme := "http"
		if u.useSSL {
			scheme = "https"
		}
		fileURL := fmt.Sprintf("%s://%s/%s/%s", scheme, u.endpoint, u.bucket, objectName)
		log.Info("MinIO file already exists, skip upload: object=%s url=%s", objectName, fileURL)
		return &UploadResult{
			ObjectName: objectName,
			URL:        fileURL,
		}, nil
	}

	contentType := "application/octet-stream"
	switch ext {
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".png":
		contentType = "image/png"
	case ".webp":
		contentType = "image/webp"
	case ".gif":
		contentType = "image/gif"
	case ".mp4":
		contentType = "video/mp4"
	case ".avi":
		contentType = "video/avi"
	case ".mov":
		contentType = "video/quicktime"
	case ".webm":
		contentType = "video/webm"
	case ".mp3":
		contentType = "audio/mpeg"
	case ".wav":
		contentType = "audio/wav"
	case ".aac":
		contentType = "audio/aac"
	case ".m4a":
		contentType = "audio/mp4"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	log.Info("MinIO uploading: object=%s contentType=%s", objectName, contentType)
	_, err = u.client.FPutObject(ctx, u.bucket, objectName, filePath, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		log.Error("MinIO upload failed: object=%s err=%v", objectName, err)
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	scheme := "http"
	if u.useSSL {
		scheme = "https"
	}
	fileURL := fmt.Sprintf("%s://%s/%s/%s", scheme, u.endpoint, u.bucket, objectName)

	log.Info("MinIO upload success: object=%s url=%s", objectName, fileURL)
	return &UploadResult{
		ObjectName: objectName,
		URL:        fileURL,
	}, nil
}

// GetFileURL returns the public URL for an object (for pre-existing objects)
func (u *Uploader) GetFileURL(objectName string) string {
	scheme := "http"
	if u.useSSL {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", scheme, u.endpoint, u.bucket, url.PathEscape(objectName))
}
