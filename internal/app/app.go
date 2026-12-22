// Package app is the application's composition root. It wires the whole
// dependency graph (repositories -> services -> controllers) onto a Gin engine
// and returns a ready-to-serve router.
//
// Keeping this out of main() has one concrete payoff: tests can build the exact
// same router against a throwaway database and exercise the real HTTP stack
// end to end, without copy-pasting the wiring. main() and the integration
// tests therefore run identical code paths.
package app

import (
	"net/http"
	"time"

	"inventory-api/config"
	"inventory-api/internal/controllers"
	"inventory-api/internal/middleware"
	"inventory-api/internal/repositories"
	"inventory-api/internal/routes"
	"inventory-api/internal/services"
	"inventory-api/pkg/auth"
	"inventory-api/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Build assembles every middleware, the dependency graph and all API routes
// onto a fresh Gin engine and returns it. It does not touch the network or the
// schema: connecting, migrating and seeding the database stay the caller's job,
// which is what lets a test swap in an in-memory database.
func Build(db *gorm.DB, cfg *config.Config) *gin.Engine {
	// Validation error keys use the json field name (e.g. "category_id")
	// instead of the Go struct field, so API clients get predictable errors.
	response.RegisterValidatorJSONTags()

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.Use(middleware.CORS())

	// Best-effort audit trail of every data-changing request. It runs after the
	// handler so the authenticated user id and final status are known.
	auditRepo := repositories.NewAuditLogRepository(db)
	router.Use(middleware.AuditLog(auditRepo))

	// Liveness + readiness probe for load balancers and uptime monitors.
	router.GET("/health", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.Ping() != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "database": "down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "up"})
	})

	tokenManager := auth.NewTokenManager(
		cfg.JWT.Secret,
		cfg.JWT.AccessTTLMinutes,
		cfg.JWT.RefreshTTLHours,
	)

	routes.Register(router, buildControllers(db, tokenManager), tokenManager)
	return router
}

// buildControllers performs the manual dependency injection: each repository is
// created from the DB, wrapped in its service, and handed to its controller.
// Explicit wiring (over a DI framework) keeps the graph easy to read top-down.
func buildControllers(db *gorm.DB, tokenManager *auth.TokenManager) routes.Controllers {
	userRepo := repositories.NewUserRepository(db)
	refreshRepo := repositories.NewRefreshTokenRepository(db)
	userService := services.NewUserService(userRepo, refreshRepo)
	authService := services.NewAuthService(userRepo, refreshRepo, tokenManager)
	// Lock an IP out for 15 minutes after 5 failed logins in a 15-minute window.
	loginLimiter := auth.NewLoginLimiter(5, 15*time.Minute, 15*time.Minute)

	categoryRepo := repositories.NewCategoryRepository(db)
	supplierRepo := repositories.NewSupplierRepository(db)
	productRepo := repositories.NewProductRepository(db)

	// Accounting core first — the auto-posting poster is injected into the
	// purchase/sale/payment/return services below.
	accountRepo := repositories.NewAccountRepository(db)
	journalRepo := repositories.NewJournalRepository(db)
	accountService := services.NewAccountService(accountRepo)
	journalService := services.NewJournalService(journalRepo, accountRepo)
	accountingPoster := services.NewAccountingPoster(journalService, accountRepo)

	customerRepo := repositories.NewCustomerRepository(db)
	dashboardRepo := repositories.NewDashboardRepository(db)
	purchaseRepo := repositories.NewPurchaseRepository(db)
	saleRepo := repositories.NewSaleRepository(db)
	reportRepo := repositories.NewReportRepository(db)
	paymentRepo := repositories.NewPaymentRepository(db)
	returnRepo := repositories.NewReturnRepository(db)
	ledgerRepo := repositories.NewLedgerRepository(db)
	auditRepo := repositories.NewAuditLogRepository(db)

	return routes.Controllers{
		Auth:       controllers.NewAuthController(authService, userService, loginLimiter),
		User:       controllers.NewUserController(userService),
		Category:   controllers.NewCategoryController(services.NewCategoryService(categoryRepo)),
		Supplier:   controllers.NewSupplierController(services.NewSupplierService(supplierRepo)),
		Product:    controllers.NewProductController(services.NewProductService(productRepo, categoryRepo, supplierRepo)),
		Customer:   controllers.NewCustomerController(services.NewCustomerService(customerRepo)),
		Dashboard:  controllers.NewDashboardController(services.NewDashboardService(dashboardRepo)),
		Purchase:   controllers.NewPurchaseController(services.NewPurchaseService(purchaseRepo, supplierRepo, productRepo, accountingPoster)),
		Sale:       controllers.NewSaleController(services.NewSaleService(saleRepo, customerRepo, productRepo, accountingPoster)),
		Report:     controllers.NewReportController(services.NewReportService(reportRepo)),
		Payment:    controllers.NewPaymentController(services.NewPaymentService(paymentRepo, customerRepo, supplierRepo, accountingPoster)),
		Return:     controllers.NewReturnController(services.NewReturnService(returnRepo, purchaseRepo, saleRepo, accountingPoster)),
		Ledger:     controllers.NewLedgerController(services.NewLedgerService(ledgerRepo, customerRepo, supplierRepo, productRepo)),
		Upload:     controllers.NewUploadController(),
		Account:    controllers.NewAccountController(accountService),
		Journal:    controllers.NewJournalController(journalService),
		Accounting: controllers.NewAccountingController(services.NewAccountingService(journalRepo, accountRepo)),
		Audit:      controllers.NewAuditController(auditRepo),
		Setting:    controllers.NewSettingController(services.NewSettingService(repositories.NewSettingRepository(db))),
	}
}
