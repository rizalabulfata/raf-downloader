package models

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

const (
	SettingRetentionHours          = "retention_hours"
	SettingMaxFileSizeMB           = "max_file_size_mb"
	SettingTelegramFallbackEnabled = "telegram_fallback_enabled"
	SettingTelegramCommands        = "telegram_commands"
)

type AppSetting struct {
	Key       string       `json:"key"`
	Value     db.JSON[any] `json:"value"`
	UpdatedAt time.Time    `json:"updated_at"`
}

func (AppSetting) TableName() string {
	return "app_settings"
}

func GetIntSetting(ctx context.Context, key string, fallback int) (int, error) {
	var setting AppSetting
	err := db.Table("app_settings").WhereEq("key", key).FirstInto(ctx, &setting)
	if errors.Is(err, sql.ErrNoRows) {
		return fallback, nil
	}
	if err != nil {
		return fallback, err
	}

	raw, err := json.Marshal(setting.Value.V)
	if err != nil {
		return fallback, fmt.Errorf("encode int setting %q: %w", key, err)
	}

	var value int
	if err := json.Unmarshal(raw, &value); err != nil {
		return fallback, fmt.Errorf("decode int setting %q: %w", key, err)
	}

	return value, nil
}

func GetBoolSetting(ctx context.Context, key string, fallback bool) (bool, error) {
	var setting AppSetting
	err := db.Table("app_settings").WhereEq("key", key).FirstInto(ctx, &setting)
	if errors.Is(err, sql.ErrNoRows) {
		return fallback, nil
	}
	if err != nil {
		return fallback, err
	}

	raw, err := json.Marshal(setting.Value.V)
	if err != nil {
		return fallback, fmt.Errorf("encode bool setting %q: %w", key, err)
	}

	var value bool
	if err := json.Unmarshal(raw, &value); err != nil {
		return fallback, fmt.Errorf("decode bool setting %q: %w", key, err)
	}

	return value, nil
}

func GetStringMapSetting(ctx context.Context, key string) (map[string]string, error) {
	var setting AppSetting
	err := db.Table("app_settings").WhereEq("key", key).FirstInto(ctx, &setting)
	if errors.Is(err, sql.ErrNoRows) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(setting.Value.V)
	if err != nil {
		return nil, fmt.Errorf("encode map setting %q: %w", key, err)
	}

	var value map[string]string
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, fmt.Errorf("decode map setting %q: %w", key, err)
	}
	if value == nil {
		value = map[string]string{}
	}

	return value, nil
}

func SetSetting(ctx context.Context, key string, value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode setting %q: %w", key, err)
	}

	_, err = db.Table("app_settings").Upsert(ctx, []db.Values{{
		"key":        key,
		"value":      string(encoded),
		"updated_at": date.Now(ctx),
	}}, []string{"key"}, []string{"value", "updated_at"})

	return err
}
