package category_usecase

import (
	"context"

	"github.com/goblog-api/internal/domain/entities"
)

type CategoryUseCase interface {
	ReadCategory(ctx context.Context, id string) (*entities.Category, error)
	CreateCategory(ctx context.Context, category entities.Category) (*entities.Category, error)
	UpdateCategory(ctx context.Context, category entities.Category, id string) (*entities.Category, error)
	ReadCategories(ctx context.Context) (*[]entities.Category, error)
}
