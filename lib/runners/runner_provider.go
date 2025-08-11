package runners

import (
	"cli-tool/types"
	"fmt"
)

func GetRunner(runnerType types.RunnerType) (types.Runner, error) {
    var runner types.Runner

    switch runnerType {
    case types.ArtiBundleRunner:
        runner = &ArtiBundleRunner{}
    case types.PackageBundleRunner:
        runner = &PackageBundleRunner{}
    default:
        return nil, fmt.Errorf("unknown runner type: %s", runnerType)
    }

    if !runner.IsInstalled() {
        if err := runner.Install(); err != nil {
            return nil, fmt.Errorf("failed to install runner: %v", err)
        }
    }

    return runner, nil
}