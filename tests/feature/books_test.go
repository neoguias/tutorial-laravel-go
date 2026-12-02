package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheBooksAreListed(t *testing.T) {
	client := tests.New(t)

	client.Create(factories.Book, func(b *models.Book) { b.Title = "Dune" })
	client.Create(factories.Book, func(b *models.Book) { b.Title = "Neuromante" })

	client.Get("/").
		AssertOK().
		AssertInertia("Books/Index").
		AssertProp("books.0.title", "Dune").
		AssertProp("books.1.title", "Neuromante")
}

func TestABookCanBeAdded(t *testing.T) {
	client := tests.New(t)

	client.Post("/books", url.Values{"title": {"Fundación"}, "author": {"Isaac Asimov"}}).
		AssertRedirect("/")

	client.AssertDatabaseHas("books", db.Values{
		"title":  "Fundación",
		"author": "Isaac Asimov",
		"status": "pending",
	})
}

func TestABookNeedsATitleAndAnAuthor(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/books", url.Values{"title": {""}, "author": {""}}).
		AssertRedirectBackWithErrors("title", "author")

	client.AssertDatabaseEmpty("books")
}

func TestTheValidationMessagesAreInSpanish(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/books", url.Values{"title": {""}, "author": {"Frank Herbert"}}).
		AssertInvalidMessage("title", "Escribe el título del libro.").
		AssertValid("author")
}

func TestTheStatusOfABookCanChange(t *testing.T) {
	client := tests.New(t)

	book := client.Create(factories.Book)

	client.Patch(client.Route("books.update", "book", &book), url.Values{"status": {"reading"}}).
		AssertRedirect("/")

	client.AssertDatabaseHas("books", db.Values{"id": book.ID, "status": "reading"})
}

func TestTheStatusMustBeOneOfTheThree(t *testing.T) {
	client := tests.New(t)

	book := client.Create(factories.Book)

	client.From("/").Patch(client.Route("books.update", "book", &book), url.Values{"status": {"abandoned"}}).
		AssertRedirectBackWithErrors("status")

	client.AssertDatabaseHas("books", db.Values{"id": book.ID, "status": "pending"})
}

func TestABookCanBeDeleted(t *testing.T) {
	client := tests.New(t)

	book := client.Create(factories.Book)

	client.Delete(client.Route("books.destroy", "book", &book)).AssertRedirect("/")

	client.AssertModelMissing(&book)
}
