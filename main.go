package main

import (
	"log"
	"net/http"

	"github.com/Monolit11053/GO_KGY_BETA1/internal/config"
	"github.com/Monolit11053/GO_KGY_BETA1/internal/database"
	"github.com/Monolit11053/GO_KGY_BETA1/internal/web"
)

func main() {
	cfg := config.Load()
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	app, err := web.New(db, cfg.SessionSecret)
	if err != nil {
		log.Fatalf("initialize web app: %v", err)
	}

	log.Printf("server listening on %s", cfg.Address)
	if err := http.ListenAndServe(cfg.Address, app.Handler()); err != nil {
		log.Fatalf("http server: %v", err)
	}
}
