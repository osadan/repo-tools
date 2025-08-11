/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"cli-tool/config"
	"cli-tool/lib"

	"github.com/spf13/cobra"
)

// artifactsCmd represents the artifacts command
var artifactsCmd = &cobra.Command{
	Use:   "artifacts",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) != 1 {
			fmt.Println("Usage: cli-tool artifacts <folder_path>")
			return
		}

		// Get and set configuration from flags
		if dest, _ := cmd.Flags().GetString("destination"); dest != "" {
			config.SetDestinationFolder(dest)
		}
		
		if parallel, _ := cmd.Flags().GetInt("parallel"); parallel > 0 {
			config.SetMaxParallelDownloads(parallel)
		}
		
		if err := lib.Artifacts(args[0]); err != nil {
			fmt.Println("Error:", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(artifactsCmd)

	// Add flags for configuration
	artifactsCmd.Flags().StringP("destination", "d", "", "Destination folder for downloaded packages")
	artifactsCmd.Flags().IntP("parallel", "p", 10, "Number of parallel downloads (1-4)")
}
