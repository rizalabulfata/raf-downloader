package factories

import (
	"sync/atomic"

	"go.laravel.com/factory"

	"app/models"
)

var nextTelegramID atomic.Int64

func init() {
	nextTelegramID.Store(1000000)
}

var TelegramUser = factory.New(func(fake *factory.Faker) models.TelegramUser {
	username := fake.Unique().Slug()

	return models.TelegramUser{
		TelegramID: nextTelegramID.Add(1),
		Username:   &username,
		FirstName:  fake.FirstName(),
		IsAllowed:  false,
		DailyQuota: 20,
	}
})

func AllowedTelegramUser(_ *factory.Faker, user *models.TelegramUser) {
	user.IsAllowed = true
}
