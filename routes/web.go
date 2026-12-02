package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/books"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", books.Index).Name("books.index")
	route.Post("/books", books.Store).Name("books.store")
	route.Patch("/books/{book}", books.Update).Name("books.update")
	route.Delete("/books/{book}", books.Destroy).Name("books.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
