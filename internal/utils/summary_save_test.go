package utils

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	c "github.com/phani-kb/dns-toolkit/internal/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveSummary(t *testing.T) {
	t.Parallel()

	logger := createTestLogger(t)

	tempDir, err := os.MkdirTemp("", "test_save_summary_*")
	require.NoError(t, err)
	defer func() {
		err := os.RemoveAll(tempDir)
		if err != nil {
			t.Logf("Failed to remove temp directory: %v", err)
		}
	}()

	summaryFile := filepath.Join(tempDir, "test_summary.json")

	summary := c.ProcessedSummary{
		Name: "test-source",
		ValidFiles: []c.ProcessedFile{
			{GenericSourceType: "domain"},
		},
		InvalidFiles: []c.ProcessedFile{
			{GenericSourceType: "ip"},
		},
	}

	lessFunc := func(i, j c.ProcessedSummary) bool {
		return i.Name < j.Name
	}

	count := SaveSummary(logger, summary, summaryFile, lessFunc)
	assert.Equal(t, 1, count)

	assert.FileExists(t, summaryFile)

	content, err := os.ReadFile(summaryFile)
	require.NoError(t, err)

	var savedSummaries []c.ProcessedSummary
	err = json.Unmarshal(content, &savedSummaries)
	require.NoError(t, err)

	assert.Len(t, savedSummaries, 1)
	assert.Equal(t, "test-source", savedSummaries[0].Name)
}

func TestSaveSummaries(t *testing.T) {
	t.Parallel()

	logger := createTestLogger(t)

	tempDir, err := os.MkdirTemp("", "test_save_summaries_*")
	require.NoError(t, err)
	defer func(path string) {
		err := os.RemoveAll(path)
		if err != nil {
			t.Logf("Failed to remove temp directory: %v", err)
		}
	}(tempDir)

	summaryFile := filepath.Join(tempDir, "test_summaries.json")

	summaries := []c.ProcessedSummary{
		{
			Name: "source-b",
			ValidFiles: []c.ProcessedFile{
				{GenericSourceType: "domain"},
			},
		},
		{
			Name: "source-a",
			ValidFiles: []c.ProcessedFile{
				{GenericSourceType: "ip"},
			},
		},
	}

	lessFunc := func(i, j c.ProcessedSummary) bool {
		return i.Name < j.Name
	}

	count, err := SaveSummaries(logger, summaries, summaryFile, lessFunc)
	assert.NoError(t, err)
	assert.Equal(t, 2, count)

	content, err := os.ReadFile(summaryFile)
	require.NoError(t, err)

	var savedSummaries []c.ProcessedSummary
	err = json.Unmarshal(content, &savedSummaries)
	require.NoError(t, err)

	assert.Len(t, savedSummaries, 2)
	assert.Equal(t, "source-a", savedSummaries[0].Name)
	assert.Equal(t, "source-b", savedSummaries[1].Name)

	emptyFile := filepath.Join(tempDir, "empty_summaries.json")
	count, err = SaveSummaries(logger, []c.ProcessedSummary{}, emptyFile, lessFunc)
	assert.NoError(t, err)
	assert.Equal(t, 0, count)
	testBackupFile := filepath.Join(tempDir, "backup_test.json")

	count, err = SaveSummaries(logger, summaries, testBackupFile, lessFunc)
	assert.NoError(t, err)
	assert.Equal(t, 2, count)

	originalModTime := time.Now().Add(-time.Hour)
	err = os.Chtimes(testBackupFile, originalModTime, originalModTime)
	require.NoError(t, err)

	count, err = SaveSummaries(logger, summaries, testBackupFile, lessFunc)
	assert.NoError(t, err)
	assert.Equal(t, 2, count)

	backupPattern := "backup_test_*.json"
	if matches, err := filepath.Glob(filepath.Join("data/backup", backupPattern)); err == nil {
		for _, match := range matches {
			if err := os.Remove(match); err != nil {
				t.Logf("Failed to remove backup file %s: %v", match, err)
			}
		}
	}

	invalidFile := "/non/existent/dir/summaries.json"
	count, err = SaveSummaries(logger, summaries, invalidFile, lessFunc)
	assert.Error(t, err)
	assert.Equal(t, 0, count)
}

func TestGetFilesFromSummaries(t *testing.T) {
	t.Parallel()

	summaries := []c.ProcessedSummary{
		{
			Name: "source1",
			ValidFiles: []c.ProcessedFile{
				{GenericSourceType: "domain"},
				{GenericSourceType: "ip"},
			},
			InvalidFiles: []c.ProcessedFile{
				{GenericSourceType: "domain"},
			},
		},
		{
			Name: "source2",
			ValidFiles: []c.ProcessedFile{
				{GenericSourceType: "url"},
			},
		},
	}

	files := GetFilesFromSummaries(summaries, "processed")
	assert.IsType(t, map[string]c.ProcessedSummary{}, files)
}

func TestGetFilePathForSummary(t *testing.T) {
	t.Parallel()

	summary := c.ProcessedSummary{
		Name: "test-source",
	}

	summaryType := "processed"

	filePath := getFilePathForSummary(summary, summaryType)

	assert.IsType(t, "", filePath)
}
