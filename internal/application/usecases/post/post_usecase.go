package post

import (
	"context"

	"errors"

	"github.com/goblog-api/internal/domain/entities"
	postrepo "github.com/goblog-api/internal/domain/repositories/post"
	"github.com/goblog-api/internal/domain/usecases/category_usecase"
	"github.com/goblog-api/internal/domain/usecases/post_usecase"
	"github.com/google/uuid"
)

type PostUseCase struct {
	postRepo        postrepo.PostRepository
	categoryUseCase category_usecase.CategoryUseCase
}

func NewPostUsecase(postRepo postrepo.PostRepository, categoryUseCase category_usecase.CategoryUseCase) *PostUseCase {
	return &PostUseCase{postRepo: postRepo, categoryUseCase: categoryUseCase}
}

func (p *PostUseCase) CreatePost(ctx context.Context, post entities.Post) (*entities.Post, error) {

	if &post == nil {
		return nil, post_usecase.ErrPostIsEmpty
	}

	if post.CategoryID == "" {
		return nil, post_usecase.ErrCategoryIDInvalid
	}

	_, err := p.categoryUseCase.ReadCategory(ctx, post.CategoryID)
	if err != nil {
		if errors.Is(err, category_usecase.ErrcategoryInvalidID) {
			return nil, post_usecase.ErrCategoryIDInvalid
		}

		if errors.Is(err, category_usecase.ErrcategoryNotFound) {
			return nil, post_usecase.ErrCategoryIDNotFound
		}

		return nil, post_usecase.ErrCategoryIDInvalid
	}

	postID := uuid.New().String()
	post.ID = postID
	createPost, err := p.postRepo.CreatePost(ctx, &post)
	if err != nil {
		return nil, post_usecase.ErrCreatePost
	}

	return createPost, nil
}

func (p *PostUseCase) UpdatePost(ctx context.Context, post entities.Post, id string) (*entities.Post, error) {

	if id == "" {
		return nil, post_usecase.ErrPostInvalidID
	}

	if &post == nil {
		return nil, post_usecase.ErrPostIsEmpty
	}

	if post.CategoryID != "" {
		_, err := p.categoryUseCase.ReadCategory(ctx, post.CategoryID)
		if err != nil {
			if errors.Is(err, category_usecase.ErrcategoryInvalidID) {
				return nil, post_usecase.ErrCategoryIDInvalid
			}

			if errors.Is(err, category_usecase.ErrcategoryNotFound) {
				return nil, post_usecase.ErrCategoryIDNotFound
			}

			return nil, post_usecase.ErrCategoryIDInvalid
		}
	}

	_, err := p.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, post_usecase.ErrPostNotFound
	}

	postUpdated, err := p.postRepo.UpdatePost(ctx, &post, id)
	if err != nil {
		if errors.Is(err, postrepo.ErrUpdate) {
			return nil, post_usecase.ErrUpdatePost
		}
		if errors.Is(err, postrepo.ErrNotFound) {
			return nil, post_usecase.ErrPostNotFound
		}
		return nil, post_usecase.ErrUpdatePost
	}

	return postUpdated, nil

}

func (p *PostUseCase) DeletePost(ctx context.Context, id string) error {
	if id == "" {
		return post_usecase.ErrPostInvalidID
	}

	_, err := p.postRepo.GetByID(ctx, id)
	if err != nil {
		return post_usecase.ErrPostNotFound
	}

	err = p.postRepo.DeletePost(ctx, id)
	if err != nil {
		return post_usecase.ErrDeletePost
	}

	return nil
}

func (p *PostUseCase) ReadPost(ctx context.Context, id string) (*entities.Post, error) {
	if id == "" {
		return nil, post_usecase.ErrPostInvalidID
	}

	post, err := p.postRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, postrepo.ErrNotFound) {
			return nil, post_usecase.ErrPostNotFound
		}
		return nil, post_usecase.ErrRetrievePost
	}

	return post, nil
}

func (p *PostUseCase) ReadPosts(ctx context.Context) (*[]entities.Post, error) {
	posts, err := p.postRepo.GetAllPost(ctx)
	if err != nil {
		if errors.Is(err, postrepo.ErrNotFound) {
			return nil, post_usecase.ErrPostNotFound
		}

		return nil, post_usecase.ErrRetrievePost
	}

	return posts, nil
}
