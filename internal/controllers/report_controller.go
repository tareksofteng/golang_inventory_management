package controllers

import (
	"strconv"
	"time"

	"inventory-api/internal/services"
	"inventory-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type ReportController struct {
	service services.ReportService
}

func NewReportController(service services.ReportService) *ReportController {
	return &ReportController{service: service}
}

// parseDateRange reads ?from=YYYY-MM-DD&to=YYYY-MM-DD. Missing values default
// to the current month. The returned `to` is EXCLUSIVE (next day 00:00) so the
// whole "to" day is included in a `< to` query.
func parseDateRange(c *gin.Context) (time.Time, time.Time) {
	now := time.Now()
	loc := now.Location()

	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	toExcl := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, 1)

	if f := c.Query("from"); f != "" {
		if t, err := time.ParseInLocation("2006-01-02", f, loc); err == nil {
			from = t
		}
	}
	if t2 := c.Query("to"); t2 != "" {
		if t, err := time.ParseInLocation("2006-01-02", t2, loc); err == nil {
			toExcl = t.AddDate(0, 0, 1)
		}
	}
	return from, toExcl
}

// Sales godoc
// @Summary  Sales report for a date range
// @Tags     Reports
// @Produce  json
// @Security BearerAuth
// @Param    from  query     string  false  "From date (YYYY-MM-DD)"
// @Param    to    query     string  false  "To date (YYYY-MM-DD)"
// @Success  200   {object}  map[string]interface{}
// @Router   /reports/sales [get]
func (ctrl *ReportController) Sales(c *gin.Context) {
	from, to := parseDateRange(c)
	report, err := ctrl.service.Sales(from, to)
	if err != nil {
		response.InternalError(c, "Failed to build sales report")
		return
	}
	response.Success(c, "Sales report", report)
}

// ReorderSuggestions godoc
// @Summary  Purchasing suggestions for products at or below their reorder level
// @Tags     Reports
// @Produce  json
// @Security BearerAuth
// @Success  200  {object}  map[string]interface{}
// @Router   /reports/reorder [get]
func (ctrl *ReportController) ReorderSuggestions(c *gin.Context) {
	report, err := ctrl.service.ReorderSuggestions()
	if err != nil {
		response.InternalError(c, "Failed to build reorder suggestions")
		return
	}
	response.Success(c, "Reorder suggestions", report)
}

// PayableAging godoc
// @Summary  Payables aging report (outstanding supplier balances by age)
// @Tags     Reports
// @Produce  json
// @Security BearerAuth
// @Param    as_of  query  string  false  "As-of date (YYYY-MM-DD), defaults to today"
// @Success  200    {object}  map[string]interface{}
// @Router   /reports/payable-aging [get]
func (ctrl *ReportController) PayableAging(c *gin.Context) {
	asOf := time.Now()
	if v := c.Query("as_of"); v != "" {
		if t, err := time.ParseInLocation("2006-01-02", v, time.Now().Location()); err == nil {
			asOf = t.Add(24*time.Hour - time.Second)
		}
	}

	report, err := ctrl.service.PayableAging(asOf)
	if err != nil {
		response.InternalError(c, "Failed to build payables aging")
		return
	}
	response.Success(c, "Payables aging", report)
}

// TaxSummary godoc
// @Summary  VAT summary for a date range (output tax, input tax, VAT payable)
// @Tags     Reports
// @Produce  json
// @Security BearerAuth
// @Param    from  query  string  false  "From date (YYYY-MM-DD)"
// @Param    to    query  string  false  "To date (YYYY-MM-DD)"
// @Success  200   {object}  map[string]interface{}
// @Router   /reports/tax [get]
func (ctrl *ReportController) TaxSummary(c *gin.Context) {
	from, to := parseDateRange(c)
	report, err := ctrl.service.TaxSummary(from, to)
	if err != nil {
		response.InternalError(c, "Failed to build tax summary")
		return
	}
	response.Success(c, "Tax summary", report)
}

// ReceivableAging godoc
// @Summary  Receivables aging report (outstanding customer balances by age)
// @Tags     Reports
// @Produce  json
// @Security BearerAuth
// @Param    as_of  query  string  false  "As-of date (YYYY-MM-DD), defaults to today"
// @Success  200    {object}  map[string]interface{}
// @Router   /reports/receivable-aging [get]
func (ctrl *ReportController) ReceivableAging(c *gin.Context) {
	// As-of defaults to now; an explicit date is taken at end-of-day so an
	// invoice made that same day counts as 0 days old.
	asOf := time.Now()
	if v := c.Query("as_of"); v != "" {
		if t, err := time.ParseInLocation("2006-01-02", v, time.Now().Location()); err == nil {
			asOf = t.Add(24*time.Hour - time.Second)
		}
	}

	report, err := ctrl.service.ReceivableAging(asOf)
	if err != nil {
		response.InternalError(c, "Failed to build receivables aging")
		return
	}
	response.Success(c, "Receivables aging", report)
}

// ProductProfit godoc
// @Summary  Product profitability report for a date range (revenue, COGS, profit per product)
// @Tags     Reports
// @Produce  json
// @Security BearerAuth
// @Param    from  query     string  false  "From date (YYYY-MM-DD)"
// @Param    to    query     string  false  "To date (YYYY-MM-DD)"
// @Success  200   {object}  map[string]interface{}
// @Router   /reports/product-profit [get]
func (ctrl *ReportController) ProductProfit(c *gin.Context) {
	from, to := parseDateRange(c)
	report, err := ctrl.service.ProductProfit(from, to)
	if err != nil {
		response.InternalError(c, "Failed to build product profit report")
		return
	}
	response.Success(c, "Product profit report", report)
}

// Purchases godoc
// @Summary  Purchase report for a date range
// @Tags     Reports
// @Produce  json
// @Security BearerAuth
// @Param    from  query     string  false  "From date (YYYY-MM-DD)"
// @Param    to    query     string  false  "To date (YYYY-MM-DD)"
// @Success  200   {object}  map[string]interface{}
// @Router   /reports/purchases [get]
func (ctrl *ReportController) Purchases(c *gin.Context) {
	from, to := parseDateRange(c)
	report, err := ctrl.service.Purchases(from, to)
	if err != nil {
		response.InternalError(c, "Failed to build purchase report")
		return
	}
	response.Success(c, "Purchase report", report)
}

// CustomerDue godoc
// @Summary  Customers with outstanding due
// @Tags     Reports
// @Produce  json
// @Security BearerAuth
// @Success  200  {object}  map[string]interface{}
// @Router   /reports/customer-due [get]
func (ctrl *ReportController) CustomerDue(c *gin.Context) {
	report, err := ctrl.service.CustomerDue()
	if err != nil {
		response.InternalError(c, "Failed to build customer due report")
		return
	}
	response.Success(c, "Customer due report", report)
}

// SupplierDue godoc
// @Summary  Suppliers we owe money to
// @Tags     Reports
// @Produce  json
// @Security BearerAuth
// @Success  200  {object}  map[string]interface{}
// @Router   /reports/supplier-due [get]
func (ctrl *ReportController) SupplierDue(c *gin.Context) {
	report, err := ctrl.service.SupplierDue()
	if err != nil {
		response.InternalError(c, "Failed to build supplier due report")
		return
	}
	response.Success(c, "Supplier due report", report)
}

// Stock godoc
// @Summary  Current stock report with total stock value
// @Tags     Reports
// @Produce  json
// @Security BearerAuth
// @Success  200  {object}  map[string]interface{}
// @Param    category_id  query  int  false  "Filter by category id"
// @Router   /reports/stock [get]
func (ctrl *ReportController) Stock(c *gin.Context) {
	categoryID, _ := strconv.ParseUint(c.Query("category_id"), 10, 64)
	report, err := ctrl.service.Stock(uint(categoryID))
	if err != nil {
		response.InternalError(c, "Failed to build stock report")
		return
	}
	response.Success(c, "Stock report", report)
}
