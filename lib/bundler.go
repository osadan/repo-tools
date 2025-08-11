package lib

import (
	"cli-tool/config"
	"cli-tool/types"
	"fmt"
	"sync"
)

func DownloadPackages(packages []types.Package, runner types.Runner) error {
	if len(packages) == 0 {
		return nil
	}

	pkgChan := make(chan types.Package)
	errChan := make(chan error, len(packages))
	var wg sync.WaitGroup

	numWorkers := config.GlobalConfig.MaxParallelDownloads
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for pkg := range pkgChan {
				fmt.Printf("Worker %d: Processing package %s@%s\n", workerID, pkg.Name, pkg.Version)
				if err := runner.Run(pkg); err != nil {
					errChan <- err
				}
			}
		}(i)
	}

	go func() {
		for _, pkg := range packages {
			pkgChan <- pkg
		}
		close(pkgChan)
	}()

	go func() {
		wg.Wait()
		close(errChan)
	}()

	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return fmt.Errorf("encountered %d errors during download: %v", len(errors), errors)
	}

	return nil
}
