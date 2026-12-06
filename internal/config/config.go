package config

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/phani-kb/dns-toolkit/internal/constants"
	"github.com/phani-kb/multilog"
	"gopkg.in/yaml.v2"
)

type NameFilter struct {
	Contains    []string `yaml:"contains,omitempty"`
	NotContains []string `yaml:"not_contains,omitempty"`
}

type SourceFilters struct {
	Name      NameFilter `yaml:"name,omitempty"`
	Type      string     `yaml:"type,omitempty"`
	Frequency string     `yaml:"frequency,omitempty"`
	Category  NameFilter `yaml:"category,omitempty"`
	Group     string     `yaml:"group,omitempty"`
	ListType  string     `yaml:"list_type,omitempty"`
	Countries NameFilter `yaml:"countries,omitempty"`
}

type FilesChecksumConfig struct {
	Algorithm string `yaml:"algorithm"`
	Enabled   bool   `yaml:"enabled"`
}

type downloadRateLimitConfig struct {
	IntervalMs int `yaml:"interval_ms,omitempty"`
	Burst      int `yaml:"burst,omitempty"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

type DNSToolkitConfig struct {
	Database                  DatabaseConfig          `yaml:"database,omitempty"`
	SourceFiles               []string                `yaml:"source_files"`
	SkipCertVerificationHosts []string                `yaml:"skip_cert_verification_hosts,omitempty"`
	Folders                   FoldersConfig           `yaml:"folders"`
	SourceFilters             SourceFilters           `yaml:"source_filters"`
	FilesChecksum             FilesChecksumConfig     `yaml:"files_checksum"`
	Override                  OverrideConfig          `yaml:"override,omitempty"`
	DownloadRateLimit         downloadRateLimitConfig `yaml:"download_rate_limit,omitempty"`
	MaxWorkers                int                     `yaml:"max_workers"`
	MaxRetries                int                     `yaml:"max_retries"`
	SkipCertVerification      bool                    `yaml:"skip_cert_verification,omitempty"`
	SkipNameSpecialCharsCheck bool                    `yaml:"skip_name_special_chars_check,omitempty"`
	MinOverlapPercent         float64                 `yaml:"min_overlap_percent,omitempty"`
}

type OverrideConfig struct {
	Thresholds []ThresholdConfig `yaml:"thresholds"`
	Enabled    bool              `yaml:"enabled"`
}

type ThresholdConfig struct {
	Name       string `yaml:"name"`
	MinSources int    `yaml:"min_sources,omitempty"`
	MaxSources int    `yaml:"max_sources,omitempty"`
}

func (dc *DNSToolkitConfig) Validate() error {
	if len(dc.SourceFiles) == 0 {
		return errors.New("at least one source file is required")
	}
	for _, sourceFile := range dc.SourceFiles {
		if err := validateSourceFile(sourceFile); err != nil {
			return fmt.Errorf("source file %s not found: %w", sourceFile, err)
		}
	}

	if dc.MaxWorkers > runtime.GOMAXPROCS(0) {
		dc.MaxWorkers = runtime.GOMAXPROCS(0)
	}

	return nil
}

func (dc *DNSToolkitConfig) GetMinOverlapPercent() float64 {
	if dc.MinOverlapPercent != 0 {
		return dc.MinOverlapPercent
	}
	return constants.MinOverlapPercent
}

// validateSourceFile checks if a source file exists, handling relative paths in test mode
func validateSourceFile(sourceFile string) error {
	resolvedPath := resolveFilePath(sourceFile)
	_, err := os.Stat(resolvedPath)
	return err
}

type FoldersConfig struct {
	Download  string `yaml:"download"`
	Processed string `yaml:"processed"`
	Summary   string `yaml:"summary"`
	Archive   string `yaml:"archive"`
	Output    string `yaml:"output"`
	Summaries string `yaml:"summaries"`
	Backup    string `yaml:"backup"`
}

type AppConfig struct { // nolint: govet
	DNSToolkit  DNSToolkitConfig  `yaml:"dns_toolkit"`
	Application ApplicationConfig `yaml:"application"`
	Multilog    interface{}       `yaml:"multilog"`
}

func (ac *AppConfig) Validate() error {
	if err := ac.Application.Validate(); err != nil {
		return errors.New("application validation failed, " + err.Error())
	}
	if err := ac.DNSToolkit.Validate(); err != nil {
		return errors.New("dns toolkit validation failed, " + err.Error())
	}
	if ac.Multilog == nil {
		return errors.New("multilog configuration is required")
	}

	return nil
}

type ApplicationConfig struct {
	Name        string `yaml:"name"`
	Version     string `yaml:"version"`
	Description string `yaml:"description"`
}

func (ac *ApplicationConfig) Validate() error {
	if ac.Name == "" {
		return errors.New("application name is required")
	}
	if ac.Version == "" {
		return errors.New("application version is required")
	}
	if ac.Description == "" {
		return errors.New("application description is required")
	}
	return nil
}

func LoadAppConfig(logger *multilog.Logger, configPath string) (AppConfig, []SourcesConfig, error) {
	file, err := os.Open(configPath)
	if err != nil {
		return AppConfig{}, nil, fmt.Errorf("opening config file: %w", err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			logger.Errorf("Error closing config file: %v", err)
		}
	}(file)

	var appConfig AppConfig
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&appConfig); err != nil {
		return AppConfig{}, nil, fmt.Errorf("decoding config file: %w", err)
	}

	if err := ValidateAppConfig(appConfig); err != nil {
		return AppConfig{}, nil, err
	}

	var sourcesConfigs []SourcesConfig
	for _, sourceFile := range appConfig.DNSToolkit.SourceFiles {
		sourcesConfig, err := LoadSourcesConfig(logger, sourceFile)
		if err != nil {
			return AppConfig{}, nil, fmt.Errorf("loading sources config %s: %w", sourceFile, err)
		}

		if len(sourcesConfig.Sources) == 0 {
			logger.Debugf("Skipping empty sources config during app config load: %s", sourceFile)
			continue
		}

		// Validate the sources config with the AppConfig
		if err := sourcesConfig.ValidateWithConfig(&appConfig); err != nil {
			return AppConfig{}, nil, fmt.Errorf("validating sources config %s: %w", sourceFile, err)
		}

		sourcesConfigs = append(sourcesConfigs, sourcesConfig)
	}

	return appConfig, sourcesConfigs, nil
}

func GetGenericSourceType(sourceType string) string {
	if alias, exists := constants.GenericSourceTypeAliases[sourceType]; exists {
		return alias
	}

	for _, genericType := range constants.GenericSourceTypes {
		if strings.HasPrefix(sourceType, genericType) {
			return genericType
		}
	}
	return sourceType
}

func IsEnabledSource(sourceName string, sourceConfigs []SourcesConfig, _ AppConfig) bool {
	for _, sourcesConfig := range sourceConfigs {
		for _, source := range sourcesConfig.Sources {
			if source.Name == sourceName {
				return source.IsEnabled()
			}
		}
	}
	return false
}
