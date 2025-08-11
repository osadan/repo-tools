package runners

import (
	"cli-tool/types"
	"fmt"
	"os/exec"
)


type ArtiBundleRunner struct{}

func (r *ArtiBundleRunner) Run(pkg types.Package) error {
    cmd := exec.Command("art", pkg.Name, "@", pkg.Version)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("failed to download %s@%s: %v\nOutput: %s",
            pkg.Name, pkg.Version, err, string(output))
    }
    fmt.Printf("Successfully downloaded %s@%s\n", pkg.Name, pkg.Version)
    return nil
}

func (r *ArtiBundleRunner) Install() error {
    cmd := exec.Command("npm", "install", "-g", "arti-bundle")
    if output, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("failed to install arti-bundle: %v\nOutput: %s", err, string(output))
    }
    return nil
}

func (r *ArtiBundleRunner) IsInstalled() bool {
    cmd := exec.Command("which", "arti-bundle")
    return cmd.Run() == nil
}