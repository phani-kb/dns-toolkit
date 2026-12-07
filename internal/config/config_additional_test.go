package config

import (
	"os"
	"testing"

	c "github.com/phani-kb/dns-toolkit/internal/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetGenericSourceType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		sourceType string
		expected   string
	}{
		{
			name:       "Exact alias match",
			sourceType: "domain",
			expected:   "domain",
		},
		{
			name:       "Prefix match",
			sourceType: "domain_malware",
			expected:   "domain",
		},
		{
			name:       "No match returns original",
			sourceType: "unknown_type",
			expected:   "unknown_type",
		},
		{
			name:       "Empty string",
			sourceType: "",
			expected:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetGenericSourceType(tt.sourceType)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsEnabledSource(t *testing.T) {
	t.Parallel()

	sourceConfig := SourcesConfig{
		Sources: []Source{
			{
				Name:     "enabled-source",
				URL:      "http://example.com",
				Types:    []c.SourceType{{Name: "domain"}},
				Disabled: false,
			},
			{
				Name:     "disabled-source",
				URL:      "http://example.com",
				Types:    []c.SourceType{{Name: "domain"}},
				Disabled: true,
			},
		},
	}

	appConfig := AppConfig{
		DNSToolkit: DNSToolkitConfig{
			SourceFilters: SourceFilters{},
		},
	}

	tests := []struct {
		name       string
		sourceName string
		expected   bool
	}{
		{
			name:       "Enabled source found",
			sourceName: "enabled-source",
			expected:   true,
		},
		{
			name:       "Disabled source not found",
			sourceName: "disabled-source",
			expected:   false,
		},
		{
			name:       "Non-existent source",
			sourceName: "non-existent",
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsEnabledSource(tt.sourceName, []SourcesConfig{sourceConfig}, appConfig)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDNSToolkitConfigValidateEdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		config  DNSToolkitConfig
		wantErr bool
		setup   func()
		cleanup func()
	}{
		{
			name: "Config with non-existent source file",
			config: DNSToolkitConfig{
				SourceFiles: []string{"/non/existent/file.json"},
				MaxWorkers:  4,
			},
			wantErr: true,
		},
		{
			name: "Config with existing source file",
			config: DNSToolkitConfig{
				SourceFiles: []string{},
				MaxWorkers:  4,
			},
			wantErr: false,
			setup: func() {
			},
		},
		{
			name: "Config with max workers exceeding GOMAXPROCS",
			config: DNSToolkitConfig{
				SourceFiles: []string{},
				MaxWorkers:  1000,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				if tt.name == "Config with existing source file" {
					tempFile, err := os.CreateTemp("", "test_source_*.json")
					require.NoError(t, err)
					defer func() {
						if err := os.Remove(tempFile.Name()); err != nil {
							t.Logf("Failed to remove temp file: %v", err)
						}
					}()
					defer func() {
						if err := tempFile.Close(); err != nil {
							t.Logf("Failed to close temp file: %v", err)
						}
					}()

					tt.config.SourceFiles = []string{tempFile.Name()}
				}
			}

			err := tt.config.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			if tt.cleanup != nil {
				tt.cleanup()
			}
		})
	}
}

func TestLoadAppConfigEdgeCases(t *testing.T) {
	t.Parallel()

	logger := createTestLogger(t)

	_, _, err := LoadAppConfig(logger, "/non/existent/config.yml")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "opening config file")

	tempFile, err := os.CreateTemp("", "invalid_config_*.yml")
	require.NoError(t, err)
	defer func() {
		if err := tempFile.Close(); err != nil {
			t.Logf("Failed to close temp file: %v", err)
		}
	}()
	defer func() {
		if err := os.Remove(tempFile.Name()); err != nil {
			t.Logf("Failed to remove temp file: %v", err)
		}
	}()

	_, err = tempFile.WriteString("invalid: yaml: content: [")
	require.NoError(t, err)

	_, _, err = LoadAppConfig(logger, tempFile.Name())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "decoding config file")

	validYAML := `
application:
  name: TestApp
  version: 1.0.0
  description: Test application
dns_toolkit:
  source_files: []
  max_workers: 2
multilog:
  level: info
`

	tempFile2, err := os.CreateTemp("", "valid_config_*.yml")
	require.NoError(t, err)
	defer func() {
		if err := tempFile2.Close(); err != nil {
			t.Logf("Failed to close temp file: %v", err)
		}
	}()
	defer func() {
		if err := os.Remove(tempFile2.Name()); err != nil {
			t.Logf("Failed to remove temp file: %v", err)
		}
	}()

	_, err = tempFile2.WriteString(validYAML)
	require.NoError(t, err)

	_, _, err = LoadAppConfig(logger, tempFile2.Name())
	assert.Error(t, err)
}
