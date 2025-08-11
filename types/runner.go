package types

// Runner defines the interface for package downloaders
type Runner interface {
    Run(pkg Package) error
    Install() error
    IsInstalled() bool
}

// RunnerType represents the type of runner to use
type RunnerType string

const (
    ArtiBundleRunner    RunnerType = "arti-bundle"
    PackageBundleRunner RunnerType = "package-bundle"
)
