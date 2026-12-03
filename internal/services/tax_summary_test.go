package services

import (
	"testing"
	"time"

	"inventory-api/internal/models"
)

// The VAT summary nets the tax charged to customers (output tax) against the tax
// paid to suppliers (input tax). The figure that goes to the tax office is the
// difference, and it can be negative — a refund — when a period's purchases carry
// more VAT than its sales.
func TestTaxSummary(t *testing.T) {
	repo := stubReportRepo{
		sales: []models.Sale{
			{Subtotal: 1000, Discount: 0, TaxAmount: 190}, // net 1000, VAT 190
			{Subtotal: 500, Discount: 100, TaxAmount: 76}, // net 400, VAT 76
		},
		purchases: []models.Purchase{
			{Subtotal: 800, Discount: 0, TaxAmount: 152}, // net 800, VAT 152
		},
	}
	svc := NewReportService(repo)

	report, err := svc.TaxSummary(time.Now(), time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertMoney(t, "net sales", report.NetSales, 1400)  // 1000 + 400
	assertMoney(t, "output tax", report.OutputTax, 266) // 190 + 76
	assertMoney(t, "net purchases", report.NetPurchases, 800)
	assertMoney(t, "input tax", report.InputTax, 152)
	assertMoney(t, "VAT payable", report.VatPayable, 114) // 266 - 152
}

// With no activity in the period every figure is zero, not a stray value.
func TestTaxSummaryEmpty(t *testing.T) {
	svc := NewReportService(stubReportRepo{})
	report, err := svc.TaxSummary(time.Now(), time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertMoney(t, "VAT payable", report.VatPayable, 0)
	assertMoney(t, "output tax", report.OutputTax, 0)
}
