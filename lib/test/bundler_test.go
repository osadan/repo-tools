package test

import (
	"cli-tool/lib"
	"cli-tool/types"
	"fmt"
	"sync"
	"testing"
	"time"
)

// MockRunner implements lib.Runner interface
type MockRunner struct {
	mu           sync.Mutex
	calls        []types.Package
	failPackages map[string]bool
}

func NewMockRunner() *MockRunner {
	return &MockRunner{
		calls:        make([]types.Package, 0),
		failPackages: make(map[string]bool),
	}
}

func (m *MockRunner) Run(pkg types.Package) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.calls = append(m.calls, pkg)
	if m.failPackages[pkg.Name] {
		return fmt.Errorf("mock error for package %s", pkg.Name)
	}
	// Simulate some work
	time.Sleep(100 * time.Millisecond)
	return nil
}

func (m *MockRunner) Install() error   { return nil }
func (m *MockRunner) IsInstalled() bool { return true }

func TestDownloadPackages(t *testing.T) {
	tests := []struct {
		name     string
		packages []types.Package
		setup    func(*MockRunner)
		wantErr  bool
	}{
		{
			name: "successful download of multiple packages",
			packages: []types.Package{
				{Name: "express", Version: "4.17.1"},
				{Name: "lodash", Version: "4.17.21"},
				{Name: "jest", Version: "27.0.0"},
			},
			setup:   func(m *MockRunner) {},
			wantErr: false,
		},
		{
			name:     "empty package list",
			packages: []types.Package{},
			setup:    func(m *MockRunner) {},
			wantErr: false,
		},
		{
			name: "some packages fail",
			packages: []types.Package{
				{Name: "express", Version: "4.17.1"},
				{Name: "failing-package", Version: "1.0.0"},
				{Name: "lodash", Version: "4.17.21"},
			},
			setup: func(m *MockRunner) {
				m.failPackages["failing-package"] = true
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRunner := NewMockRunner()
			tt.setup(mockRunner)

			start := time.Now()
			err := lib.DownloadPackages(tt.packages, mockRunner)
			duration := time.Since(start)

			if (err != nil) != tt.wantErr {
				t.Errorf("DownloadPackages() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && len(tt.packages) > 0 {
				// Verify all packages were processed
				if len(mockRunner.calls) != len(tt.packages) {
					t.Errorf("Expected %d calls, got %d", len(tt.packages), len(mockRunner.calls))
				}

				// Verify parallel execution
				if len(tt.packages) > 1 {
					expectedMaxDuration := 200 * time.Millisecond // 2 packages in parallel
					if duration > expectedMaxDuration {
						t.Errorf("Expected parallel execution to take < %v, took %v", expectedMaxDuration, duration)
					}
				}
			}
		})
	}
}
