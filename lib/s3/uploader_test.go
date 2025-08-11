package s3

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"cli-tool/types"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go/middleware"
)

// mockS3Client is a mock implementation of the S3Client interface
type mockS3Client struct {
	putObjectFn func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
}

func (m *mockS3Client) PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	if m.putObjectFn != nil {
		return m.putObjectFn(ctx, params, optFns...)
	}
	return nil, errors.New("putObjectFn not implemented")
}

// mockNewS3Service creates a new S3Service with a mock client for testing
func mockNewS3Service(mockClient S3Client) *S3Service {
	return &S3Service{
		client: mockClient,
		region: "us-west-2", // Test region
	}
}

func TestS3Service_Upload(t *testing.T) {
	tests := []struct {
		name        string
		bucket      string
		key         string
		content     string
		contentType string
		mockFn      func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
		wantErr     bool
		errContains string
	}{
		{
			name:        "successful upload",
			bucket:      "test-bucket",
			key:         "test-key.txt",
			content:     "test content",
			contentType: "text/plain",
			mockFn: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
				// Verify input parameters
				if *params.Bucket != "test-bucket" {
					t.Errorf("expected bucket 'test-bucket', got %s", *params.Bucket)
				}
				if *params.Key != "test-key.txt" {
					t.Errorf("expected key 'test-key.txt', got %s", *params.Key)
				}
				if *params.ContentType != "text/plain" {
					t.Errorf("expected content type 'text/plain', got %s", *params.ContentType)
				}
				return &s3.PutObjectOutput{
					ResultMetadata: middleware.Metadata{},
				}, nil
			},
			wantErr: false,
		},
		{
			name:        "empty bucket",
			bucket:      "",
			key:         "test-key.txt",
			content:     "test content",
			contentType: "text/plain",
			mockFn: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
				return nil, errors.New("empty bucket name")
			},
			wantErr:     true,
			errContains: "empty bucket name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create service with mock client
			svc := mockNewS3Service(&mockS3Client{
				putObjectFn: tt.mockFn,
			})

			// Create a reader from the test content
			reader := strings.NewReader(tt.content)

			// Call Upload
			err := svc.Upload(context.Background(), tt.bucket, tt.key, reader, tt.contentType)

			// Check error expectations
			if (err != nil) != tt.wantErr {
				t.Errorf("S3Service.Upload() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
				t.Errorf("S3Service.Upload() error = %v, should contain %v", err, tt.errContains)
			}
		})
	}
}

func TestS3Service_UploadFile(t *testing.T) {
	// Create a temporary file for testing
	tmpFile, err := os.CreateTemp("", "s3test-*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	content := []byte("test content")
	if _, err := tmpFile.Write(content); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	tests := []struct {
		name        string
		opts        types.S3UploadOptions
		mockFn      func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
		wantErr     bool
		errContains string
	}{
		{
			name: "successful file upload",
			opts: types.S3UploadOptions{
				Bucket:      "test-bucket",
				Key:         "test-key.txt",
				FilePath:    tmpFile.Name(),
				ContentType: "text/plain",
			},
			mockFn: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
				if *params.Bucket != "test-bucket" {
					t.Errorf("expected bucket 'test-bucket', got %s", *params.Bucket)
				}
				if *params.Key != "test-key.txt" {
					t.Errorf("expected key 'test-key.txt', got %s", *params.Key)
				}
				if *params.ContentType != "text/plain" {
					t.Errorf("expected content type 'text/plain', got %s", *params.ContentType)
				}
				return &s3.PutObjectOutput{}, nil
			},
			wantErr: false,
		},
		{
			name: "non-existent file",
			opts: types.S3UploadOptions{
				Bucket:      "test-bucket",
				Key:         "test-key.txt",
				FilePath:    "non-existent-file.txt",
				ContentType: "text/plain",
			},
			mockFn: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
				return nil, nil // Should not be called
			},
			wantErr:     true,
			errContains: "no such file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := mockNewS3Service(&mockS3Client{
				putObjectFn: tt.mockFn,
			})

			err := svc.UploadFile(context.Background(), tt.opts)

			if (err != nil) != tt.wantErr {
				t.Errorf("S3Service.UploadFile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
				t.Errorf("S3Service.UploadFile() error = %v, should contain %v", err, tt.errContains)
			}
		})
	}
}

func TestS3Service_GetPublicURL(t *testing.T) {
	tests := []struct {
		name       string
		bucket     string
		key        string
		region     string
		wantPrefix string
	}{
		{
			name:       "standard url",
			bucket:     "test-bucket",
			key:        "test-key.txt",
			region:     "us-west-2",
			wantPrefix: "https://test-bucket.s3.us-west-2.amazonaws.com/test-key.txt",
		},
		{
			name:       "url with special characters",
			bucket:     "my-bucket",
			key:        "path/to/my file.txt",
			region:     "eu-central-1",
			wantPrefix: "https://my-bucket.s3.eu-central-1.amazonaws.com/path/to/my file.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &S3Service{region: tt.region}
			got := s.GetPublicURL(tt.bucket, tt.key)
			if got != tt.wantPrefix {
				t.Errorf("S3Service.GetPublicURL() = %v, want %v", got, tt.wantPrefix)
			}
		})
	}
} 