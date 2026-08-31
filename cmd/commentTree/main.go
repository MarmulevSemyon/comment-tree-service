package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"

	"github.com/MarmulevSemyon/comment-tree-service/internal/config"
	"github.com/MarmulevSemyon/comment-tree-service/internal/handler"
	"github.com/MarmulevSemyon/comment-tree-service/internal/repository"
	"github.com/MarmulevSemyon/comment-tree-service/internal/service"
	"github.com/MarmulevSemyon/comment-tree-service/internal/transport"
)

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.Postgres.DSN)
	if err != nil {
		log.Fatalf("open postgres connection: %v", err)
	}
	defer db.Close()

	var pingErr error
	for i := 0; i < 10; i++ {
		if pingErr = db.Ping(); err == nil {
			break
		}
		log.Println("waiting for database...")
		time.Sleep(2 * time.Second)
	}
	if pingErr != nil {
		log.Fatalf("postgres is unavailable: %v", pingErr)
	}

	repo := repository.NewPostgres(db)
	svc := service.New(repo)
	h := handler.New(svc)
	router := transport.NewHTTPHandler(h)

	addr := cfg.App.Host + ":" + cfg.App.Port

	log.Printf("server started on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("start http server: %v", err)
	}
}
