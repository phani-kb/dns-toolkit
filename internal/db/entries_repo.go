package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/phani-kb/dns-toolkit/internal/constants"
)

type EntriesRepo struct {
	db *DB
}

func NewEntriesRepo(db *DB) *EntriesRepo {
	return &EntriesRepo{db: db}
}

type EntryRow struct {
	Entry             string
	GenericSourceType string
	ActualSourceType  string
	ListType          string
	Valid             bool
	MustConsider      bool
}

type EntryGroupRow struct {
	SourceType string
	ListType   string
	GroupName  string
}

type EntryCategoryRow struct {
	SourceType string
	ListType   string
	Category   string
}

// ReplaceSourceData rewrites all processed-entry rows for a source in one transaction.
func (r *EntriesRepo) ReplaceSourceData(
	ctx context.Context,
	sourceID int64,
	entries []EntryRow,
	groups []EntryGroupRow,
	categories []EntryCategoryRow,
) error {
	if sourceID <= 0 {
		return fmt.Errorf("invalid source id: %d", sourceID)
	}

	return r.db.InTransaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.Exec("delete from "+constants.TableEntryCategories+" WHERE source_id = ?", sourceID); err != nil {
			return fmt.Errorf("clearing entry categories for source %d: %w", sourceID, err)
		}
		if _, err := tx.Exec("delete from "+constants.TableEntryGroups+" WHERE source_id = ?", sourceID); err != nil {
			return fmt.Errorf("clearing entry groups for source %d: %w", sourceID, err)
		}
		if _, err := tx.Exec("delete from "+constants.TableEntries+" WHERE source_id = ?", sourceID); err != nil {
			return fmt.Errorf("clearing entries for source %d: %w", sourceID, err)
		}

		if err := insertEntryRowsBatch(ctx, tx, sourceID, dedupeEntryRows(entries)); err != nil {
			return fmt.Errorf("inserting entries for source %d: %w", sourceID, err)
		}

		if err := insertEntryGroupRowsBatch(ctx, tx, sourceID, dedupeEntryGroupRows(groups)); err != nil {
			return fmt.Errorf("inserting entry groups for source %d: %w", sourceID, err)
		}

		if err := insertEntryCategoryRowsBatch(ctx, tx, sourceID, dedupeEntryCategoryRows(categories)); err != nil {
			return fmt.Errorf("inserting entry categories for source %d: %w", sourceID, err)
		}

		return nil
	})
}

func insertEntryRowsBatch(ctx context.Context, tx *sql.Tx, sourceID int64, rows []EntryRow) error {
	if len(rows) == 0 {
		return nil
	}

	const cols = 7
	batchSize := constants.BulkInsertBatchSize
	for i := 0; i < len(rows); i += batchSize {
		end := min(i+batchSize, len(rows))
		batch := rows[i:end]

		var query strings.Builder
		query.WriteString("insert or ignore into ")
		query.WriteString(constants.TableEntries)
		query.WriteString(
			" (source_id, entry, generic_source_type, actual_source_type, list_type, valid, must_consider) VALUES ",
		)

		args := make([]any, 0, len(batch)*cols)
		added := 0
		for _, row := range batch {
			if row.Entry == "" || row.GenericSourceType == "" || row.ActualSourceType == "" || row.ListType == "" {
				continue
			}
			if added > 0 {
				query.WriteByte(',')
			}
			query.WriteString("(?, ?, ?, ?, ?, ?, ?)")
			args = append(args,
				sourceID,
				row.Entry,
				row.GenericSourceType,
				row.ActualSourceType,
				row.ListType,
				boolToInt(row.Valid),
				boolToInt(row.MustConsider),
			)
			added++
		}

		if added == 0 {
			continue
		}

		if _, err := tx.ExecContext(ctx, query.String(), args...); err != nil {
			return err
		}
	}

	return nil
}

func insertFourColBatch(
	ctx context.Context,
	tx *sql.Tx,
	sourceID int64,
	table, columns string,
	rows [][]string,
) error {
	if len(rows) == 0 {
		return nil
	}

	const cols = 4
	batchSize := constants.BulkInsertBatchSize
	for i := 0; i < len(rows); i += batchSize {
		end := min(i+batchSize, len(rows))
		batch := rows[i:end]

		var query strings.Builder
		query.WriteString("insert or ignore into ")
		query.WriteString(table)
		query.WriteString(" (")
		query.WriteString(columns)
		query.WriteString(") VALUES ")

		args := make([]any, 0, len(batch)*cols)
		added := 0
		for _, row := range batch {
			if row[0] == "" || row[1] == "" || row[2] == "" {
				continue
			}
			if added > 0 {
				query.WriteByte(',')
			}
			query.WriteString("(?, ?, ?, ?)")
			args = append(args, sourceID, row[0], row[1], row[2])
			added++
		}

		if added == 0 {
			continue
		}

		if _, err := tx.ExecContext(ctx, query.String(), args...); err != nil {
			return err
		}
	}

	return nil
}

func insertEntryGroupRowsBatch(ctx context.Context, tx *sql.Tx, sourceID int64, rows []EntryGroupRow) error {
	converted := make([][]string, len(rows))
	for i, r := range rows {
		converted[i] = []string{r.SourceType, r.ListType, r.GroupName}
	}
	return insertFourColBatch(ctx, tx, sourceID,
		constants.TableEntryGroups, "source_id, source_type, list_type, group_name",
		converted)
}

func insertEntryCategoryRowsBatch(ctx context.Context, tx *sql.Tx, sourceID int64, rows []EntryCategoryRow) error {
	converted := make([][]string, len(rows))
	for i, r := range rows {
		converted[i] = []string{r.SourceType, r.ListType, r.Category}
	}
	return insertFourColBatch(ctx, tx, sourceID,
		constants.TableEntryCategories, "source_id, source_type, list_type, category",
		converted)
}

type AllEntryCountRow struct {
	Entry             string
	GenericSourceType string
	BlockCount        int
	AllowCount        int
}

func (r *EntriesRepo) GetAllEntryCounts(_ context.Context) ([]AllEntryCountRow, error) {
	query := `
		select
			e.entry,
			e.generic_source_type,
			count(distinct case when e.list_type = 'blocklist' then s.name end) as block_count,
			count(distinct case when e.list_type = 'allowlist' then s.name end) as allow_count
		from ` + constants.TableEntries + ` e
		JOIN ` + constants.TableSources + ` s ON s.id = e.source_id
		WHERE e.valid = 1
			AND s.disabled = 0
			AND s.skip_general_consolidation = 0
		GROUP BY e.entry, e.generic_source_type
		ORDER BY e.entry
	`

	rows, err := r.db.readConn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("querying all entry counts: %w", err)
	}
	defer rows.Close() // nolint: errcheck

	var results []AllEntryCountRow
	for rows.Next() {
		var row AllEntryCountRow
		if err := rows.Scan(
			&row.Entry,
			&row.GenericSourceType,
			&row.BlockCount,
			&row.AllowCount,
		); err != nil {
			return nil, fmt.Errorf("scanning entry count row: %w", err)
		}
		results = append(results, row)
	}
	return results, rows.Err()
}

func (r *EntriesRepo) GetSourcesForEntry(
	_ context.Context,
	entry, genericSourceType string,
) (blockSources, allowSources []string, err error) {
	query := `
		select s.name, e.list_type
		from ` + constants.TableEntries + ` e
		JOIN ` + constants.TableSources + ` s ON s.id = e.source_id
		WHERE e.entry = ?
			AND e.generic_source_type = ?
			AND e.valid = 1
			AND s.disabled = 0
			AND s.skip_general_consolidation = 0
		ORDER BY s.name
	`

	rows, err2 := r.db.readConn.Query(query, entry, genericSourceType)
	if err2 != nil {
		return nil, nil, fmt.Errorf("querying sources for entry: %w", err2)
	}
	defer rows.Close() // nolint: errcheck

	for rows.Next() {
		var name, listType string
		if err2 := rows.Scan(&name, &listType); err2 != nil {
			return nil, nil, fmt.Errorf("scanning source row: %w", err2)
		}
		switch listType {
		case "blocklist":
			blockSources = append(blockSources, name)
		case "allowlist":
			allowSources = append(allowSources, name)
		}
	}
	return blockSources, allowSources, rows.Err()
}

func dedupeEntryRows(rows []EntryRow) []EntryRow {
	if len(rows) == 0 {
		return nil
	}
	type key struct{ e, g, a, l string }
	result := make([]EntryRow, 0, len(rows))
	seen := make(map[key]struct{}, len(rows))
	for _, row := range rows {
		k := key{row.Entry, row.GenericSourceType, row.ActualSourceType, row.ListType}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		result = append(result, row)
	}
	return result
}

func dedupeEntryGroupRows(rows []EntryGroupRow) []EntryGroupRow {
	if len(rows) == 0 {
		return nil
	}

	result := make([]EntryGroupRow, 0, len(rows))
	seen := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		key := fmt.Sprintf("%s|%s|%s", row.SourceType, row.ListType, row.GroupName)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, row)
	}

	return result
}

func dedupeEntryCategoryRows(rows []EntryCategoryRow) []EntryCategoryRow {
	if len(rows) == 0 {
		return nil
	}

	result := make([]EntryCategoryRow, 0, len(rows))
	seen := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		key := fmt.Sprintf("%s|%s|%s", row.SourceType, row.ListType, row.Category)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, row)
	}

	return result
}

// ConsolidationEntry represents an entry for consolidation with its metadata.
type ConsolidationEntry struct {
	Entry             string
	GenericSourceType string
	ActualSourceType  string
	ListType          string
	SourceName        string
	MustConsider      bool
}

// GetEntriesForGeneralConsolidation returns all valid entries for general consolidation
// (not filtered by group or category).
func (r *EntriesRepo) GetEntriesForGeneralConsolidation(
	_ context.Context,
	genericSourceType string,
	listType string,
) ([]ConsolidationEntry, error) {
	query := `
		select distinct
			e.entry,
			e.generic_source_type,
			e.actual_source_type,
			e.list_type,
			e.must_consider,
			s.name
		from ` + constants.TableEntries + ` e
		JOIN ` + constants.TableSources + ` s ON s.id = e.source_id
		WHERE e.generic_source_type = ?
			AND e.list_type = ?
			AND e.valid = 1
			AND s.disabled = 0
			AND s.skip_general_consolidation = 0
		ORDER BY e.entry
	`

	rows, err := r.db.readConn.Query(query, genericSourceType, listType)
	if err != nil {
		return nil, fmt.Errorf("querying entries for general consolidation: %w", err)
	}
	defer rows.Close() // nolint: errcheck

	var results []ConsolidationEntry
	for rows.Next() {
		var entry ConsolidationEntry
		var mustConsiderInt int
		if err := rows.Scan(
			&entry.Entry,
			&entry.GenericSourceType,
			&entry.ActualSourceType,
			&entry.ListType,
			&mustConsiderInt,
			&entry.SourceName,
		); err != nil {
			return nil, fmt.Errorf("scanning entry row: %w", err)
		}
		entry.MustConsider = mustConsiderInt == 1
		results = append(results, entry)
	}
	return results, rows.Err()
}

// GetInvalidEntriesForGeneralConsolidation returns all invalid entries for general consolidation.
func (r *EntriesRepo) GetInvalidEntriesForGeneralConsolidation(
	_ context.Context,
	genericSourceType string,
	listType string,
) ([]ConsolidationEntry, error) {
	query := `
		select distinct
			e.entry,
			e.generic_source_type,
			e.actual_source_type,
			e.list_type,
			e.must_consider,
			s.name
		from ` + constants.TableEntries + ` e
		JOIN ` + constants.TableSources + ` s ON s.id = e.source_id
		WHERE e.generic_source_type = ?
			AND e.list_type = ?
			AND e.valid = 0
			AND s.disabled = 0
			AND s.skip_general_consolidation = 0
		ORDER BY e.entry
	`

	rows, err := r.db.readConn.Query(query, genericSourceType, listType)
	if err != nil {
		return nil, fmt.Errorf("querying invalid entries for general consolidation: %w", err)
	}
	defer rows.Close() // nolint: errcheck

	var results []ConsolidationEntry
	for rows.Next() {
		var entry ConsolidationEntry
		var mustConsiderInt int
		if err := rows.Scan(
			&entry.Entry,
			&entry.GenericSourceType,
			&entry.ActualSourceType,
			&entry.ListType,
			&mustConsiderInt,
			&entry.SourceName,
		); err != nil {
			return nil, fmt.Errorf("scanning invalid entry row: %w", err)
		}
		entry.MustConsider = mustConsiderInt == 1
		results = append(results, entry)
	}
	return results, rows.Err()
}

// GetGenericSourceTypes returns unique generic source types from entries.
func (r *EntriesRepo) GetGenericSourceTypes(_ context.Context) ([]string, error) {
	query := `
		select distinct e.generic_source_type
		from ` + constants.TableEntries + ` e
		JOIN ` + constants.TableSources + ` s ON s.id = e.source_id
		WHERE s.disabled = 0
			AND e.valid = 1
		ORDER BY e.generic_source_type COLLATE NOCASE
	`

	rows, err := r.db.readConn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("querying generic source types: %w", err)
	}
	defer rows.Close() // nolint: errcheck

	var types []string
	for rows.Next() {
		var gst string
		if err := rows.Scan(&gst); err != nil {
			return nil, fmt.Errorf("scanning source type: %w", err)
		}
		types = append(types, gst)
	}
	return types, rows.Err()
}

var entrySecondaryIndexes = []struct{ name, ddl string }{
	{
		"idx_entries_lookup",
		"CREATE INDEX IF NOT EXISTS idx_entries_lookup ON " +
			constants.TableEntries +
			" (entry, generic_source_type, list_type)",
	},
	{
		"idx_entries_source",
		"CREATE INDEX IF NOT EXISTS idx_entries_source ON " + constants.TableEntries + " (source_id, generic_source_type)",
	},
	{
		"idx_entries_source_type_list",
		"CREATE INDEX IF NOT EXISTS idx_entries_source_type_list ON " +
			constants.TableEntries +
			" (source_id, actual_source_type, list_type)",
	},
	{
		"idx_entries_consolidation",
		"CREATE INDEX IF NOT EXISTS idx_entries_consolidation ON " +
			constants.TableEntries +
			" (generic_source_type, list_type, valid, entry, source_id)",
	},
}

func (r *EntriesRepo) DropSecondaryIndexes(ctx context.Context) error {
	for _, idx := range entrySecondaryIndexes {
		if _, err := r.db.writeConn.ExecContext(ctx, "DROP INDEX IF EXISTS "+idx.name); err != nil {
			return fmt.Errorf("dropping %s: %w", idx.name, err)
		}
	}
	return nil
}

func (r *EntriesRepo) RecreateSecondaryIndexes(ctx context.Context) error {
	ctx = context.WithoutCancel(ctx) // so indexes are always there
	for _, idx := range entrySecondaryIndexes {
		if _, err := r.db.writeConn.ExecContext(ctx, idx.ddl); err != nil {
			return fmt.Errorf("creating %s: %w", idx.name, err)
		}
	}
	return nil
}

// CountEntriesForSource returns how many entry rows already exist for a source.
func (r *EntriesRepo) CountEntriesForSource(ctx context.Context, sourceID int64) (int64, error) {
	var n int64
	err := r.db.readConn.QueryRowContext(ctx,
		"select count(1) from "+constants.TableEntries+" WHERE source_id = ?",
		sourceID,
	).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("counting entries for source %d: %w", sourceID, err)
	}
	return n, nil
}
