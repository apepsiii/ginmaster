package main

import (
	"log"

	"mastergin/core"
	"mastergin/models"
	"mastergin/modules/auth"
)

func main() {
	// 1. Load configuration from .env / environment.
	cfg := core.LoadConfig()

	// 2. Initialise logger.
	core.InitLogger(cfg)

	// 3. Initialise database and auto-migrate core models.
	db := core.InitDB(cfg, &models.User{})

	// 4. Seed a default admin user if the database is empty.
	if err := auth.SeedAdmin(db); err != nil {
		log.Printf("Warning: failed to seed admin user: %v", err)
	} else {
		log.Println("Admin user ready (admin@meridian.com / admin123)")
	}

	// 5. Set up the Gin router with templates and middleware.
	r := core.SetupRouter(cfg)

	// 6. Register module routes.
	auth.RegisterRoutes(r, db, cfg)

	// 7. Start the server.
	log.Printf("Server starting on :%s (mode: %s)", cfg.Port, cfg.Env)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
