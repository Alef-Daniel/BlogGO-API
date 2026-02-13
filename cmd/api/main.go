package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/goblog-api/internal/adapters/http/handlers"
	"github.com/goblog-api/internal/adapters/http/routes"
	"github.com/goblog-api/internal/application/usecases/category"
	"github.com/goblog-api/internal/application/usecases/post"
	database "github.com/goblog-api/internal/infrastructure/database/mysql"
	"github.com/goblog-api/internal/infrastructure/database/mysql/category_repository"
	"github.com/goblog-api/internal/infrastructure/database/mysql/post_repository"
	"github.com/golang-migrate/migrate"
	"github.com/golang-migrate/migrate/database/mysql"
	_ "github.com/golang-migrate/migrate/source/file"
)

func main() {
	fmt.Println("initializing project GoBlog API")

	db, err := database.NewMySQL()
	if err != nil {
		log.Fatal(err)
	}
	//Domain Category
	repoCategory := category_repository.NewCategoryRepository(db.GetConnection())
	UseCaseCategory := category.NewCategoryUseCase(repoCategory)
	handlerCategory := handlers.NewCategoryHandler(UseCaseCategory)

	//Domain Post
	repoPost := post_repository.NewPostRepository(db.GetConnection())
	UseCasePost := post.NewPostUsecase(repoPost, UseCaseCategory)
	handlerPost := handlers.NewPostHandler(UseCasePost)

	driver, err := mysql.WithInstance(db.GetConnection(), &mysql.Config{})
	if err != nil {
		log.Fatal(err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"mysql", driver)
	if err != nil {
		log.Fatal(err)
	}

	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatal(err)
	}

	defer db.Close()

	handlerDocs := handlers.NewDocsHandler()

	r := routes.NewRouter(routes.Handlers{handlerCategory, handlerPost, handlerDocs})
	http.ListenAndServe(":8080", r)
}
