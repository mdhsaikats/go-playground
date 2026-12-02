package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"url-shortner/database"
	"url-shortner/handler"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	pool, err := database.Connect(dsn)
	if err != nil {
		log.Fatal("database connection failed:", err)
	}
	defer pool.Close()

	fmt.Println("Connected to PostgreSQL!")

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", handler.GetServerhealth)
	r.Post("/url", handler.GetUrl)
	r.Get("/{code}", handler.ShortCodeRedirect)

	fmt.Println("server started at port 3030")
	if err := http.ListenAndServe(":3030", r); err != nil {
		log.Fatal("server failed to start:", err)
	}

}
