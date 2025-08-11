package s3

import (
	"context"
	"fmt"
	"io"
	"os"

	"cli-tool/types"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3Client interface defines the methods we use from the AWS S3 client
type S3Client interface {
	PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
}

// S3Service handles S3 operations
type S3Service struct {
	client S3Client
	region string
}

// NewS3Service creates a new S3Service instance using shared credentials
func NewS3Service(profile string) (*S3Service, error) {
	ctx := context.Background()
	
	// Load AWS configuration from shared config and credentials files
	// This will check:
	// 1. Environment variables
	// 2. ~/.aws/credentials
	// 3. ~/.aws/config
	var cfg aws.Config
	var err error
	
	if profile != "" {
		fmt.Printf("Loading AWS credentials for profile: %s\n", profile)
		cfg, err = config.LoadDefaultConfig(ctx, config.WithSharedConfigProfile(profile))
	} else {
		fmt.Println("Loading AWS credentials from default profile")
		cfg, err = config.LoadDefaultConfig(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("unable to load AWS SDK config: %w", err)
	}

	// Get credentials to check if they're available
	creds, err := cfg.Credentials.Retrieve(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve AWS credentials: %w", err)
	}

	// Log where credentials were found
	fmt.Printf("Using AWS credentials from: %s\n", creds.Source)

	// Create S3 client
	client := s3.NewFromConfig(cfg)

	return &S3Service{
		client: client,
		region: cfg.Region,
	}, nil
}

// UploadFile uploads a file to S3 using the provided options
func (s *S3Service) UploadFile(ctx context.Context, opts types.S3UploadOptions) error {
	file, err := os.Open(opts.FilePath)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", opts.FilePath, err)
	}
	defer file.Close()

	return s.Upload(ctx, opts.Bucket, opts.Key, file, opts.ContentType)
}

// Upload uploads data from a reader to S3
func (s *S3Service) Upload(ctx context.Context, bucket, key string, body io.Reader, contentType string) error {
	// Create the upload input parameters
	input := &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   body,
	}

	// Add content type if specified
	if contentType != "" {
		input.ContentType = aws.String(contentType)
	}

	// Perform the upload with context for timeout/cancellation
	_, err := s.client.PutObject(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to upload file to S3: %w", err)
	}

	return nil
}

// GetPublicURL returns the public URL for an object in S3
// Note: This only works if the bucket is publicly accessible
func (s *S3Service) GetPublicURL(bucket, key string) string {
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", bucket, s.region, key)
} 