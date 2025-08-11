package cmd

import (
	"cli-tool/lib/videochunks"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func init() {
    rootCmd.AddCommand(splitVideoCmd)
}

var (
    input    string
    output   string
    duration string
    size     string
)

var splitVideoCmd = &cobra.Command{
    Use:   "split-video",
    Short: "Split a video file into chunks by duration or size",
    Run: func(cmd *cobra.Command, args []string) {
        err := videochunks.SplitVideo(input, output, duration, size)
        if err != nil {
            fmt.Fprintf(os.Stderr, "Error: %v\n", err)
            os.Exit(1)
        }
        fmt.Println("Video split successfully.")
    },
}

func init() {
    splitVideoCmd.Flags().StringVar(&input, "input", "", "Path to input video file (required)")
    splitVideoCmd.Flags().StringVar(&output, "output", "", "Output directory for chunks (required)")
    splitVideoCmd.Flags().StringVar(&duration, "duration", "", "Chunk duration (e.g., 5m, 10m)")
    splitVideoCmd.Flags().StringVar(&size, "size", "", "Chunk size (e.g., 100M)")
    splitVideoCmd.MarkFlagRequired("input")
    splitVideoCmd.MarkFlagRequired("output")
} 