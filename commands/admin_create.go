package commands

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

type AdminCreate struct {
	name     string
	email    string
	password string
}

func (*AdminCreate) Name() string        { return "admin:create" }
func (*AdminCreate) Description() string { return "Create or promote an admin user" }

func (a *AdminCreate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&a.name, "name", "Admin", "Display name for the admin user")
	flags.StringVar(&a.email, "email", "", "Email address for the admin user")
	flags.StringVar(&a.password, "password", "", "Password for the admin user (min 8 chars, max 72 bytes)")
}

func (a *AdminCreate) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(a.email))
	if email == "" {
		return fmt.Errorf("--email is required")
	}

	if len(a.password) < 8 {
		return fmt.Errorf("--password must be at least 8 characters")
	}
	if len(a.password) > 72 {
		return fmt.Errorf("--password must not exceed 72 bytes")
	}

	hashed, err := hash.Make(ctx, a.password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		now := date.Now(ctx)
		newUser := models.User{
			Name:            strings.TrimSpace(a.name),
			Email:           email,
			IsAdmin:         true,
			IsActive:        true,
			DailyQuota:      20,
			EmailVerifiedAt: &now,
			Password:        hashed,
		}
		if err := model.Create(ctx, &newUser); err != nil {
			return err
		}

		c.Successf("Created admin user %s.", newUser.Email)
		return nil
	}
	if err != nil {
		return err
	}

	user.Name = strings.TrimSpace(a.name)
	user.Password = hashed
	user.IsAdmin = true
	if err := model.Save(ctx, &user); err != nil {
		return err
	}

	c.Successf("Updated admin user %s.", user.Email)
	return nil
}
