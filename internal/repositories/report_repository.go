package repositories

import (
	"time"

	"inventory-api/internal/models"

	"gorm.io/gorm"
)

// ProductProfitRow is one product's sales performance over a period. Revenue is
// the sum of line subtotals (quantity * unit price); invoice-level discounts are
// not allocated per line, matching the dashboard's top-selling revenue.
type ProductProfitRow struct {
	ProductID    uint    `json:"product_id"`
	Name         string  `json:"name"`
	QuantitySold int64   `json:"quantity_sold"`
	Revenue      float64 `json:"revenue"`
	Cogs         float64 `json:"cogs"`
}

// ReportRepository runs the read queries behind the Reports screens.
type ReportRepository interface {
	SalesBetween(from, to time.Time) ([]models.Sale, error)
	PurchasesBetween(from, to time.Time) ([]models.Purchase, error)
	CustomersWithDue() ([]models.Customer, error)
	SuppliersWithDue() ([]models.Supplier, error)
	StockItems(f StockFilter) ([]models.Product, int64, error)
	StockSummary(categoryID uint, search string) (StockSummary, error)
	ProductProfit(from, to time.Time) ([]ProductProfitRow, error)
	UnpaidSales() ([]models.Sale, error)
	UnpaidPurchases() ([]models.Purchase, error)
	ReorderCandidates() ([]models.Product, error)
}

type reportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) ReportRepository {
	return &reportRepository{db: db}
}

// SalesBetween returns sales in [from, to) with their customer preloaded.
func (r *reportRepository) SalesBetween(from, to time.Time) ([]models.Sale, error) {
	var sales []models.Sale
	err := r.db.
		Preload("Customer").
		Where("created_at >= ? AND created_at < ?", from, to).
		Order("id DESC").
		Find(&sales).Error
	return sales, err
}

// ProductProfit aggregates sold units, revenue and COGS per product for sales
// in [from, to), ordered by gross profit (revenue - cogs) descending.
func (r *reportRepository) ProductProfit(from, to time.Time) ([]ProductProfitRow, error) {
	var rows []ProductProfitRow
	err := r.db.Table("sale_items").
		Select(
			"products.id as product_id, products.name as name, "+
				"SUM(sale_items.quantity) as quantity_sold, "+
				"SUM(sale_items.subtotal) as revenue, "+
				"SUM(sale_items.unit_cost * sale_items.quantity) as cogs").
		Joins("JOIN sales ON sales.id = sale_items.sale_id").
		Joins("JOIN products ON products.id = sale_items.product_id").
		Where("sale_items.deleted_at IS NULL AND sales.deleted_at IS NULL").
		Where("sales.created_at >= ? AND sales.created_at < ?", from, to).
		Group("products.id, products.name").
		Order("SUM(sale_items.subtotal) - SUM(sale_items.unit_cost * sale_items.quantity) DESC").
		Scan(&rows).Error
	return rows, err
}

func (r *reportRepository) PurchasesBetween(from, to time.Time) ([]models.Purchase, error) {
	var purchases []models.Purchase
	err := r.db.
		Preload("Supplier").
		Where("created_at >= ? AND created_at < ?", from, to).
		Order("id DESC").
		Find(&purchases).Error
	return purchases, err
}

// UnpaidSales returns every sale with an outstanding balance, oldest first,
// with the customer preloaded — the raw material for a receivables aging report.
func (r *reportRepository) UnpaidSales() ([]models.Sale, error) {
	var sales []models.Sale
	err := r.db.Preload("Customer").Where("due > 0").Order("created_at ASC").Find(&sales).Error
	return sales, err
}

// UnpaidPurchases returns every purchase with an outstanding balance, oldest
// first, with the supplier preloaded — the basis for a payables aging report.
func (r *reportRepository) UnpaidPurchases() ([]models.Purchase, error) {
	var purchases []models.Purchase
	err := r.db.Preload("Supplier").Where("due > 0").Order("created_at ASC").Find(&purchases).Error
	return purchases, err
}

// ReorderCandidates lists active products at or below their reorder level, with
// their supplier preloaded and the most depleted first.
func (r *reportRepository) ReorderCandidates() ([]models.Product, error) {
	var products []models.Product
	err := r.db.Preload("Supplier").
		Where("is_active = ? AND quantity <= reorder_level", true).
		Order("quantity ASC").
		Find(&products).Error
	return products, err
}

// CustomersWithDue lists customers who owe money, biggest first.
func (r *reportRepository) CustomersWithDue() ([]models.Customer, error) {
	var customers []models.Customer
	err := r.db.Where("due > 0").Order("due DESC").Find(&customers).Error
	return customers, err
}

// SuppliersWithDue lists suppliers we owe money to, biggest first.
func (r *reportRepository) SuppliersWithDue() ([]models.Supplier, error) {
	var suppliers []models.Supplier
	err := r.db.Where("due > 0").Order("due DESC").Find(&suppliers).Error
	return suppliers, err
}

// StockFilter narrows the stock report. Status is "" (all), "low"
// (0 < qty <= reorder level), "out" (qty == 0) or "in" (qty > reorder level).
// Offset/Limit paginate the item rows so the sheet stays fast at 50k+ products.
type StockFilter struct {
	CategoryID uint
	Search     string
	Status     string
	Offset     int
	Limit      int
}

// StockSummary are aggregates computed in SQL over the whole filtered scope —
// not just the current page — so the summary cards stay accurate under paging.
type StockSummary struct {
	ProductCount int64   `json:"product_count"`
	TotalUnits   int64   `json:"total_units"`
	TotalValue   float64 `json:"total_value"`
	LowStock     int64   `json:"low_stock"`
	OutOfStock   int64   `json:"out_of_stock"`
}

// stockScope is the shared base query: active products, optionally narrowed by
// category and a name/SKU search. The status filter is applied separately so
// the summary cards can describe the full scope regardless of the table filter.
func (r *reportRepository) stockScope(categoryID uint, search string) *gorm.DB {
	q := r.db.Model(&models.Product{}).Where("is_active = ?", true)
	if categoryID > 0 {
		q = q.Where("category_id = ?", categoryID)
	}
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("name LIKE ? OR sku LIKE ?", like, like)
	}
	return q
}

func applyStockStatus(q *gorm.DB, status string) *gorm.DB {
	switch status {
	case "out":
		return q.Where("quantity = 0")
	case "low":
		return q.Where("quantity > 0 AND quantity <= reorder_level")
	case "in":
		return q.Where("quantity > reorder_level")
	}
	return q
}

// StockItems returns one paginated, filtered page of products plus the total
// row count for that filter (for pagination), lowest stock first.
func (r *reportRepository) StockItems(f StockFilter) ([]models.Product, int64, error) {
	base := applyStockStatus(r.stockScope(f.CategoryID, f.Search), f.Status)

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var products []models.Product
	q := base.Preload("Category").Order("quantity ASC")
	if f.Limit > 0 { // Limit <= 0 means "all rows" — used by the CSV export.
		q = q.Offset(f.Offset).Limit(f.Limit)
	}
	err := q.Find(&products).Error
	return products, total, err
}

// StockSummary aggregates count, units, value and the low/out breakdown over the
// category+search scope (the status filter is intentionally ignored here).
func (r *reportRepository) StockSummary(categoryID uint, search string) (StockSummary, error) {
	var s StockSummary
	var agg struct {
		Count int64
		Units int64
		Value float64
	}
	if err := r.stockScope(categoryID, search).
		Select("COUNT(*) AS count, COALESCE(SUM(quantity),0) AS units, COALESCE(SUM(quantity*cost_price),0) AS value").
		Scan(&agg).Error; err != nil {
		return s, err
	}
	s.ProductCount, s.TotalUnits, s.TotalValue = agg.Count, agg.Units, agg.Value

	if err := r.stockScope(categoryID, search).Where("quantity = 0").Count(&s.OutOfStock).Error; err != nil {
		return s, err
	}
	if err := r.stockScope(categoryID, search).Where("quantity > 0 AND quantity <= reorder_level").Count(&s.LowStock).Error; err != nil {
		return s, err
	}
	return s, nil
}
