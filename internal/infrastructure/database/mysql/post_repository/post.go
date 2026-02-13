package post_repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
	"github.com/goblog-api/internal/domain/entities"
	postRepo "github.com/goblog-api/internal/domain/repositories/post"
)

type PostRepository struct {
	conn *sql.DB
}

func (p *PostRepository) CreatePost(ctx context.Context, post *entities.Post) (*entities.Post, error) {
	query := `INSERT INTO post (id, title, categoryID,author,content) VALUES (?, ?, ?, ?, ?)`
	stmt, err := p.conn.Prepare(query)
	if err != nil {

		return nil, postRepo.ErrRepository
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(ctx, post.ID, post.Title, post.CategoryID, post.Author, post.Content)
	if err != nil {

		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 {
				return nil, postRepo.ErrAlreadyExists
			}
		}
		return nil, postRepo.ErrRepository
	}

	post, err = p.GetByID(ctx, post.ID)
	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}

	return post, nil

}

func (p *PostRepository) GetByID(ctx context.Context, id string) (*entities.Post, error) {
	query := `SELECT id,createdAt,updatedAt,deletedAt, title, categoryID, author, content FROM post WHERE id=? AND deletedAt IS NULL`
	stmt, err := p.conn.Prepare(query)
	if err != nil {
		fmt.Println(err.Error())
		return nil, postRepo.ErrNotFound
	}
	defer stmt.Close()
	var post entities.Post
	err = stmt.QueryRowContext(ctx, id).Scan(
		&post.ID,
		&post.CreatedAt,
		&post.UpdatedAt,
		&post.DeletedAt,
		&post.Title,
		&post.CategoryID,
		&post.Author,
		&post.Content)
	if err != nil {
		fmt.Println(err.Error())
		if errors.Is(err, sql.ErrNoRows) {
			return nil, postRepo.ErrNotFound
		}
		return nil, postRepo.ErrNotFound
	}

	return &post, nil
}

func (p *PostRepository) GetAllPost(ctx context.Context) (*[]entities.Post, error) {
	query := `SELECT id,createdAt,updatedAt,deletedAt, title, categoryID, author, content FROM post WHERE deletedAt IS NULL`
	var posts []entities.Post
	rows, err := p.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, postRepo.ErrRetrieve
	}

	defer rows.Close()

	for rows.Next() {
		var post entities.Post
		err = rows.Scan(
			&post.ID,
			&post.CreatedAt,
			&post.UpdatedAt,
			&post.DeletedAt,
			&post.Title,
			&post.CategoryID,
			&post.Author,
			&post.Content,
		)
		if err != nil {
			return nil, postRepo.ErrRetrieve
		}

		posts = append(posts, post)
	}

	return &posts, nil
}

func (p *PostRepository) UpdatePost(ctx context.Context, post *entities.Post, id string) (*entities.Post, error) {
	query := `UPDATE post SET title=?, categoryID=?, author=?, content=? WHERE id=?`
	stmt, err := p.conn.Prepare(query)
	if err != nil {
		return nil, postRepo.ErrUpdate
	}
	defer stmt.Close()

	res, err := stmt.Exec(post.Title, post.CategoryID, post.Author, post.Content, id)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 {
				return nil, postRepo.ErrAlreadyExists
			} else if mysqlErr.Number == 1452 {
				return nil, postRepo.ErrForeignKeyViolation
			}
		}
		return nil, postRepo.ErrUpdate
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return nil, postRepo.ErrNotFound
	}

	post, err = p.GetByID(ctx, post.ID)
	if err != nil {
		return nil, err
	}

	return post, nil
}

func (p *PostRepository) DeletePost(ctx context.Context, id string) error {
	query := `UPDATE post SET deletedAt=CURRENT_TIMESTAMP WHERE id=? AND deletedAt IS NULL`
	stmt, err := p.conn.Prepare(query)
	if err != nil {
		return postRepo.ErrDelete
	}

	defer stmt.Close()
	res, err := stmt.ExecContext(ctx, id)
	if err != nil {
		return postRepo.ErrDelete
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return postRepo.ErrNotFound
	}

	return nil

}

func NewPostRepository(conn *sql.DB) *PostRepository {
	return &PostRepository{
		conn: conn,
	}
}
