package category

import (
	"context"
	"errors"

	"github.com/goblog-api/internal/domain/entities"
	repocategory "github.com/goblog-api/internal/domain/repositories/category"
	"github.com/goblog-api/internal/domain/usecases/category_usecase"
	"github.com/google/uuid"
)

type CategoryUseCase struct {
	repo repocategory.CategoryRepository
}

func NewCategoryUseCase(repo repocategory.CategoryRepository) *CategoryUseCase {
	return &CategoryUseCase{repo: repo}
}

func (c *CategoryUseCase) ReadCategory(ctx context.Context, id string) (*entities.Category, error) {
	if id == "" {
		return nil, category_usecase.ErrcategoryInvalidID
	}

	category, err := c.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repocategory.ErrNotFound) {
			return nil, category_usecase.ErrcategoryNotFound
		}
	}

	return category, err

}

func (c *CategoryUseCase) CreateCategory(ctx context.Context, category entities.Category) (*entities.Category, error) {
	if &category == nil {
		return nil, category_usecase.ErrcategoryIsEmpty
	}

	categoryID := uuid.New().String()
	category.ID = categoryID
	createCategory, err := c.repo.CreateCategory(ctx, &category)
	if err != nil {
		return nil, category_usecase.ErrCreatecategory
	}

	return createCategory, nil
}

func (c *CategoryUseCase) UpdateCategory(ctx context.Context, category entities.Category, id string) (*entities.Category, error) {
	if id == "" {
		return nil, category_usecase.ErrcategoryInvalidID
	}

	if &category == nil {
		return nil, category_usecase.ErrcategoryIsEmpty
	}

	_, err := c.repo.GetByID(ctx, id)
	if err != nil {
		return nil, category_usecase.ErrcategoryNotFound
	}

	categoryUpdated, err := c.repo.UpdateCategory(ctx, &category, id)
	if err != nil {
		if errors.Is(err, repocategory.ErrUpdate) {
			return nil, category_usecase.ErrUpdatecategory
		}
		if errors.Is(err, repocategory.ErrNotFound) {
			return nil, category_usecase.ErrcategoryNotFound
		}
		return nil, category_usecase.ErrUpdatecategory
	}

	return categoryUpdated, nil
}

func (c *CategoryUseCase) ReadCategories(ctx context.Context) (*[]entities.Category, error) {
	categories, err := c.repo.GetAllCategories(ctx)
	if err != nil {
		if errors.Is(err, repocategory.ErrNotFound) {
			return nil, category_usecase.ErrcategoryNotFound
		}

		return nil, category_usecase.ErrRetrievecategory
	}

	return categories, nil
}
