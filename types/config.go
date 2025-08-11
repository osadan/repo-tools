package types

type Config struct {
	MaxParallelDownloads int
	Runner               RunnerConfig
}

type RunnerConfig struct {
	Type            RunnerType
	DestinationPath string
}
