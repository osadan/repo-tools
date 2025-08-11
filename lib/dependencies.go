package lib

import (
	"cli-tool/config"
	"cli-tool/lib/runners"
	"cli-tool/types"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func GetPackageJSON(folderPath string) ([][]byte, error) {
	files, err := filepath.Glob(filepath.Join(folderPath, "package.json"))
	if err != nil {
		return nil, err
	}

	var jsons [][]byte
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		jsons = append(jsons, data)
	}
	return jsons, nil
}

func ProcessPackageJSON(packageData []byte) ([]types.Package, error) {
  fmt.Print("Processing package.json...\n")
	var packageJson map[string]interface{}
	if err := json.Unmarshal(packageData, &packageJson); err != nil {
		return nil, err
	}

	dependencies := make(map[string]string)
	devDependencies := make(map[string]string)

	if deps, ok := packageJson["dependencies"]; ok {
		dependencies = extractDependencies(deps)
	}

	if devDeps, ok := packageJson["devDependencies"]; ok {
		devDependencies = extractDependencies(devDeps)
	}

	var packages []types.Package
	for name, version := range dependencies {
		packages = append(packages, types.Package{
			Name:    name,
			Version: version,
		})
	}

	for name, version := range devDependencies {
		packages = append(packages, types.Package{
			Name:    name,
			Version: version,
		})
	}

	return packages, nil
}

func Artifacts(folderPath string) error {
    jsons, err := GetPackageJSON(folderPath)
    if err != nil {
        return err
    }

    runner, err := runners.GetRunner(config.GlobalConfig.Runner.Type)
    if err != nil {
        return err
    }

    for _, data := range jsons {
        packages, err := ProcessPackageJSON(data)
        if err != nil {
            fmt.Printf("Error processing package.json: %v\n", err)
            continue
        }

        if err := DownloadPackages(packages, runner); err != nil {
            fmt.Printf("Error downloading packages: %v\n", err)
        }
    }
    return nil
}

func extractDependencies(dependencies interface{}) map[string]string {
	depMap := make(map[string]string)
	if dependencies != nil {
		dependenciesJSON, ok := dependencies.(map[string]interface{})
		if ok {
			for name, version := range dependenciesJSON {
				depMap[name] = version.(string)
			}
		}
	}
	return depMap
}
