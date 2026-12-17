package users

import (
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UserRow struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	IsAdmin      bool      `json:"is_admin"`
	IsActive     bool      `json:"is_active"`
	DailyQuota   int       `json:"daily_quota"`
	Downloads24h int64     `json:"downloads_24h"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreateUser struct {
	Name       string `json:"name"`
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DailyQuota int    `json:"daily_quota"`
	IsAdmin    bool   `json:"is_admin"`
}

func (f *CreateUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Unique("users", "email")),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
		rule.Field(&f.DailyQuota, rule.Between(0, 500)),
	)
}

type UpdateUser struct {
	IsActive   bool `json:"is_active"`
	DailyQuota int  `json:"daily_quota"`
	IsAdmin    bool `json:"is_admin"`
}

func (f *UpdateUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DailyQuota, rule.Between(0, 500)),
	)
}

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	users.WithQueryString()

	since := date.Now(r).Add(-24 * time.Hour)
	items := users.Items()
	counts := make(map[int64]int64, len(items))
	if len(items) > 0 {
		type userDownloadCount struct {
			UserID int64 `db:"user_id"`
			Total  int64 `db:"total"`
		}

		placeholders := make([]string, len(items))
		args := make([]any, 0, len(items)+1)
		args = append(args, since)
		for i, u := range items {
			placeholders[i] = "?"
			args = append(args, u.ID)
		}

		query := "SELECT user_id, COUNT(*) AS total FROM downloads WHERE created_at >= ? AND user_id IN (" +
			strings.Join(placeholders, ",") +
			") GROUP BY user_id"

		rows, err := db.Select[userDownloadCount](r, query, args...)
		if err != nil {
			return web.Fail(err)
		}
		for _, row := range rows {
			counts[row.UserID] = row.Total
		}
	}

	mapped := users.Map(func(u models.User) UserRow {
		return UserRow{
			ID:           u.ID,
			Name:         u.Name,
			Email:        u.Email,
			IsAdmin:      u.IsAdmin,
			IsActive:     u.IsActive,
			DailyQuota:   u.DailyQuota,
			Downloads24h: counts[u.ID],
			CreatedAt:    u.CreatedAt,
		}
	})

	defaultQuota, err := models.GetIntSetting(r, models.SettingDefaultMemberQuota, 20)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Users/Index", inertia.Props{
		"users":        mapped,
		"defaultQuota": defaultQuota,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateUser]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	user := models.User{
		Name:            strings.TrimSpace(form.Name),
		Email:           strings.ToLower(strings.TrimSpace(form.Email)),
		IsAdmin:         form.IsAdmin,
		IsActive:        true,
		DailyQuota:      form.DailyQuota,
		EmailVerifiedAt: &now,
		Password:        hashed,
	}

	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Account created.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateUser]()
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if current != nil && current.ID == target.ID {
		if !form.IsActive {
			return web.Invalid("is_active", "You cannot disable your own account.")
		}
		if !form.IsAdmin {
			return web.Invalid("is_admin", "You cannot remove your own admin role.")
		}
	}

	target.IsActive = form.IsActive
	target.DailyQuota = form.DailyQuota
	target.IsAdmin = form.IsAdmin

	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Account updated.")

	return web.Back()
}
