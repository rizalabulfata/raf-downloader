package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Platform = factory.New(func(fake *factory.Faker) models.Platform {
	return models.Platform{
		Slug:               fake.Unique().Slug(),
		Name:               fake.Words(2),
		Enabled:            true,
		ExtractorDriver:    "ytdlp",
		MaxQuality:         "best",
		RateLimitPerMinute: 30,
		Config:             db.JSON[map[string]any]{V: map[string]any{}},
	}
})
