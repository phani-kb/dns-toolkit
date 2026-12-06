package cmd

import (
	"context"
	"os"
	"runtime"

	c "github.com/phani-kb/dns-toolkit/internal/common"
	cfg "github.com/phani-kb/dns-toolkit/internal/config"
	"github.com/phani-kb/dns-toolkit/internal/constants"
	idb "github.com/phani-kb/dns-toolkit/internal/db"
	r "github.com/phani-kb/dns-toolkit/internal/processors"
	u "github.com/phani-kb/dns-toolkit/internal/utils"
	"github.com/phani-kb/multilog"
	"github.com/spf13/cobra"
)

// processCmd is the cobra command for processing downloaded files.
// It extracts and validates content from the files, categorizing them into valid and invalid entries.
var processCmd = &cobra.Command{
	Use:   "process",
	Short: "Process downloaded files",
	Run: func(cmd *cobra.Command, args []string) {
		forceProcess, getBoolErr := cmd.Flags().GetBool("force")
		if getBoolErr != nil {
			Logger.Warnf("Failed to parse --force flag (defaulting to false): %v", getBoolErr)
			forceProcess = false
		}

		if err := u.EnsureDirectoryExists(Logger, constants.SummaryDir); err != nil {
			Logger.Errorf("Failed to create summary directory: %v", err)
			os.Exit(1)
		}

		ctx := context.Background()
		processAllSources(ctx, Logger, forceProcess)
	},
}

// processAllSources processes all downloaded source files.
//
// Parameters:
//   - ctx: Context for cancellation
//   - logger: Logger for recording operations and errors
//   - forceProcess: If true, forces processing of all sources regardless of checksum
func processAllSources(
	ctx context.Context,
	logger *multilog.Logger,
	forceProcess bool,
) {
	downloadSummaries, err := loadDownloadSummaries(ctx, logger)
	if err != nil {
		logger.Errorf("Loading download summaries error: %v", err)
		return
	}

	dbPath := getDBPath()
	database, err := idb.Open(ctx, logger, dbPath, false)
	if err != nil {
		logger.Errorf("Failed to open database(%v): %v", dbPath, err)
		return
	}
	defer database.CloseLogError(logger)

	sourcesRepo := idb.NewSourcesRepo(database)
	entriesRepo := idb.NewEntriesRepo(database)
	downloadsRepo := idb.NewDownloadsRepo(database)

	err = entriesRepo.DropSecondaryIndexes(ctx)
	if err != nil {
		logger.Errorf("Failed to drop secondary indexes: %v", err)
		return
	}

	maxWorkers := getProcessMaxWorkers()
	logger.Infof("Using worker pool with %d worker(s) for processing", maxWorkers)
	workerPool := c.NewDTWorkerPool(maxWorkers)

	skippedCount := 0
	excludedCount := 0

	for _, summary := range downloadSummaries {
		if summary.Error != "" {
			logger.Warnf("Skipping processing for %s: %s", summary.Name, summary.Error)
			excludedCount++
			continue
		}
		if !cfg.IsEnabledSource(summary.Name, SourcesConfigs, *AppConfig) {
			logger.Debugf("Skipping processing for %s: source is disabled", summary.Name)
			excludedCount++
			continue
		}

		sourceID, sourceIDErr := sourcesRepo.GetSourceIDByName(ctx, summary.Name)
		if sourceIDErr != nil {
			logger.Warnf(
				"Source ID lookup failed for %s; processing output will not be persisted to entries tables: %v",
				summary.Name,
				sourceIDErr,
			)
			sourceID = 0
		}

		if !forceProcess && sourceID > 0 &&
			canSkipProcessing(ctx, logger, downloadsRepo, entriesRepo, sourceID, summary) {
			skippedCount++
			logger.Infof("Skipping %s (unchanged, entries present)", summary.Name)
			continue
		}

		if forceProcess && sourceID > 0 {
			logger.Debugf("Force processing enabled for %s; ignoring checksum", summary.Name)
		}

		summary := summary
		sourceIDLocal := sourceID
		workerPool.Submit(func() {
			select {
			case <-ctx.Done():
				logger.Warnf("Processing cancelled for %s: %v", summary.Name, ctx.Err())
				return
			default:
			}

			processSourceFileAndPersist(
				ctx,
				logger,
				summary,
				sourceIDLocal,
				entriesRepo,
				downloadsRepo,
			)
		})
	}

	workerPool.Wait()

	processedCount := len(downloadSummaries) - skippedCount - excludedCount
	logger.Infof("Process: %d source(s), %d processed, %d skipped (unchanged), %d excluded (disabled/error)",
		len(downloadSummaries), processedCount, skippedCount, excludedCount)

	err = entriesRepo.RecreateSecondaryIndexes(ctx)
	if err != nil {
		logger.Errorf("Failed to recreate secondary indexes: %v", err)
	}
}

func processSourceFileAndPersist(
	ctx context.Context,
	logger *multilog.Logger,
	summary c.DownloadSummary,
	sourceID int64,
	entriesRepo *idb.EntriesRepo,
	downloadsRepo *idb.DownloadsRepo,
) {
	content, err := os.ReadFile(summary.Filepath)
	if err != nil {
		logger.Errorf("Reading file error: %v (file: %s)", err, summary.Filepath)
		return
	}
	contentStr := string(content)

	entryRows := make([]idb.EntryRow, 0, 4096)
	groupRows := make([]idb.EntryGroupRow, 0)
	categoryRows := make([]idb.EntryCategoryRow, 0)

	for _, sourceTypeObj := range summary.GetSourceTypes() {
		sourceTypeName := sourceTypeObj.Name
		for _, listTypeObj := range sourceTypeObj.GetListTypes() {
			listTypeName := listTypeObj.Name
			mustConsider := listTypeObj.MustConsider
			validEntries, invalidEntries := extractEntriesByType(logger, contentStr, sourceTypeName, listTypeName)
			if entriesRepo != nil && sourceID > 0 {
				genericSourceType := cfg.GetGenericSourceType(sourceTypeName)
				for _, entry := range validEntries {
					entryRows = append(entryRows, idb.EntryRow{
						Entry:             entry,
						GenericSourceType: genericSourceType,
						ActualSourceType:  sourceTypeName,
						ListType:          listTypeName,
						Valid:             true,
						MustConsider:      mustConsider,
					})
				}
				for _, entry := range invalidEntries {
					entryRows = append(entryRows, idb.EntryRow{
						Entry:             entry,
						GenericSourceType: genericSourceType,
						ActualSourceType:  sourceTypeName,
						ListType:          listTypeName,
						Valid:             false,
						MustConsider:      mustConsider,
					})
				}
				for _, group := range listTypeObj.Groups {
					groupRows = append(groupRows, idb.EntryGroupRow{
						SourceType: sourceTypeName,
						ListType:   listTypeName,
						GroupName:  group,
					})
				}
				for _, category := range summary.Categories {
					categoryRows = append(categoryRows, idb.EntryCategoryRow{
						SourceType: sourceTypeName,
						ListType:   listTypeName,
						Category:   category,
					})
				}
			}
			logger.Infof(
				"Processed %s (%s-%s): %d valid, %d invalid",
				summary.Name,
				sourceTypeName,
				listTypeName,
				len(validEntries),
				len(invalidEntries),
			)
		}

	}

	if entriesRepo != nil && sourceID > 0 {
		err := entriesRepo.ReplaceSourceData(ctx, sourceID, entryRows, groupRows, categoryRows)
		if err != nil {
			logger.Errorf("Persisting processed entries failed for %s: %v", summary.Name, err)
		} else if downloadsRepo != nil {
			if summary.Checksum != "" {
				if setErr := downloadsRepo.SetLastProcessedChecksum(ctx, sourceID, summary.Checksum); setErr != nil {
					logger.Warnf("Failed to update last_processed_checksum for %s: %v", summary.Name, setErr)
				}
			}
			if setErr := downloadsRepo.SetLastProcessedTimestamp(ctx, sourceID, u.GetTimestamp()); setErr != nil {
				logger.Warnf("Failed to update last_processed_timestamp for %s: %v", summary.Name, setErr)
			}
		}
	}
}

// extractEntriesByType extracts entries from content based on the source type.
// It uses either built-in regex patterns or custom processors to extract entries.
//
// Parameters:
//   - logger: Logger for recording operations and errors
//   - content: The content to process
//   - sourceType: Type of source (domain, ipv4, etc.)
//   - listType: Type of list (allowlist, blocklist, etc.)
//
// Returns:
//   - A slice of valid entries
//   - A slice of invalid entries
func extractEntriesByType(
	logger *multilog.Logger,
	content string,
	sourceType string,
	listType string,
) ([]string, []string) {
	var validEntries, invalidEntries []string

	if sourceType == constants.SourceTypeDomain {
		vEntries, iEntries := u.ExtractDomains(content)
		validEntries = append(validEntries, vEntries...)
		invalidEntries = append(invalidEntries, iEntries...)
	} else if regex, exists := constants.SourceTypeRegexMap[sourceType]; exists {
		vEntries, iEntries := u.ExtractEntriesWithRegex(content, regex)
		validEntries = append(validEntries, vEntries...)
		invalidEntries = append(invalidEntries, iEntries...)
	} else if processor, exists := r.Processors.GetProcessor(sourceType, listType); exists {
		vEntries, iEntries := processor.Process(logger, content)
		validEntries = append(validEntries, vEntries...)
		invalidEntries = append(invalidEntries, iEntries...)
	} else {
		logger.Warnf("Unsupported source type: %s", sourceType)
	}

	return u.RemoveDuplicates(validEntries), u.RemoveDuplicates(invalidEntries)
}

func canSkipProcessing(
	ctx context.Context,
	logger *multilog.Logger,
	downloadsRepo *idb.DownloadsRepo,
	entriesRepo *idb.EntriesRepo,
	sourceID int64,
	downloadSummary c.DownloadSummary,
) bool {
	if downloadSummary.Checksum == "" {
		return false
	}

	lastProcessed := downloadsRepo.GetLastProcessedChecksum(ctx, sourceID)
	if lastProcessed == "" || lastProcessed != downloadSummary.Checksum {
		return false
	}

	count, err := entriesRepo.CountEntriesForSource(ctx, sourceID)
	if err != nil {
		logger.Warnf("Skip-check: entry count failed for source %d (%s): %v; will process",
			sourceID, downloadSummary.Name, err)
		return false
	}
	if count == 0 {
		logger.Debugf("Source %s checksum matches but has 0 entries; processing", downloadSummary.Name)
		return false
	}

	return true
}

func getProcessMaxWorkers() int {
	maxWorkers := runtime.GOMAXPROCS(0)
	if AppConfig != nil && AppConfig.DNSToolkit.MaxWorkers > 0 {
		maxWorkers = AppConfig.DNSToolkit.MaxWorkers
	}
	return max(maxWorkers, 1)
}

func init() {
	processCmd.Flags().Bool("force", false, "Force processing of all sources (ignore last_processed checksum skip)")
}
