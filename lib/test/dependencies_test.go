package test

import (
	"cli-tool/lib"
	"cli-tool/types"
	"fmt"
	"reflect"
	"testing"
)

func TestProcessPackageJSON(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    []types.Package
        wantErr bool
    }{
        {
            name: "valid package.json with dependencies",
            input: `{
                "dependencies": {
                    "express": "^4.17.1",
                    "lodash": "^4.17.21"
                },
                "devDependencies": {
                    "jest": "^27.0.0"
                }
            }`,
            want: []types.Package{
                {Name: "express", Version: "^4.17.1"},
                {Name: "lodash", Version: "^4.17.21"},
                {Name: "jest", Version: "^27.0.0"},
            },
            wantErr: false,
        },
        // ...existing test cases...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
          fmt.Print("test name: ", tt.name, "\n")
            got, err := lib.ProcessPackageJSON([]byte(tt.input))
            
            if (err != nil) != tt.wantErr {
                t.Errorf("ProcessPackageJSON() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            
            if !reflect.DeepEqual(got, tt.want) {
                t.Errorf("ProcessPackageJSON() = %v, want %v", got, tt.want)
            }
        })
    }
}