package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Book = factory.New(func(fake *factory.Faker) models.Book {
	return models.Book{
		Title:  fake.Sentence(),
		Author: fake.Name(),
		Status: models.Pending,
	}
})
