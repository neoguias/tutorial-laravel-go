package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "books", Run: books},
}

func books(ctx context.Context) error {
	books := []models.Book{
		{Title: "Dune", Author: "Frank Herbert", Status: models.Read},
		{Title: "Neuromante", Author: "William Gibson", Status: models.Reading},
		{Title: "Fundación", Author: "Isaac Asimov", Status: models.Pending},
		{Title: "El nombre del viento", Author: "Patrick Rothfuss", Status: models.Pending},
	}

	for i := range books {
		if err := model.Create(ctx, &books[i]); err != nil {
			return err
		}
	}

	return nil
}
