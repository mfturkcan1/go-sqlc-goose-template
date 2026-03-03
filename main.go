package main

import (
	"context"
	"fmt"
	"golang_sqlc_todo/tutorial"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.RequestLogger())

	e.GET("/", func(c *echo.Context) error {
		authors, err := getAuthors()

		if err != nil {
			return c.JSON(500, struct {
				Message      string
				ErrorMessage string
			}{
				Message:      "error fetching data",
				ErrorMessage: err.Error(),
			})
		}

		return c.JSON(200, authors)
	})

	if err := e.Start(":4444"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}

func getAuthors() ([]tutorial.Author, error) {
	ctx := context.Background()

	emptyResult := make([]tutorial.Author, 0)

	conn, err := pgx.Connect(ctx, "user=postgres password=test dbname=go_learning sslmode=disable")
	if err != nil {
		return emptyResult, err
	}

	defer func() {
		cerr := conn.Close(ctx)
		if cerr != nil {
			fmt.Println(cerr)
		}
	}()

	queries := tutorial.New(conn)

	authors, err := queries.ListAuthors(ctx)

	if err != nil {
		return emptyResult, err
	}

	if authors == nil {
		return emptyResult, nil
	}

	return authors, nil
}
