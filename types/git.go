package types

// GitOptions contains configuration for Git operations
type GitOptions struct {
    Repository  string
    Destination string
    StaticPath  bool
}

// GitRunner interface defines methods for Git operations
type GitRunner interface {
    Clone(opts GitOptions) error
    IsGitInstalled() bool
}