package runners

import (
	"cli-tool/types"
	"fmt"
	"os/exec"
)

type PackageBundleRunner struct{}

func (r *PackageBundleRunner) Run(pkg types.Package) error {
    cmd := exec.Command("package-bundle", pkg.Name, "@", pkg.Version, "-o")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("failed to download %s@%s: %v\nOutput: %s",
            pkg.Name, pkg.Version, err, string(output))
    }
    fmt.Printf("Successfully downloaded %s@%s\n", pkg.Name, pkg.Version)
    return nil
}

func (r *PackageBundleRunner) Install() error {
    cmd := exec.Command("npm", "install", "-g", "package-bundle")
    if output, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("failed to install package-bundle: %v\nOutput: %s", err, string(output))
    }
    return nil
}

func (r *PackageBundleRunner) IsInstalled() bool {
    cmd := exec.Command("which", "package-bundle")
    return cmd.Run() == nil
}