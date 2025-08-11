package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"cli-tool/lib/s3"
	"cli-tool/types"

	"github.com/spf13/cobra"
)

var s3testCmd = &cobra.Command{
	Use:   "s3test <bucket-name>",
	Short: "Test S3 connection by uploading a demo file",
	Long: `Test your S3 connection by uploading a demo file to the specified bucket.

The command will automatically load AWS credentials from:
1. Environment variables (AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)
2. Shared credentials file (~/.aws/credentials)
3. Shared config file (~/.aws/config)

You can specify a different AWS profile using the --profile flag:
  cli-tool s3test my-bucket --profile prod

Example:
  cli-tool s3test my-bucket
  cli-tool s3test my-bucket --file path/to/myfile.txt
  cli-tool s3test my-bucket --profile staging`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) != 1 {
			fmt.Println("Error: requires exactly one bucket name argument")
			return
		}

		bucketName := args[0]
		filePath, _ := cmd.Flags().GetString("file")
		profile, _ := cmd.Flags().GetString("profile")

		var fileToUpload string
		var cleanup func()

		if filePath != "" {
			// Use provided file
			if _, err := os.Stat(filePath); err != nil {
				fmt.Printf("Error: provided file does not exist: %v\n", err)
				return
			}
			fileToUpload = filePath
			cleanup = func() {} // No cleanup needed for user-provided file
		} else {
			// Create temporary demo file
			tmpFile, err := os.CreateTemp("", "s3test-*.txt")
			if err != nil {
				fmt.Printf("Error creating temporary file: %v\n", err)
				return
			}
			fileToUpload = tmpFile.Name()
			cleanup = func() { os.Remove(fileToUpload) }
			defer cleanup()

			content := []byte("This is a test file for S3 upload.\nCreated by cli-tool s3test command.\n")
			if _, err := tmpFile.Write(content); err != nil {
				fmt.Printf("Error writing to temporary file: %v\n", err)
				return
			}
			tmpFile.Close()
		}

		fmt.Println("Initializing S3 service...")
		s3Service, err := s3.NewS3Service(profile)
		if err != nil {
			fmt.Printf("Error initializing S3 service: %v\n", err)
			return
		}

		key := filepath.Base(fileToUpload)
		opts := types.S3UploadOptions{
			Bucket:      bucketName,
			Key:         key,
			FilePath:    fileToUpload,
			ContentType: "text/plain", // Since we're uploading a text file
		}

		fmt.Printf("Uploading %s to s3://%s/%s...\n", fileToUpload, bucketName, key)
		if err := s3Service.UploadFile(cmd.Context(), opts); err != nil {
			fmt.Printf("Error uploading to S3: %v\n", err)
			return
		}

		fmt.Printf("Successfully uploaded %s to s3://%s/%s\n", fileToUpload, bucketName, key)
		fmt.Printf("Public URL (if bucket is public): %s\n", s3Service.GetPublicURL(bucketName, key))
	},
}

func init() {
	rootCmd.AddCommand(s3testCmd)
	s3testCmd.Flags().StringP("file", "f", "", "Path to file to upload (if not provided, a demo file will be created)")
	s3testCmd.Flags().StringP("profile", "p", "", "AWS profile to use (if not provided, uses default profile)")
} 