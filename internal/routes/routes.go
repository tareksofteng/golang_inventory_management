package routes

import (
	"inventory-api/internal/controllers"
	"inventory-api/internal/middleware"
	"inventory-api/internal/rbac"
	"inventory-api/pkg/auth"

	"github.com/gin-gonic/gin"
)

// Controllers bundles every controller the router needs.
type Controllers struct {
	Auth       *controllers.AuthController
	User       *controllers.UserController
	Category   *controllers.CategoryController
	Supplier   *controllers.SupplierController
	Product    *controllers.ProductController
	Customer   *controllers.CustomerController
	Dashboard  *controllers.DashboardController
	Purchase   *controllers.PurchaseController
	Sale       *controllers.SaleController
	Report     *controllers.ReportController
	Payment    *controllers.PaymentController
	Return     *controllers.ReturnController
	Ledger     *controllers.LedgerController
	Upload     *controllers.UploadController
	Account    *controllers.AccountController
	Journal    *controllers.JournalController
	Accounting *controllers.AccountingController
	Audit      *controllers.AuditController
	Setting    *controllers.SettingController
}

// Register mounts all API routes under /api/v1. Auth endpoints are public;
// everything else sits behind the JWT Auth middleware, and each resource group
// further requires a specific RBAC permission.
func Register(router *gin.Engine, c Controllers, tm *auth.TokenManager) {
	api := router.Group("/api/v1")

	// ---- Public auth endpoints ----
	authGroup := api.Group("/auth")
	{
		authGroup.POST("/login", c.Auth.Login)
		authGroup.POST("/refresh", c.Auth.Refresh)
		authGroup.POST("/logout", c.Auth.Logout)
	}

	// ---- Protected: requires a valid access token ----
	protected := api.Group("")
	protected.Use(middleware.Auth(tm))

	protected.GET("/auth/me", c.Auth.Me)
	protected.PUT("/auth/me/password", c.Auth.ChangeMyPassword)
	protected.POST("/uploads", middleware.RequirePermission(rbac.PermProductManage), c.Upload.Upload)

	// Dashboard is visible to every authenticated user (no extra permission).
	protected.GET("/dashboard/summary", c.Dashboard.Summary)

	registerUserRoutes(protected, c.User)
	registerCategoryRoutes(protected, c.Category)
	registerSupplierRoutes(protected, c.Supplier)
	registerProductRoutes(protected, c.Product)
	registerCustomerRoutes(protected, c.Customer)
	registerPurchaseRoutes(protected, c.Purchase)
	registerSaleRoutes(protected, c.Sale)
	registerReportRoutes(protected, c.Report)
	registerPaymentRoutes(protected, c.Payment)
	registerReturnRoutes(protected, c.Return)
	registerLedgerRoutes(protected, c.Ledger)
	registerAccountingRoutes(protected, c.Account, c.Journal, c.Accounting)

	// Audit trail is admin-only (same permission that guards user management).
	protected.GET("/audit-logs", middleware.RequirePermission(rbac.PermUserManage), c.Audit.List)

	// Company settings: any authenticated user may read them (invoices need them),
	// only admins may change them.
	protected.GET("/settings", c.Setting.Get)
	protected.PUT("/settings", middleware.RequirePermission(rbac.PermUserManage), c.Setting.Update)
}

// registerAccountingRoutes wires the accounting module (chart of accounts,
// journal, trial balance, general ledger) behind the account.manage permission.
func registerAccountingRoutes(rg *gin.RouterGroup, acc *controllers.AccountController, jnl *controllers.JournalController, rpt *controllers.AccountingController) {
	perm := middleware.RequirePermission(rbac.PermAccountManage)

	a := rg.Group("/accounts")
	a.Use(perm)
	{
		a.GET("/active", acc.Active)
		a.POST("", acc.Create)
		a.GET("", acc.List)
		a.GET("/:id", acc.Get)
		a.PUT("/:id", acc.Update)
		a.DELETE("/:id", acc.Delete)
	}

	j := rg.Group("/journal")
	j.Use(perm)
	{
		j.POST("", jnl.Create)
		j.GET("", jnl.List)
		j.GET("/export", jnl.Export)
		j.GET("/:id", jnl.Get)
	}

	r := rg.Group("/accounting")
	r.Use(perm)
	{
		r.GET("/trial-balance", rpt.TrialBalance)
		r.GET("/ledger/:id", rpt.GeneralLedger)
		r.GET("/profit-loss", rpt.ProfitLoss)
		r.GET("/balance-sheet", rpt.BalanceSheet)
	}
}

func registerLedgerRoutes(rg *gin.RouterGroup, ctrl *controllers.LedgerController) {
	g := rg.Group("/ledger")
	g.Use(middleware.RequirePermission(rbac.PermReportAccess))
	{
		g.GET("/customer/:id", ctrl.Customer)
		g.GET("/supplier/:id", ctrl.Supplier)
		g.GET("/product/:id", ctrl.Product)
	}
}

func registerReturnRoutes(rg *gin.RouterGroup, ctrl *controllers.ReturnController) {
	g := rg.Group("/returns")
	{
		g.GET("/purchase/lookup", middleware.RequirePermission(rbac.PermPurchaseManage), ctrl.LookupPurchase)
		g.POST("/purchase", middleware.RequirePermission(rbac.PermPurchaseManage), ctrl.CreatePurchaseReturn)
		g.GET("/purchase", middleware.RequirePermission(rbac.PermPurchaseManage), ctrl.ListPurchaseReturns)
		g.GET("/purchase/:id", middleware.RequirePermission(rbac.PermPurchaseManage), ctrl.GetPurchaseReturn)

		g.GET("/sale/lookup", middleware.RequirePermission(rbac.PermSalesManage), ctrl.LookupSale)
		g.POST("/sale", middleware.RequirePermission(rbac.PermSalesManage), ctrl.CreateSaleReturn)
		g.GET("/sale", middleware.RequirePermission(rbac.PermSalesManage), ctrl.ListSaleReturns)
		g.GET("/sale/:id", middleware.RequirePermission(rbac.PermSalesManage), ctrl.GetSaleReturn)
	}
}

func registerPaymentRoutes(rg *gin.RouterGroup, ctrl *controllers.PaymentController) {
	g := rg.Group("/payments")
	{
		// Customer receipts sit in the sales domain; supplier payments in purchase.
		g.POST("/customer", middleware.RequirePermission(rbac.PermSalesManage), ctrl.PayCustomer)
		g.POST("/supplier", middleware.RequirePermission(rbac.PermPurchaseManage), ctrl.PaySupplier)
		g.GET("", ctrl.List) // history: any authenticated user

	}
}

func registerReportRoutes(rg *gin.RouterGroup, ctrl *controllers.ReportController) {
	g := rg.Group("/reports")
	g.Use(middleware.RequirePermission(rbac.PermReportAccess))
	{
		g.GET("/sales", ctrl.Sales)
		g.GET("/purchases", ctrl.Purchases)
		g.GET("/product-profit", ctrl.ProductProfit)
		g.GET("/tax", ctrl.TaxSummary)
		g.GET("/receivable-aging", ctrl.ReceivableAging)
		g.GET("/payable-aging", ctrl.PayableAging)
		g.GET("/reorder", ctrl.ReorderSuggestions)
		g.GET("/customer-due", ctrl.CustomerDue)
		g.GET("/supplier-due", ctrl.SupplierDue)
		g.GET("/stock", ctrl.Stock)
		g.GET("/stock/export", ctrl.StockExport)
	}
}

func registerSaleRoutes(rg *gin.RouterGroup, ctrl *controllers.SaleController) {
	g := rg.Group("/sales")
	g.Use(middleware.RequirePermission(rbac.PermSalesManage))
	{
		g.POST("", ctrl.Create) // create invoice -> stock out + customer due (transaction)
		g.GET("", ctrl.List)
		g.GET("/:id", ctrl.Get)
		g.DELETE("/:id", ctrl.Delete) // void -> return stock + reverse due
	}
}

func registerPurchaseRoutes(rg *gin.RouterGroup, ctrl *controllers.PurchaseController) {
	g := rg.Group("/purchases")
	g.Use(middleware.RequirePermission(rbac.PermPurchaseManage))
	{
		g.POST("", ctrl.Create) // create invoice -> stock in + supplier due (transaction)
		g.GET("", ctrl.List)
		g.GET("/:id", ctrl.Get)
		g.DELETE("/:id", ctrl.Delete) // void -> reverse stock + due
	}
}

func registerCustomerRoutes(rg *gin.RouterGroup, ctrl *controllers.CustomerController) {
	g := rg.Group("/customers")
	g.Use(middleware.RequirePermission(rbac.PermSalesManage))
	{
		g.POST("", ctrl.Create)
		g.GET("", ctrl.List)
		g.GET("/:id", ctrl.Get)
		g.PUT("/:id", ctrl.Update)
		g.DELETE("/:id", ctrl.Delete)
	}
}

func registerUserRoutes(rg *gin.RouterGroup, ctrl *controllers.UserController) {
	g := rg.Group("/users")
	g.Use(middleware.RequirePermission(rbac.PermUserManage))
	{
		g.POST("", ctrl.Create)
		g.GET("", ctrl.List)
		g.GET("/:id", ctrl.Get)
		g.PUT("/:id", ctrl.Update)
		g.PUT("/:id/password", ctrl.ChangePassword)
		g.PATCH("/:id/disable", ctrl.Disable)
	}
}

func registerCategoryRoutes(rg *gin.RouterGroup, ctrl *controllers.CategoryController) {
	g := rg.Group("/categories")
	g.Use(middleware.RequirePermission(rbac.PermProductManage))
	{
		g.POST("", ctrl.Create)
		g.GET("", ctrl.List)
		g.GET("/:id", ctrl.Get)
		g.PUT("/:id", ctrl.Update)
		g.DELETE("/:id", ctrl.Delete)
	}
}

func registerSupplierRoutes(rg *gin.RouterGroup, ctrl *controllers.SupplierController) {
	g := rg.Group("/suppliers")
	g.Use(middleware.RequirePermission(rbac.PermProductManage))
	{
		g.POST("", ctrl.Create)
		g.GET("", ctrl.List)
		g.GET("/:id", ctrl.Get)
		g.PUT("/:id", ctrl.Update)
		g.DELETE("/:id", ctrl.Delete)
	}
}

func registerProductRoutes(rg *gin.RouterGroup, ctrl *controllers.ProductController) {
	g := rg.Group("/products")
	g.Use(middleware.RequirePermission(rbac.PermProductManage))
	{
		g.POST("", ctrl.Create)
		g.GET("", ctrl.List)
		g.GET("/export", ctrl.Export)
		g.POST("/import", ctrl.Import)
		g.GET("/:id", ctrl.Get)
		g.PUT("/:id", ctrl.Update)
		g.DELETE("/:id", ctrl.Delete)
		g.POST("/:id/adjust-stock", ctrl.AdjustStock)
		g.GET("/:id/stock-history", ctrl.StockHistory)
	}
}
