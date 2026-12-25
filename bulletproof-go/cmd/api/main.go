package main

import (
	"bulletproof-go/di"
	"bulletproof-go/graph"
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	_ "github.com/mattn/go-sqlite3"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	e := echo.New()
	e.Use(middleware.Gzip())

	db, err := sql.Open("sqlite3", "dev.db")
	if err != nil {
		panic(err)
	}

	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: di.InitializeResolver(db)}))

	e.GET("/graphql", func(c *echo.Context) error {
		playground.Handler("GraphQL playground", "/graphql").ServeHTTP(c.Response(), c.Request())
		return nil
	})
	e.POST("/graphql", func(c *echo.Context) error {
		srv.ServeHTTP(c.Response(), c.Request())
		return nil
	})

	log.Printf("connect to http://localhost:%s/grahpql for GraphQL playground", port)

	// Wait for interrupt signal to gracefully shutdown the server with a timeout of 10 seconds.
	// https://echo.labstack.com/cookbook/graceful-shutdown/
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	sc := echo.StartConfig{
		Address:         "127.0.0.1:" + port,
		GracefulTimeout: 10 * time.Second,
	}
	if err := sc.Start(ctx, e); err != nil {
		log.Fatal(err)
	}
}
