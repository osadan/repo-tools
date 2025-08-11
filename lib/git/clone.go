package git

import (
	"cli-tool/types"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type GitService struct{}

func NewGitService() *GitService {
	return &GitService{}
}

func (g *GitService) Clone(opts types.GitOptions) error {
	repo := normalizeRepoURL(opts.Repository)
	return cloneRepository(repo, opts.Destination, opts.StaticPath)
}

func (g *GitService) IsGitInstalled() bool {
	cmd := exec.Command("git", "--version")
	return cmd.Run() == nil
}

func normalizeRepoURL(repo string) string {
	if len(repo) > 4 && repo[:4] == "http" {
		return repo
	}
	return "https://github.com/" + repo
}

func cloneRepository(repo string, dest string, isStatic bool) error {
	args := []string{"clone", repo}

	if dest != "" {
		if !isStatic {
			// Make path relative to current directory
			dest = filepath.Join(".", dest)
		}
		dest = filepath.Clean(dest)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return fmt.Errorf("failed to create destination directory: %v", err)
		}
		args = append(args, dest)
	}

	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}