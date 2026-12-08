package services

import (
	"testing"
	"time"

	"inventory-api/internal/models"
)

func purchaseAgedDays(asOf time.Time, supplierID uint, supplier string, due float64, days int) models.Purchase {
	p := models.Purchase{SupplierID: supplierID, Due: due, Supplier: &models.Supplier{Name: supplier}}
	p.CreatedAt = asOf.AddDate(0, 0, -days)
	return p
}

// PayableAging is the buying-side mirror of ReceivableAging: it ages what the
// business still owes each supplier. The same bucketing and per-supplier
// aggregation must hold, so the two reports can be trusted against each other.
func TestPayableAging(t *testing.T) {
	asOf := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

	repo := stubReportRepo{purchases: []models.Purchase{
		purchaseAgedDays(asOf, 1, "Walton Group", 3000, 5),  // current
		purchaseAgedDays(asOf, 1, "Walton Group", 1000, 75), // 61–90
		purchaseAgedDays(asOf, 2, "BD Task Ltd.", 500, 200), // 90+
	}}
	svc := NewReportService(repo)

	report, err := svc.PayableAging(asOf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(report.Rows) != 2 {
		t.Fatalf("got %d supplier rows, want 2", len(report.Rows))
	}

	// Walton's two bills collapse into one row across two buckets.
	walton := report.Rows[0]
	if walton.Customer != "Walton Group" {
		t.Fatalf("expected Walton first (insertion order), got %q", walton.Customer)
	}
	assertMoney(t, "walton current", walton.Current, 3000)
	assertMoney(t, "walton 61-90", walton.Days60, 1000)
	assertMoney(t, "walton total", walton.Total, 4000)

	assertMoney(t, "bdtask 90+", report.Rows[1].Days90, 500)

	assertMoney(t, "totals current", report.Totals.Current, 3000)
	assertMoney(t, "totals 61-90", report.Totals.Days60, 1000)
	assertMoney(t, "totals 90+", report.Totals.Days90, 500)
	assertMoney(t, "totals grand", report.Totals.Total, 4500)
}
