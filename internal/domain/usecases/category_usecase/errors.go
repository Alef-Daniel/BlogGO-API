package category_usecase

import "errors"

var (
	ErrcategoryAlreadyExists = errors.New("category already exists")
	ErrcategoryIsEmpty       = errors.New("category is empty")
	ErrcategoryNotFound      = errors.New("category not found")
	ErrCreatecategory        = errors.New("error creating category")
	ErrUpdatecategory        = errors.New("error updating category")
	ErrcategoryInvalidID     = errors.New("error invalid category id")
	ErrRetrievecategory      = errors.New("error retrieving category")
	ErrCategoryIDInvalid     = errors.New("error invalid category_id")
	ErrCategoryIDNotFound    = errors.New("error category ID not found")
	ErrDeletecategory        = errors.New("error deleting category")
)
