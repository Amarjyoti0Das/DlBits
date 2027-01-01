package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const upsertDownloadSQL = `
	INSERT INTO downloads(
		id, engine, status, title, url, dir, progress, speed,
		total_bytes, done_bytes, priority, metadata_json, error_msg, created_at, updated_at,
		source_kind, external_id, parent_id, is_group, format_id,
		playlist_index, playlist_count, is_merging, merge_progress
	) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		engine = excluded.engine,
		status = excluded.status,
		title = excluded.title,
		url = excluded.url,
		dir = excluded.dir,
		progress = excluded.progress,
		speed = excluded.speed,
		total_bytes = excluded.total_bytes,
		done_bytes = excluded.done_bytes,
		priority = excluded.priority,
		metadata_json = excluded.metadata_json,
		error_msg = excluded.error_msg,
		created_at = excluded.created_at,
		updated_at = excluded.updated_at,
		source_kind = excluded.source_kind,
		external_id = excluded.external_id,
		parent_id = excluded.parent_id,
		is_group = excluded.is_group,
		format_id = excluded.format_id,
		playlist_index = excluded.playlist_index,
		playlist_count = excluded.playlist_count,
		is_merging = excluded.is_merging,
		merge_progress = excluded.merge_progress
`

const clearSubfilesSQL = "DELETE FROM download_subfiles WHERE download_id = ?"

const insertSubfileSQL = `
	INSERT INTO download_subfiles(download_id, idx, path, length, completed, selected)
	VALUES(?, ?, ?, ?, ?, 1)
`

func upsertDownloadsTx(tx *sql.Tx, items []core.Download, priorities map[string]int, marshaled map[string]string) error {
	if len(items) == 0 {
		return nil
	}

	upsertStmt, err := tx.Prepare(upsertDownloadSQL)
	if err != nil {
		return fmt.Errorf("prepare upsert download: %w", err)
	}
	defer func() { _ = upsertStmt.Close() }()

	delSubStmt, err := tx.Prepare(clearSubfilesSQL)
	if err != nil {
		return fmt.Errorf("prepare clear subfiles: %w", err)
	}
	defer func() { _ = delSubStmt.Close() }()

	insSubStmt, err := tx.Prepare(insertSubfileSQL)
	if err != nil {
		return fmt.Errorf("prepare insert subfile: %w", err)
	}
	defer func() { _ = insSubStmt.Close() }()

	for idx, item := range items {
		if item.ExternalOnly || strings.TrimSpace(item.ID) == "" {
			continue
		}
		prio := idx
		if priorities != nil {
			if p, ok := priorities[item.ID]; ok {
				prio = p
			}
		}
		metaJSON, ok := marshaled[item.ID]
		if !ok {
			metaBytes, err := json.Marshal(item)
			if err != nil {
				return fmt.Errorf("marshal download %q: %w", item.ID, err)
			}
			metaJSON = string(metaBytes)
		}
		isGroup := 0
		if item.IsGroup {
			isGroup = 1
		}
		isMerging := 0
		if item.IsMerging {
			isMerging = 1
		}
		var mergeProgress any
		if item.MergeProgress != nil {
			mergeProgress = *item.MergeProgress
		}
		if _, err := upsertStmt.Exec(
			item.ID, string(item.Engine), string(item.Status), item.Title, item.Source, item.Dir,
			item.Progress, item.DownloadSpeed, item.TotalBytes, item.CompletedBytes, prio,
			metaJSON, item.ErrorMessage, item.AddedAt.UTC().UnixNano(), item.UpdatedAt.UTC().UnixNano(),
			string(item.SourceKind), item.ExternalID, item.ParentID, isGroup, item.Format,
			item.PlaylistIndex, item.PlaylistCount, isMerging, mergeProgress,
		); err != nil {
			return fmt.Errorf("upsert download %q: %w", item.ID, err)
		}
		if _, err := delSubStmt.Exec(item.ID); err != nil {
			return fmt.Errorf("clear subfiles %q: %w", item.ID, err)
		}
		for sIdx, sub := range item.Subfiles {
			if _, err := insSubStmt.Exec(item.ID, sIdx, sub.Title, sub.TotalBytes, sub.CompletedBytes); err != nil {
				return fmt.Errorf("insert subfile %q[%d]: %w", item.ID, sIdx, err)
			}
		}
	}
	return nil
}

func (s *SQLiteDB) LoadDownloads() ([]core.Download, error) {
	items, err := loadJSONRows[core.Download](s.db, "SELECT metadata_json FROM downloads ORDER BY priority ASC, created_at ASC, id ASC")
	if err != nil {
		return nil, fmt.Errorf("load downloads: %w", err)
	}
	return sanitizeDownloads(items), nil
}

func (s *SQLiteDB) SaveDownloads(items []core.Download) error {
	filtered := make([]core.Download, 0, len(items))
	keepIDs := make(map[string]struct{}, len(items))
	for _, item := range items {
		if item.ExternalOnly || strings.TrimSpace(item.ID) == "" {
			continue
		}
		filtered = append(filtered, item)
		keepIDs[item.ID] = struct{}{}
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin save downloads tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	existingRows, err := tx.Query("SELECT id, priority, metadata_json FROM downloads")
	if err != nil {
		return fmt.Errorf("query existing downloads: %w", err)
	}
	type existingDownloadRow struct {
		priority int
		metaJSON string
	}
	existing := make(map[string]existingDownloadRow)
	var toDelete []string
	for existingRows.Next() {
		var id, metaJSON string
		var priority int
		if err := existingRows.Scan(&id, &priority, &metaJSON); err != nil {
			_ = existingRows.Close()
			return fmt.Errorf("scan existing download row: %w", err)
		}
		if _, keep := keepIDs[id]; !keep {
			toDelete = append(toDelete, id)
		} else {
			existing[id] = existingDownloadRow{priority: priority, metaJSON: metaJSON}
		}
	}
	if err := existingRows.Err(); err != nil {
		_ = existingRows.Close()
		return fmt.Errorf("iterate existing downloads: %w", err)
	}
	_ = existingRows.Close()

	for _, id := range toDelete {
		if _, err := tx.Exec("DELETE FROM downloads WHERE id = ?", id); err != nil {
			return fmt.Errorf("delete download %q: %w", id, err)
		}
	}

	toUpsert := make([]core.Download, 0, len(filtered))
	priorities := make(map[string]int, len(filtered))
	marshaled := make(map[string]string, len(filtered))
	for idx, item := range filtered {
		metaBytes, err := json.Marshal(item)
		if err != nil {
			return fmt.Errorf("marshal download %q: %w", item.ID, err)
		}
		metaJSON := string(metaBytes)
		if prev, ok := existing[item.ID]; ok && prev.priority == idx && prev.metaJSON == metaJSON {
			continue
		}
		toUpsert = append(toUpsert, item)
		priorities[item.ID] = idx
		marshaled[item.ID] = metaJSON
	}

	if err := upsertDownloadsTx(tx, toUpsert, priorities, marshaled); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteDB) UpsertDownload(item core.Download, priority int) error {
	return s.SaveDownloadsDelta([]core.Download{item}, map[string]int{item.ID: priority}, nil)
}

func (s *SQLiteDB) DeleteDownload(id string) error {
	if strings.TrimSpace(id) == "" {
		return nil
	}
	return s.SaveDownloadsDelta(nil, nil, []string{id})
}

func (s *SQLiteDB) SaveDownloadsDelta(upserts []core.Download, priorities map[string]int, deletes []string) error {
	if len(upserts) == 0 && len(deletes) == 0 {
		return nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin save downloads delta tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if len(deletes) > 0 {
		delStmt, err := tx.Prepare("DELETE FROM downloads WHERE id = ?")
		if err != nil {
			return fmt.Errorf("prepare delete download: %w", err)
		}
		defer func() { _ = delStmt.Close() }()
		for _, id := range deletes {
			if strings.TrimSpace(id) == "" {
				continue
			}
			if _, err := delStmt.Exec(id); err != nil {
				return fmt.Errorf("delete download %q: %w", id, err)
			}
		}
	}

	if err := upsertDownloadsTx(tx, upserts, priorities, nil); err != nil {
		return err
	}

	return tx.Commit()
}

func sanitizeDownloads(items []core.Download) []core.Download {
	filtered := make([]core.Download, 0, len(items))
	for _, item := range items {
		if item.ExternalOnly || strings.TrimSpace(item.ID) == "" {
			continue
		}
		item.Title = core.SanitizeText(item.Title)
		item.ErrorMessage = core.SanitizeText(item.ErrorMessage)
		item.Progress = core.ClampProgress(item.Progress)
		filtered = append(filtered, item)
	}
	return filtered
}
