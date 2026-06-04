package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"real-time-forum/internal/database"
	"real-time-forum/internal/handlers"
	"real-time-forum/internal/repository"
	"real-time-forum/internal/router"
	"real-time-forum/internal/ws"
)

func main() {
	addr := ":8080"
	if v := os.Getenv("ADDR"); v != "" {
		addr = v
	}
	dbPath := os.Getenv("DB_PATH")

	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}

	repo := repository.New(db)
	hub := ws.NewHub()

	h := &handlers.Handler{Repo: repo, Hub: hub}
	srv := &http.Server{
		Addr:              addr,
		Handler:           router.New(h),
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Println("Listening on http://localhost" + addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}

	_ = repo.Migrate(context.Background())
}
