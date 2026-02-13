package category

import (
	"context"

	"github.com/goblog-api/internal/domain/entities"
)

type CategoryRepository interface {
	CreateCategory(ctx context.Context, category *entities.Category) (*entities.Category, error)
	GetByID(ctx context.Context, id string) (*entities.Category, error)
	GetAllCategories(ctx context.Context) (*[]entities.Category, error)
	UpdateCategory(ctx context.Context, category *entities.Category, id string) (*entities.Category, error)
}
