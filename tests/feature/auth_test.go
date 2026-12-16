package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUnauthenticatedAdminRedirectsToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin").AssertRedirect("/login")
}

func TestGuestCanViewLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestAdminCanLogInAndAccessDashboard(t *testing.T) {
	client := tests.New(t)
	hashed, err := hash.Make(client.Context(), "secret-password")
	if err != nil {
		t.Fatal(err)
	}

	adminUser := client.Create(factories.User.State(factories.Admin), func(u *models.User) {
		u.Email = "admin@example.com"
		u.Password = hashed
	})

	client.Post("/login", url.Values{
		"email":    {adminUser.Email},
		"password": {"secret-password"},
	}).AssertRedirect("/admin")

	client.Get("/admin").AssertOK().AssertInertia("Admin/Dashboard")
}

func TestMemberCanLogInToHomeAndCannotAccessAdmin(t *testing.T) {
	client := tests.New(t)
	hashed, err := hash.Make(client.Context(), "secret-password")
	if err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "member@example.com"
		u.Password = hashed
	})

	client.From("/login").
		Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"secret-password"},
		}).
		AssertRedirect("/")

	client.ActingAs(&user).Get("/admin").AssertForbidden()
}

func TestDisabledUserCannotLogInOrAccessMemberRoutes(t *testing.T) {
	client := tests.New(t)
	hashed, err := hash.Make(client.Context(), "secret-password")
	if err != nil {
		t.Fatal(err)
	}

	disabled := client.Create(factories.User.State(factories.Disabled), func(u *models.User) {
		u.Email = "disabled@example.com"
		u.Password = hashed
	})

	client.From("/login").
		Post("/login", url.Values{
			"email":    {disabled.Email},
			"password": {"secret-password"},
		}).
		AssertRedirectBackWithErrors("email")

	client.WithoutRedirects().ActingAs(&disabled).Get("/downloads").AssertRedirect("/login")
}

func TestLoginRateLimitsRepeatedFailures(t *testing.T) {
	client := tests.New(t)
	hashed, err := hash.Make(client.Context(), "correct-password")
	if err != nil {
		t.Fatal(err)
	}

	adminUser := client.Create(factories.User.State(factories.Admin), func(u *models.User) {
		u.Email = "ratelimit@example.com"
		u.Password = hashed
	})

	for range 5 {
		client.From("/login").
			Post("/login", url.Values{
				"email":    {adminUser.Email},
				"password": {"wrong-password"},
			}).
			AssertRedirectBackWithErrors("email")
	}

	client.From("/login").
		Post("/login", url.Values{
			"email":    {adminUser.Email},
			"password": {"correct-password"},
		}).
		AssertRedirectBackWithErrors("email")
}

func TestAdminCanLogOut(t *testing.T) {
	client := tests.New(t)
	adminUser := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&adminUser).
		Post("/logout", nil).
		AssertRedirect("/login")

	client.Get("/admin").AssertRedirect("/login")
}

func TestPlatformAndSettingsSeedersAreIdempotent(t *testing.T) {
	client := tests.New(t)

	client.Seed("platforms")
	client.Seed("platforms")
	client.Seed("settings")
	client.Seed("settings")

	client.AssertDatabaseCount("platforms", 5)
	client.AssertDatabaseHas("platforms", db.Values{"slug": models.PlatformTikTokVideo, "enabled": true})
	client.AssertDatabaseHas("platforms", db.Values{"slug": models.PlatformXVideo, "enabled": true})
	client.AssertDatabaseHas("platforms", db.Values{"slug": models.PlatformTikTokStory, "enabled": false})
	client.AssertDatabaseHas("platforms", db.Values{"slug": models.PlatformInstagramReel, "enabled": false})
	client.AssertDatabaseHas("platforms", db.Values{"slug": models.PlatformYouTubeVideo, "enabled": false})

	client.AssertDatabaseCount("app_settings", 3)
	retention, err := models.GetIntSetting(client.Context(), models.SettingRetentionHours, 0)
	if err != nil {
		t.Fatal(err)
	}
	if retention != 24 {
		t.Errorf("expected retention_hours 24, got %d", retention)
	}
}
