package post_usecase

import "errors"

var (
	ErrPostAlreadyExists  = errors.New("post_usecase already exists")
	ErrPostIsEmpty        = errors.New("post_usecase is empty")
	ErrPostNotFound       = errors.New("post_usecase not found")
	ErrCreatePost         = errors.New("error creating post_usecase")
	ErrUpdatePost         = errors.New("error updating post_usecase")
	ErrPostInvalidID      = errors.New("error invalid post_usecase id")
	ErrRetrievePost       = errors.New("error retrieving post_usecase")
	ErrCategoryIDInvalid  = errors.New("error invalid category_id")
	ErrCategoryIDNotFound = errors.New("error category ID not found")
	ErrDeletePost         = errors.New("error deleting post_usecase")
)
