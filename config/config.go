package config

import (
	"cli-tool/types"
	"os"
	"path/filepath"
)


var GlobalConfig = types.Config{
	MaxParallelDownloads: 10,
	Runner: types.RunnerConfig{
		Type:            types.PackageBundleRunner,
		DestinationPath: GetDefaultDestination(),
	},
}

func GetDefaultDestination() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "./downloads"
	}
	return filepath.Join(homeDir, ".artifacts")
}

func SetDestinationFolder(path string) {
	GlobalConfig.Runner.DestinationPath = path
}

func SetMaxParallelDownloads(n int) {
    if n > 0 {
        GlobalConfig.MaxParallelDownloads = n
    }
}
