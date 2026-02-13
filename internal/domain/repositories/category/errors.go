package category

import "errors"

var (
	ErrAlreadyExists       = errors.New("category already exists")
	ErrNotFound            = errors.New("category not found")
	ErrRepository          = errors.New("error creating category")
	ErrRetrieve            = errors.New("error retrieving posts")
	ErrUpdate              = errors.New("error updating category")
	ErrForeignKeyViolation = errors.New("foreign key violation")
	ErrDelete              = errors.New("error deleting category")
)
