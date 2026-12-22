package app_test

// End-to-end HTTP tests for the API.
//
// These are deliberately "black box": every test talks to the service the only
// way a real client does — over HTTP, with JSON, carrying a bearer token it had
// to earn by logging in. There are no mocks here. Each test spins up the exact
// router main() ships (app.Build), backed by a fresh in-memory SQLite database
// that is migrated and seeded the same way production is. When one of these
// passes we know the whole stack agreed: routing, auth middleware, RBAC,
// request binding, the service rules, the GORM layer and the SQL it emits.
//
// SQLite stands in for MySQL purely as a test double. The schema comes from the
// same model tags, and the flows exercised here (login, CRUD, a stock-moving
// sale, the stock report) use portable SQL, so a green run is a meaningful
// statement about correctness — and it needs no database server, so it runs
// unchanged on a laptop and in CI.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"inventory-api/config"
	"inventory-api/internal/app"
	"inventory-api/internal/models"
	"inventory-api/internal/seeder"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// Deterministic admin credentials for the seeded super-admin. Kept here (rather
// than read from the environment) so the tests are hermetic and repeatable.
const (
	adminEmail    = "owner@acme.test"
	adminPassword = "Sup3r@Secret1"
)

func TestMain(m *testing.M) {
	// Quiet mode: no Gin debug banner, no request log lines, no startup logs
	// cluttering the test output — just the test results.
	gin.SetMode(gin.TestMode)
	gin.DefaultWriter = io.Discard
	log.SetOutput(io.Discard)
	m.Run()
}

// --- test harness ---------------------------------------------------------

// server bundles a ready-to-hit router with the database behind it, plus a few
// ergonomic helpers so the tests themselves read like a story.
type server struct {
	t      *testing.T
	router *gin.Engine
	db     *gorm.DB
}

// newServer builds a self-contained API instance on a private in-memory
// database. Each test gets its own, so tests never leak state into each other.
func newServer(t *testing.T) *server {
	t.Helper()

	// A uniquely-named shared-cache in-memory database. "cache=shared" keeps the
	// schema and rows visible across pooled connections; capping the pool at one
	// connection keeps the in-memory DB alive for the test and serializes writes
	// (SQLite's single-writer model) so we never hit a spurious "database is
	// locked" under the service's transactions.
	dsn := fmt.Sprintf("file:itest_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("access *sql.DB: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	// Same schema and seed data production boots with.
	if err := models.AutoMigrate(db); err != nil {
		t.Fatalf("migrate schema: %v", err)
	}
	cfg := &config.Config{
		AppEnv: "test",
		JWT:    config.JWTConfig{Secret: "integration-test-secret", AccessTTLMinutes: 15, RefreshTTLHours: 168},
		Seed:   config.SeedConfig{AdminEmail: adminEmail, AdminPassword: adminPassword},
	}
	if err := seeder.SeedSuperAdmin(db, cfg.Seed); err != nil {
		t.Fatalf("seed super-admin: %v", err)
	}
	if err := seeder.SeedAccounts(db); err != nil {
		t.Fatalf("seed chart of accounts: %v", err)
	}

	return &server{t: t, router: app.Build(db, cfg)}
}

// envelope mirrors the API's standard JSON response wrapper.
type envelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Errors  json.RawMessage `json:"errors"`
}

// do sends one request and returns the status code plus the decoded envelope.
// A nil body means "no request body"; token "" means "send no Authorization".
func (s *server) do(method, path, token string, body any) (int, envelope) {
	s.t.Helper()

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			s.t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	s.router.ServeHTTP(rec, req)

	var env envelope
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			s.t.Fatalf("%s %s: response is not the standard JSON envelope: %v\nbody: %s",
				method, path, err, rec.Body.String())
		}
	}
	return rec.Code, env
}

// decode unmarshals the envelope's data payload into out, failing the test on
// any error so call sites stay free of boilerplate.
func (s *server) decode(data json.RawMessage, out any) {
	s.t.Helper()
	if err := json.Unmarshal(data, out); err != nil {
		s.t.Fatalf("decode data payload: %v\npayload: %s", err, data)
	}
}

// login authenticates the seeded admin and returns a usable access token.
func (s *server) login() string {
	s.t.Helper()
	code, env := s.do(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email":    adminEmail,
		"password": adminPassword,
	})
	if code != http.StatusOK {
		s.t.Fatalf("admin login failed: status %d (%s)", code, env.Message)
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	s.decode(env.Data, &out)
	if out.AccessToken == "" {
		s.t.Fatal("admin login returned an empty access token")
	}
	return out.AccessToken
}

// idOf creates a resource via its collection endpoint and returns the new id.
func (s *server) create(token, path string, body any) uint {
	s.t.Helper()
	code, env := s.do(http.MethodPost, path, token, body)
	if code != http.StatusCreated {
		s.t.Fatalf("POST %s: expected 201, got %d (%s) errors=%s", path, code, env.Message, env.Errors)
	}
	var out struct {
		ID uint `json:"id"`
	}
	s.decode(env.Data, &out)
	if out.ID == 0 {
		s.t.Fatalf("POST %s: created resource has no id", path)
	}
	return out.ID
}

// seedCatalogue creates one category + supplier and a single product with the
// given stock/price, returning the product id. Reused by several tests.
func (s *server) seedProduct(token string, sku string, quantity int, price, cost float64, reorder int) uint {
	s.t.Helper()
	catID := s.create(token, "/api/v1/categories", map[string]any{"name": "Beverages"})
	supID := s.create(token, "/api/v1/suppliers", map[string]any{"name": "Acme Supply", "email": "supply@acme.test"})
	return s.create(token, "/api/v1/products", map[string]any{
		"name":          "Product " + sku,
		"sku":           sku,
		"category_id":   catID,
		"supplier_id":   supID,
		"price":         price,
		"cost_price":    cost,
		"quantity":      quantity,
		"unit":          "pcs",
		"reorder_level": reorder,
	})
}

// --- tests ----------------------------------------------------------------

// The health probe must answer even without authentication; orchestration
// (load balancers, k8s readiness) depends on it.
func TestHealthEndpointIsPublicAndReportsUp(t *testing.T) {
	s := newServer(t)
	code, _ := s.do(http.MethodGet, "/health", "", nil)
	if code != http.StatusOK {
		t.Fatalf("GET /health: expected 200, got %d", code)
	}
}

// Authentication is the front door. We assert both the happy path and the two
// ways in should be refused: wrong password, and a protected route with no token.
func TestAuthentication(t *testing.T) {
	s := newServer(t)

	t.Run("rejects a wrong password with 401", func(t *testing.T) {
		code, _ := s.do(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"email":    adminEmail,
			"password": "not-the-password",
		})
		if code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for bad credentials, got %d", code)
		}
	})

	t.Run("refuses a protected route without a token", func(t *testing.T) {
		code, _ := s.do(http.MethodGet, "/api/v1/auth/me", "", nil)
		if code != http.StatusUnauthorized {
			t.Fatalf("expected 401 without a token, got %d", code)
		}
	})

	t.Run("issues a token that identifies the caller", func(t *testing.T) {
		token := s.login()
		code, env := s.do(http.MethodGet, "/api/v1/auth/me", token, nil)
		if code != http.StatusOK {
			t.Fatalf("GET /auth/me with a valid token: expected 200, got %d", code)
		}
		var me struct {
			User struct {
				Email string `json:"email"`
			} `json:"user"`
		}
		s.decode(env.Data, &me)
		if me.User.Email != adminEmail {
			t.Fatalf("/auth/me returned %q, want %q", me.User.Email, adminEmail)
		}
	})
}

// A product written through the API must be readable back with the same values.
// This proves request binding, persistence and serialization all line up.
func TestProductLifecycle(t *testing.T) {
	s := newServer(t)
	token := s.login()

	id := s.seedProduct(token, "SKU-001", 100, 49.99, 30, 10)

	code, env := s.do(http.MethodGet, fmt.Sprintf("/api/v1/products/%d", id), token, nil)
	if code != http.StatusOK {
		t.Fatalf("GET product: expected 200, got %d", code)
	}
	var p struct {
		ID       uint    `json:"id"`
		SKU      string  `json:"sku"`
		Price    float64 `json:"price"`
		Quantity int     `json:"quantity"`
	}
	s.decode(env.Data, &p)
	if p.ID != id || p.SKU != "SKU-001" || p.Quantity != 100 {
		t.Fatalf("read-back mismatch: %+v", p)
	}
	if p.Price != 49.99 {
		t.Fatalf("price round-trip mismatch: got %v, want 49.99", p.Price)
	}
}

// The core business rule of the whole system: selling moves money and stock,
// atomically and correctly. We check the arithmetic the invoice must perform
// (total, due) AND the side effect it must have on inventory, then prove the
// service refuses to sell what it does not have.
func TestSaleMovesStockAndComputesDue(t *testing.T) {
	s := newServer(t)
	token := s.login()

	productID := s.seedProduct(token, "SKU-SALE", 100, 50, 30, 10)
	customerID := s.create(token, "/api/v1/customers", map[string]any{"name": "Walk-in Buyer"})

	// Sell 10 @ 50 = 500. Pay 300 now, so 200 should be left on the customer's tab.
	code, env := s.do(http.MethodPost, "/api/v1/sales", token, map[string]any{
		"customer_id": customerID,
		"discount":    0,
		"tax_percent": 0,
		"paid_amount": 300,
		"items": []map[string]any{
			{"product_id": productID, "quantity": 10, "unit_price": 50},
		},
	})
	if code != http.StatusCreated {
		t.Fatalf("create sale: expected 201, got %d (%s) errors=%s", code, env.Message, env.Errors)
	}
	var sale struct {
		TotalAmount float64 `json:"total_amount"`
		PaidAmount  float64 `json:"paid_amount"`
		Due         float64 `json:"due"`
	}
	s.decode(env.Data, &sale)
	if !money(sale.TotalAmount, 500) {
		t.Errorf("total_amount = %v, want 500", sale.TotalAmount)
	}
	if !money(sale.Due, 200) {
		t.Errorf("due = %v, want 200", sale.Due)
	}

	// Inventory must have dropped by exactly what we sold: 100 - 10 = 90.
	_, env = s.do(http.MethodGet, fmt.Sprintf("/api/v1/products/%d", productID), token, nil)
	var p struct {
		Quantity int `json:"quantity"`
	}
	s.decode(env.Data, &p)
	if p.Quantity != 90 {
		t.Fatalf("stock after sale = %d, want 90", p.Quantity)
	}

	// Overselling the remaining 90 must be rejected, and must NOT touch stock.
	code, _ = s.do(http.MethodPost, "/api/v1/sales", token, map[string]any{
		"customer_id": customerID,
		"paid_amount": 0,
		"items": []map[string]any{
			{"product_id": productID, "quantity": 1000, "unit_price": 50},
		},
	})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("oversell: expected 422, got %d", code)
	}
	_, env = s.do(http.MethodGet, fmt.Sprintf("/api/v1/products/%d", productID), token, nil)
	s.decode(env.Data, &p)
	if p.Quantity != 90 {
		t.Fatalf("stock changed after a rejected oversell: got %d, want 90", p.Quantity)
	}
}

// The stock report is what a manager actually stares at. It must paginate
// (never dump the whole catalogue), summarize the full filtered set in SQL
// (not just the current page), and classify low/out-of-stock correctly.
func TestStockReportPaginatesFiltersAndSummarizes(t *testing.T) {
	s := newServer(t)
	token := s.login()

	// One shared category + supplier, then three products in distinct states.
	catID := s.create(token, "/api/v1/categories", map[string]any{"name": "Hardware"})
	supID := s.create(token, "/api/v1/suppliers", map[string]any{"name": "Bolt Co", "email": "bolt@acme.test"})
	mk := func(sku string, qty, reorder int) {
		s.create(token, "/api/v1/products", map[string]any{
			"name": "Item " + sku, "sku": sku, "category_id": catID, "supplier_id": supID,
			"price": 10, "cost_price": 6, "quantity": qty, "unit": "pcs", "reorder_level": reorder,
		})
	}
	mk("HEALTHY", 100, 10) // well stocked
	mk("LOW", 5, 10)       // 0 < qty <= reorder  -> low
	mk("OUT", 0, 10)       // qty == 0            -> out of stock

	// Page of 2 out of 3 rows.
	code, env := s.do(http.MethodGet, "/api/v1/reports/stock?page=1&per_page=2", token, nil)
	if code != http.StatusOK {
		t.Fatalf("stock report: expected 200, got %d", code)
	}
	var report struct {
		Summary struct {
			ProductCount int64   `json:"product_count"`
			TotalUnits   int64   `json:"total_units"`
			TotalValue   float64 `json:"total_value"`
			LowStock     int64   `json:"low_stock"`
			OutOfStock   int64   `json:"out_of_stock"`
		} `json:"summary"`
		Items []struct {
			SKU      string `json:"sku"`
			Quantity int    `json:"quantity"`
		} `json:"items"`
		Meta struct {
			Total      int64 `json:"total"`
			TotalPages int   `json:"total_pages"`
		} `json:"meta"`
	}
	s.decode(env.Data, &report)

	if report.Meta.Total != 3 {
		t.Errorf("meta.total = %d, want 3", report.Meta.Total)
	}
	if len(report.Items) != 2 {
		t.Errorf("page size = %d, want 2 (pagination not applied)", len(report.Items))
	}
	if report.Meta.TotalPages != 2 {
		t.Errorf("total_pages = %d, want 2", report.Meta.TotalPages)
	}
	// Summary is computed over ALL matching rows, not just the returned page.
	if report.Summary.ProductCount != 3 {
		t.Errorf("summary.product_count = %d, want 3", report.Summary.ProductCount)
	}
	if report.Summary.TotalUnits != 105 {
		t.Errorf("summary.total_units = %d, want 105 (100+5+0)", report.Summary.TotalUnits)
	}
	if report.Summary.LowStock != 1 {
		t.Errorf("summary.low_stock = %d, want 1", report.Summary.LowStock)
	}
	if report.Summary.OutOfStock != 1 {
		t.Errorf("summary.out_of_stock = %d, want 1", report.Summary.OutOfStock)
	}

	// The status filter must return only matching rows.
	_, env = s.do(http.MethodGet, "/api/v1/reports/stock?status=out", token, nil)
	s.decode(env.Data, &report)
	if len(report.Items) != 1 || report.Items[0].Quantity != 0 {
		t.Fatalf("status=out returned %d rows, want exactly 1 with quantity 0", len(report.Items))
	}
}

// money compares two amounts with a cent-level tolerance, so decimal<->float
// rounding never makes a correct result look wrong.
func money(got, want float64) bool {
	const epsilon = 0.005
	d := got - want
	if d < 0 {
		d = -d
	}
	return d < epsilon
}
