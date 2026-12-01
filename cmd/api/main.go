package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/BABAR-TAHSEEN55/tegami/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

type App struct {
	cfg *config.Config
	db  *sql.DB
}

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	cfg := config.MustLoad()

	db, err := sql.Open("pgx", cfg.DATABASE_URL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := db.PingContext(context.Background()); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	app := &App{
		cfg: cfg,
		db:  db,
	}

	mux := http.NewServeMux()
	fmt.Print(app)

	mux.HandleFunc("POST /api/subscriber", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hello world"))
	})

	server := &http.Server{
		Addr:              net.JoinHostPort(app.cfg.HttpServer.Address, strconv.Itoa(app.cfg.HttpServer.Port)),
		Handler:           mux,
		ReadHeaderTimeout: time.Duration(app.cfg.HttpServer.Timeout) * time.Second,
	}

	log.Printf("listening on http://%s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("serve HTTP: %v", err)
	}
}
