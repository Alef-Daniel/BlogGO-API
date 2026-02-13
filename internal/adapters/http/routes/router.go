package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/goblog-api/internal/adapters/http/handlers"
)

type Handlers struct {
	Category *handlers.CategoryHandler
	Post     *handlers.PostHandler
	Docs     *handlers.DocsHandler
}

func NewRouter(h Handlers) http.Handler {
	r := chi.NewRouter()

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/categories", func(r chi.Router) {
			r.Post("/", h.Category.CreateCategory)
		})

		r.Route("/posts", func(r chi.Router) {
			r.Post("/", h.Post.CreatePost)
			r.Get("/", h.Post.GetAllPosts)
			r.Get("/{id}", h.Post.GetPostByID)
			r.Patch("/{id}", h.Post.UpdatePostByID)
			r.Delete("/{id}", h.Post.DeletePostByID)
		})

	})

	r.Route("/docs", func(r chi.Router) {
		r.Get("/", h.Docs.ServeReDoc)
		r.Get("/openapi.yaml", h.Docs.ServeSpec)
	})

	return r
}
