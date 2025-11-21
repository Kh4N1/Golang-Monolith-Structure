package filestore

import (
	"context"
	"fmt"
	"log"
	"my-monolith/internal/platform/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MinIOClient wraps the MinIO client
type MinIOClient struct {
	Client     *minio.Client
	BucketName string
}

// NewMinIOClient creates and returns a new MinIO client
func NewMinIOClient(cfg *config.Config) (*MinIOClient, error) {
	// Initialize MinIO client
	minioClient, err := minio.New(cfg.MinIO.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinIO.AccessKey, cfg.MinIO.SecretKey, ""),
		Secure: cfg.MinIO.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	// Test connection by checking if bucket exists
	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, cfg.MinIO.BucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}

	// Create bucket if it doesn't exist
	if !exists {
		log.Printf("Creating MinIO bucket: %s", cfg.MinIO.BucketName)
		err = minioClient.MakeBucket(ctx, cfg.MinIO.BucketName, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
		log.Printf("MinIO bucket created: %s", cfg.MinIO.BucketName)
	} else {
		log.Printf("MinIO bucket exists: %s", cfg.MinIO.BucketName)
	}

	log.Println("MinIO connection established successfully")

	return &MinIOClient{
		Client:     minioClient,
		BucketName: cfg.MinIO.BucketName,
	}, nil
}

// UploadFile uploads a file to MinIO
func (m *MinIOClient) UploadFile(ctx context.Context, objectName string, filePath string, contentType string) (minio.UploadInfo, error) {
	info, err := m.Client.FPutObject(ctx, m.BucketName, objectName, filePath, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return minio.UploadInfo{}, fmt.Errorf("failed to upload file: %w", err)
	}

	log.Printf("File uploaded: %s (size: %d bytes)", objectName, info.Size)
	return info, nil
}

// GetFileURL generates a presigned URL for downloading a file
func (m *MinIOClient) GetFileURL(ctx context.Context, objectName string) (string, error) {
	// Generate presigned URL valid for 7 days
	url, err := m.Client.PresignedGetObject(ctx, m.BucketName, objectName, 604800, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return url.String(), nil
}

// DeleteFile deletes a file from MinIO
func (m *MinIOClient) DeleteFile(ctx context.Context, objectName string) error {
	err := m.Client.RemoveObject(ctx, m.BucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	log.Printf("File deleted: %s", objectName)
	return nil
}

// FileExists checks if a file exists in MinIO
func (m *MinIOClient) FileExists(ctx context.Context, objectName string) (bool, error) {
	_, err := m.Client.StatObject(ctx, m.BucketName, objectName, minio.StatObjectOptions{})
	if err != nil {
		errResponse := minio.ToErrorResponse(err)
		if errResponse.Code == "NoSuchKey" {
			return false, nil
		}
		return false, fmt.Errorf("failed to check file existence: %w", err)
	}

	return true, nil
}