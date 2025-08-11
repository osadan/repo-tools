package types

// S3UploadOptions contains configuration for S3 upload operations
type S3UploadOptions struct {
	// Bucket is the name of the S3 bucket to upload to
	Bucket string

	// Key is the object key (path) in the bucket
	Key string

	// FilePath is the local path to the file to upload
	FilePath string

	// ContentType optionally specifies the MIME type of the file
	// If empty, AWS will attempt to determine the content type
	ContentType string
} 