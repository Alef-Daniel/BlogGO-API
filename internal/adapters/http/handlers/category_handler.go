package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/goblog-api/internal/adapters/http/handlers/response"
	"github.com/goblog-api/internal/domain/entities"
	"github.com/goblog-api/internal/domain/usecases/category_usecase"
)

type CategoryHandler struct {
	uc category_usecase.CategoryUseCase
}

func NewCategoryHandler(uc category_usecase.CategoryUseCase) *CategoryHandler {
	return &CategoryHandler{uc: uc}
}

func (c *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category entities.Category

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		response.WriteError(w, http.StatusBadRequest, "category json malformed")
		return
	}

	createCategory, err := c.uc.CreateCategory(r.Context(), category)
	if err != nil {
		switch {
		case errors.Is(err, category_usecase.ErrcategoryIsEmpty):
			response.WriteError(w, http.StatusBadRequest, "category is empty")
			return
		default:
			response.WriteError(w, http.StatusInternalServerError, "Error creating category")
			return
		}
	}

	response.JSON(w, http.StatusCreated, createCategory)
	return

}
