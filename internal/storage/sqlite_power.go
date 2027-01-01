package storage

import (
	"database/sql"
	"encoding/json"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func loadJSONRows[T any](db *sql.DB, query string) ([]T, error) {
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]T, 0)
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var item T
		if err := json.Unmarshal([]byte(raw), &item); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func replaceJSONRows[T any](db *sql.DB, table string, items []T, insert func(tx *sql.Tx, item T, raw string) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec("DELETE FROM " + table); err != nil {
		return err
	}
	for _, item := range items {
		raw, err := json.Marshal(item)
		if err != nil {
			return err
		}
		if err := insert(tx, item, string(raw)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteDB) SaveRoutingRules(rules []core.RoutingRule) error {
	return replaceJSONRows(s.db, "routing_rules", rules, func(tx *sql.Tx, r core.RoutingRule, raw string) error {
		_, err := tx.Exec("INSERT INTO routing_rules(id, priority, payload_json) VALUES(?, ?, ?)", r.ID, r.Priority, raw)
		return err
	})
}

func (s *SQLiteDB) LoadRoutingRules() ([]core.RoutingRule, error) {
	return loadJSONRows[core.RoutingRule](s.db, "SELECT payload_json FROM routing_rules ORDER BY priority ASC, id ASC")
}

func (s *SQLiteDB) SaveBandwidthSchedules(schedules []core.BandwidthSchedule) error {
	return replaceJSONRows(s.db, "bandwidth_schedules", schedules, func(tx *sql.Tx, sc core.BandwidthSchedule, raw string) error {
		_, err := tx.Exec("INSERT INTO bandwidth_schedules(id, payload_json) VALUES(?, ?)", sc.ID, raw)
		return err
	})
}

func (s *SQLiteDB) LoadBandwidthSchedules() ([]core.BandwidthSchedule, error) {
	return loadJSONRows[core.BandwidthSchedule](s.db, "SELECT payload_json FROM bandwidth_schedules ORDER BY id ASC")
}

func (s *SQLiteDB) SaveHooks(hooks []core.HookConfig) error {
	return replaceJSONRows(s.db, "hooks", hooks, func(tx *sql.Tx, h core.HookConfig, raw string) error {
		_, err := tx.Exec("INSERT INTO hooks(id, event, payload_json) VALUES(?, ?, ?)", h.ID, string(h.Event), raw)
		return err
	})
}

func (s *SQLiteDB) LoadHooks() ([]core.HookConfig, error) {
	return loadJSONRows[core.HookConfig](s.db, "SELECT payload_json FROM hooks ORDER BY id ASC")
}
