package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type TelegramUser struct {
	ID           int64      `json:"id"`
	TelegramID   int64      `json:"telegram_id"`
	Username     *string    `json:"username"`
	FirstName    string     `json:"first_name"`
	LastName     *string    `json:"last_name"`
	IsAllowed    bool       `json:"is_allowed" db:",default"`
	DailyQuota   int        `json:"daily_quota" db:",default"`
	LastActiveAt *time.Time `json:"last_active_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (u TelegramUser) RemainingDailyQuota(ctx context.Context) (int, error) {
	since := date.Now(ctx).Add(-24 * time.Hour)

	used, err := db.Table("downloads").
		WhereEq("telegram_user_id", u.ID).
		Where("created_at", ">=", since).
		Count(ctx)
	if err != nil {
		return 0, err
	}

	remaining := u.DailyQuota - int(used)
	if remaining < 0 {
		return 0, nil
	}

	return remaining, nil
}
