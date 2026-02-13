package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/goblog-api/internal/adapters/http/handlers/response"
	"github.com/goblog-api/internal/domain/entities"
	"github.com/goblog-api/internal/domain/usecases/category_usecase"
	"github.com/goblog-api/internal/domain/usecases/post_usecase"
)

type PostHandler struct {
	uc post_usecase.PostUseCase
}

func NewPostHandler(uc post_usecase.PostUseCase) *PostHandler {
	return &PostHandler{uc}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	var Post entities.Post

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&Post); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Post json malformed")
		return
	}

	createPost, err := h.uc.CreatePost(r.Context(), Post)
	if err != nil {
		switch {
		case errors.Is(err, post_usecase.ErrPostIsEmpty):
			response.WriteError(w, http.StatusBadRequest, "post is empty")
			return
		case errors.Is(err, post_usecase.ErrCategoryIDInvalid):
			response.WriteError(w, http.StatusBadRequest, "CategoryID is empty")
			return
		case errors.Is(err, post_usecase.ErrCategoryIDNotFound):
			response.WriteError(w, http.StatusNotFound, "Category not found")
			return
		default:
			response.WriteError(w, http.StatusInternalServerError, "Error creating post")
			return
		}
	}

	response.JSON(w, http.StatusCreated, createPost)
	return

}

func (h *PostHandler) GetPostByID(w http.ResponseWriter, r *http.Request) {

	idStr := chi.URLParam(r, "id")

	if idStr == "" {
		response.WriteError(w, http.StatusBadRequest, "id param is required")
		return
	}

	post, err := h.uc.ReadPost(r.Context(), idStr)
	if err != nil {
		switch {
		case errors.Is(err, post_usecase.ErrPostInvalidID):
			response.WriteError(w, http.StatusBadRequest, "invalid post id")
			return
		case errors.Is(err, post_usecase.ErrPostNotFound):
			response.WriteError(w, http.StatusNotFound, "post not found")
			return
		default:
			response.WriteError(w, http.StatusInternalServerError, "error retrieving post")
			return
		}
	}

	response.JSON(w, http.StatusOK, post)
	return

}

func (h *PostHandler) UpdatePostByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		response.WriteError(w, http.StatusBadRequest, "id param is required")
		return
	}

	var post entities.Post
	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Post json malformed")
		return
	}

	postUpated, err := h.uc.UpdatePost(r.Context(), post, idStr)
	if err != nil {
		switch {
		case errors.Is(err, post_usecase.ErrPostInvalidID):
			response.WriteError(w, http.StatusBadRequest, "invalid post id")
			return
		case errors.Is(err, category_usecase.ErrcategoryInvalidID):
			response.WriteError(w, http.StatusBadRequest, "CategoryID is empty")
			return
		case errors.Is(err, category_usecase.ErrCategoryIDNotFound):
			response.WriteError(w, http.StatusNotFound, "Category not found")
			return
		case errors.Is(err, post_usecase.ErrPostNotFound):
			response.WriteError(w, http.StatusNotFound, "post not found")
			return
		default:
			response.WriteError(w, http.StatusInternalServerError, "Error updating post")
			return
		}
	}

	response.JSON(w, http.StatusOK, postUpated)
}

func (h *PostHandler) DeletePostByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		response.WriteError(w, http.StatusBadRequest, "id param is required")
		return
	}

	if err := h.uc.DeletePost(r.Context(), idStr); err != nil {
		switch {
		case errors.Is(err, post_usecase.ErrPostInvalidID):
			response.WriteError(w, http.StatusBadRequest, "invalid post id")
			return
		case errors.Is(err, post_usecase.ErrPostNotFound):
			response.WriteError(w, http.StatusNotFound, "post not found")
			return
		default:
			response.WriteError(w, http.StatusInternalServerError, "Error deleting post")
			return
		}
	}

	response.JSON(w, http.StatusNoContent, nil)
}

func (h *PostHandler) GetAllPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := h.uc.ReadPosts(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "Error reading posts")
		return
	}

	response.JSON(w, http.StatusOK, posts)
}
