package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (s *SQLiteDB) LoadConfig() (core.Config, bool, error) {
	var payload string
	err := s.db.QueryRow("SELECT payload_json FROM app_config WHERE id = 1").Scan(&payload)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return core.Config{}, false, nil
		}
		return core.Config{}, false, fmt.Errorf("load sqlite config: %w", err)
	}
	var cfg core.Config
	if err := json.Unmarshal([]byte(payload), &cfg); err != nil {
		return core.Config{}, false, fmt.Errorf("decode sqlite config: %w", err)
	}
	return cfg, true, nil
}

func (s *SQLiteDB) SaveConfig(cfg core.Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode sqlite config: %w", err)
	}
	_, err = s.db.Exec(
		"INSERT INTO app_config(id, payload_json, updated_at) VALUES(1, ?, ?) ON CONFLICT(id) DO UPDATE SET payload_json = excluded.payload_json, updated_at = excluded.updated_at",
		string(data),
		time.Now().UTC().UnixNano(),
	)
	if err != nil {
		return fmt.Errorf("save sqlite config: %w", err)
	}
	return nil
}
