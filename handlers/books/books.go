package books

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreBook struct {
	Title  string `json:"title"`
	Author string `json:"author"`
}

func (f *StoreBook) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title,
			rule.Required.Message("Escribe el título del libro."),
			rule.Max(255).Message("El título no puede superar los 255 caracteres."),
		),
		rule.Field(&f.Author,
			rule.Required.Message("Escribe el nombre del autor."),
			rule.Max(255).Message("El autor no puede superar los 255 caracteres."),
		),
	)
}

type UpdateBook struct {
	Status models.ReadingStatus `json:"status"`
}

func (f *UpdateBook) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status,
			rule.Required.Message("Elige un estado."),
			rule.In(models.Pending, models.Reading, models.Read).Message("El estado no es válido."),
		),
	)
}

func Index(r *web.Request) *web.Response {
	books, err := model.Query[models.Book]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Books/Index", inertia.Props{"books": books})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreBook]()
	if err != nil {
		return web.Fail(err)
	}

	book := models.Book{Title: form.Title, Author: form.Author}
	if err := model.Create(r, &book); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("books.index")
}

func Update(r *web.Request) *web.Response {
	book, err := model.FromRoute[models.Book](r, "book")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateBook]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &book, db.Values{"status": form.Status}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("books.index")
}

func Destroy(r *web.Request) *web.Response {
	book, err := model.FromRoute[models.Book](r, "book")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &book); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("books.index")
}
