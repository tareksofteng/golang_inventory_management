package services

import (
	"testing"

	"inventory-api/internal/models"
)

// The reorder-up-to policy must bring stock back to twice the reorder level, and
// never propose a zero or negative order for a product that has hit its reorder
// point.
func TestSuggestedOrderQty(t *testing.T) {
	cases := []struct {
		quantity, reorderLevel, want int
	}{
		{0, 10, 20},  // empty shelf -> fill to 2x
		{5, 10, 15},  // partially stocked
		{10, 10, 10}, // exactly at the reorder point
		{3, 20, 37},  // higher reorder level
		{10, 5, 1},   // already above 2x -> still order at least one
	}
	for _, c := range cases {
		if got := suggestedOrderQty(c.quantity, c.reorderLevel); got != c.want {
			t.Errorf("suggestedOrderQty(%d, %d) = %d, want %d", c.quantity, c.reorderLevel, got, c.want)
		}
	}
}

func product(id uint, name, sku string, qty, reorder int, cost float64, supplier string) models.Product {
	p := models.Product{Name: name, SKU: sku, Quantity: qty, ReorderLevel: reorder, CostPrice: cost, Supplier: &models.Supplier{Name: supplier}}
	p.ID = id
	return p
}

// The suggestions report turns reorder candidates into a buyer's worklist: a
// quantity to order and its estimated cost, plus the grand total to budget.
func TestReorderSuggestions(t *testing.T) {
	repo := stubReportRepo{candidates: []models.Product{
		product(1, "Monitor", "MON-1", 2, 10, 14000, "BD Task Ltd."), // suggest 18 @14000 = 252000
		product(2, "Cable", "CAB-1", 0, 5, 100, "Walton Group"),      // suggest 10 @100 = 1000
	}}
	svc := NewReportService(repo)

	report, err := svc.ReorderSuggestions()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(report.Items) != 2 {
		t.Fatalf("got %d items, want 2", len(report.Items))
	}

	mon := report.Items[0]
	if mon.SuggestedQty != 18 {
		t.Errorf("monitor suggested qty = %d, want 18", mon.SuggestedQty)
	}
	assertMoney(t, "monitor estimated cost", mon.EstimatedCost, 252000)
	if mon.Supplier != "BD Task Ltd." {
		t.Errorf("supplier not carried through: %q", mon.Supplier)
	}

	assertMoney(t, "total estimated cost", report.TotalEstimatedCost, 253000) // 252000 + 1000
}
