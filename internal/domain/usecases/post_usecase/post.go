package post_usecase

import (
	"context"

	"github.com/goblog-api/internal/domain/entities"
)

type PostUseCase interface {
	CreatePost(ctx context.Context, post entities.Post) (*entities.Post, error)
	UpdatePost(ctx context.Context, post entities.Post, id string) (*entities.Post, error)
	DeletePost(ctx context.Context, id string) error
	ReadPost(ctx context.Context, id string) (*entities.Post, error)
	ReadPosts(ctx context.Context) (*[]entities.Post, error)
}
