package cmd

import (
	"cli-tool/lib/git"
	"cli-tool/types"
	"fmt"

	"github.com/spf13/cobra"
)

var cloneCmd = &cobra.Command{
	Use:   "clone [repository]",
	Short: "Clone a GitHub repository",
	Long: `Clone a GitHub repository to your local machine.
Example:
	./cli-tool clone https://github.com/username/repo
	./cli-tool clone username/repo -d artifacts/repo --static`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) != 1 {
			fmt.Println("Error: requires a repository argument")
			return
		}

		gitService := git.NewGitService()
		if !gitService.IsGitInstalled() {
			fmt.Println("Error: git is not installed")
			return
		}

		dest, _ := cmd.Flags().GetString("destination")
		staticPath, _ := cmd.Flags().GetBool("static")

		opts := types.GitOptions{
			Repository:  args[0],
			Destination: dest,
			StaticPath:  staticPath,
		}

		if err := gitService.Clone(opts); err != nil {
			fmt.Printf("Error cloning repository: %v\n", err)
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(cloneCmd)
	cloneCmd.Flags().StringP("destination", "d", "", "Destination folder for the cloned repository")
	cloneCmd.Flags().Bool("static", false, "Use static path instead of relative path")
}