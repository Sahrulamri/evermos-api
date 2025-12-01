package main

import (
	"fmt"
	"log"

	"evermos/config"
	"evermos/infrastructure"
	"evermos/internal/router"

	"github.com/labstack/echo/v4"
)

func main() {
	// Load Config
	cfg := config.LoadConfig()

	// Init Database
	db, err := infrastructure.InitDB(cfg)
	if err != nil {
		log.Fatal("Gagal connect database:", err)
	}

	// Auto Migration
	if cfg.AutoMigrate {
		infrastructure.MigrateDB(db)
	}

	// Init Echo
	e := echo.New()

	// Register Router
	router.RegisterRoutes(e, db, cfg)

	// Run Server
	addr := fmt.Sprintf(":%d", cfg.AppPort)
	fmt.Println("Server berjalan di port", cfg.AppPort)

	if err := e.Start(addr); err != nil {
		log.Fatal("Gagal menjalankan server:", err)
	}
}
