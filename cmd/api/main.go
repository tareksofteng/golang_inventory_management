package main

import (
	"log"
	"os"

	"inventory-api/config"
	_ "inventory-api/docs" // generated swagger docs
	"inventory-api/internal/app"
	"inventory-api/internal/models"
	"inventory-api/internal/seeder"
	"inventory-api/pkg/database"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Inventory Management API
// @version         1.0
// @description     Production-style inventory + POS REST API built with Gin, GORM and MySQL.
// @description     Authenticate via POST /auth/login, then click "Authorize" and enter: Bearer &lt;access_token&gt;.
// @host            localhost:9000
// @BasePath        /api/v1
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
func main() {
	// 1. Load configuration from .env / environment.
	cfg := config.Load()
	isProduction := cfg.AppEnv == "production"

	// 2. Connect to the database (fail fast if it is unreachable).
	db, err := database.Connect(cfg.DB.DSN(), isProduction)
	if err != nil {
		// log.Fatal prints the error and exits with status 1. In main() this
		// is correct: if we cannot reach the DB, there is no point starting.
		log.Fatalf("startup: %v", err)
	}
	log.Println("startup: database connected")

	// 2b. Run schema migrations (create/update tables from our models).
	if err := models.AutoMigrate(db); err != nil {
		log.Fatalf("startup: migration failed: %v", err)
	}
	log.Println("startup: migrations applied")

	// 2c. Seed the first super-admin + default chart of accounts.
	if err := seeder.SeedSuperAdmin(db, cfg.Seed); err != nil {
		log.Fatalf("startup: seeding failed: %v", err)
	}
	if err := seeder.SeedAccounts(db); err != nil {
		log.Fatalf("startup: account seeding failed: %v", err)
	}

	// 3. Configure Gin's mode. Release mode disables debug logs and is the
	//    production default; development keeps the verbose debug output.
	if isProduction {
		gin.SetMode(gin.ReleaseMode)
	}

	// 4. Build the fully-wired router (middleware + dependency graph + routes).
	//    The same app.Build is used by the integration tests, so what ships is
	//    exactly what is tested.
	router := app.Build(db, cfg)

	// 5. Serving extras that only make sense for the real process (not tests):
	//    uploaded images on disk and the interactive Swagger UI.
	_ = os.MkdirAll("uploads", 0o755)
	router.Static("/uploads", "./uploads")
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 6. Start the server. router.Run blocks forever (until the process is
	//    killed), serving requests on the configured port.
	addr := ":" + cfg.AppPort
	log.Printf("startup: server listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("startup: server failed: %v", err)
	}
}
