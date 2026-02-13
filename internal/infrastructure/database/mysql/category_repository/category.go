package category_repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
	"github.com/goblog-api/internal/domain/entities"
	categoryRepo "github.com/goblog-api/internal/domain/repositories/category"
)

type CategoryRepository struct {
	conn *sql.DB
}

func (p *CategoryRepository) CreateCategory(ctx context.Context, category *entities.Category) (*entities.Category, error) {
	query := `INSERT INTO category (id, name) VALUES (?, ?)`
	stmt, err := p.conn.Prepare(query)
	if err != nil {
		return nil, categoryRepo.ErrRepository
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(ctx, category.ID, category.Name)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 {
				return nil, categoryRepo.ErrAlreadyExists
			}
		}
		return nil, categoryRepo.ErrRepository
	}

	category, err = p.GetByID(ctx, category.ID)
	if err != nil {
		return nil, err
	}

	return category, nil

}

func (p *CategoryRepository) GetByID(ctx context.Context, id string) (*entities.Category, error) {
	query := `SELECT id, name FROM category WHERE id=?`
	stmt, err := p.conn.Prepare(query)
	if err != nil {
		return nil, categoryRepo.ErrNotFound
	}
	defer stmt.Close()
	var category entities.Category
	err = stmt.QueryRowContext(ctx, id).Scan(
		&category.ID,
		&category.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, categoryRepo.ErrNotFound
		}
		return nil, categoryRepo.ErrNotFound
	}

	return &category, nil
}

func (p *CategoryRepository) GetAllCategories(ctx context.Context) (*[]entities.Category, error) {
	query := `SELECT id,name FROM category`
	var categorys []entities.Category
	rows, err := p.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, categoryRepo.ErrRetrieve
	}

	defer rows.Close()

	for rows.Next() {
		var category entities.Category
		err = rows.Scan(
			&category.ID,
			&category.Name,
		)
		if err != nil {
			return nil, categoryRepo.ErrRetrieve
		}

		categorys = append(categorys, category)
	}

	return &categorys, nil
}

func (p *CategoryRepository) UpdateCategory(ctx context.Context, category *entities.Category, id string) (*entities.Category, error) {
	query := `UPDATE category SET name= ? WHERE id=?`
	stmt, err := p.conn.Prepare(query)
	if err != nil {
		return nil, categoryRepo.ErrUpdate
	}
	defer stmt.Close()

	res, err := stmt.Exec(category.Name, id)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 {
				return nil, categoryRepo.ErrAlreadyExists
			} else if mysqlErr.Number == 1452 {
				return nil, categoryRepo.ErrForeignKeyViolation
			}
		}
		return nil, categoryRepo.ErrUpdate
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return nil, categoryRepo.ErrNotFound
	}

	category, err = p.GetByID(ctx, category.ID)
	if err != nil {
		return nil, err
	}

	return category, nil
}

func NewCategoryRepository(conn *sql.DB) *CategoryRepository {
	return &CategoryRepository{
		conn: conn,
	}
}
