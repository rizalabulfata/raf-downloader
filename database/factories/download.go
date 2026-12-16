package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Download = factory.New(func(fake *factory.Faker) models.Download {
	return models.Download{
		PlatformSlug: models.PlatformXVideo,
		SourceURL:    "https://x.com/example/status/" + fake.Unique().Slug(),
		Status:       models.StatusQueued,
		RequestedVia: models.SourceWeb,
		Quality:      "best",
		Metadata:     db.JSON[map[string]any]{V: map[string]any{}},
	}
})
