package post

import (
	"context"

	"github.com/goblog-api/internal/domain/entities"
)

type PostRepository interface {
	CreatePost(ctx context.Context, post *entities.Post) (*entities.Post, error)
	GetByID(ctx context.Context, id string) (*entities.Post, error)
	GetAllPost(ctx context.Context) (*[]entities.Post, error)
	UpdatePost(ctx context.Context, post *entities.Post, id string) (*entities.Post, error)
	DeletePost(ctx context.Context, id string) error
}
