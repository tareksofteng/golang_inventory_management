// Command seeddemo bulk-loads realistic demo products so the system can be
// demonstrated and benchmarked at scale (e.g. 50,000 products). It is a
// standalone tool — it never runs as part of the API boot — and is safe to
// re-run: it tops up to the target count using a reserved "DMO-" SKU range.
//
// Usage:
//
//	go run ./cmd/seeddemo            # loads up to 50,000 demo products
//	go run ./cmd/seeddemo 100000     # custom target
package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"time"

	"inventory-api/config"
	"inventory-api/internal/models"
	"inventory-api/pkg/database"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Made-up but realistic brand words (no real trademarks) and category-specific
// product nouns, combined with a variant so names read like a real catalogue.
var brands = []string{"Nexon", "Volta", "Aura", "Orbit", "Zenith", "Lumen", "Pulse", "Arca", "Crest", "Vertex", "Nova", "Onyx"}

var catalogue = map[string][]string{
	"Electronics":    {"LED Smart TV", "Bluetooth Speaker", "Wireless Mouse", "USB-C Charger", "Power Bank", "Smart Watch", "Noise-Cancel Earbuds", "HDMI Cable", "1080p Webcam", "Mechanical Keyboard", "Laptop Stand", "Portable SSD"},
	"Groceries":      {"Basmati Rice 5kg", "Sunflower Oil 1L", "Green Tea 100g", "Instant Coffee 200g", "Wheat Flour 2kg", "Red Lentils 1kg", "Honey 500g", "Olive Oil 750ml", "Rolled Oats 1kg", "Mixed Spices 250g"},
	"Home & Kitchen": {"Non-stick Fry Pan", "Stainless Steel Pot", "Ceramic Dinner Set", "Glass Water Jug", "Knife Set", "Food Storage Box", "Electric Kettle", "Rice Cooker", "Blender 500W", "Cutting Board"},
	"Fashion":        {"Cotton T-Shirt", "Denim Jacket", "Running Shoes", "Leather Wallet", "Canvas Backpack", "Wool Sweater", "Formal Shirt", "Sports Cap", "Analog Watch", "Sunglasses"},
	"Stationery":     {"A4 Notebook", "Gel Pen Pack", "Sticky Notes", "File Folder", "Desk Organizer", "Highlighter Set", "Stapler", "Printer Paper 500", "Whiteboard Marker", "Scientific Calculator"},
	"Hardware":       {"Cordless Drill", "Screwdriver Set", "Measuring Tape 5m", "LED Work Light", "Socket Wrench Set", "Hammer", "Utility Knife", "Safety Gloves", "Paint Roller", "Extension Cord"},
}

var variants = []string{"Black", "White", "Silver", "Blue", "Red", "Pro", "Lite", "Mini", "Max", "2024", "Plus", "Gen 2", "Compact", "XL"}
var units = []string{"pcs", "box", "set", "pack"}

const (
	defaultTarget = 50000
	batchSize     = 1000
	skuPrefix     = "DMO-"
)

func main() {
	target := defaultTarget
	if len(os.Args) > 1 {
		if n, err := strconv.Atoi(os.Args[1]); err == nil && n > 0 {
			target = n
		}
	}

	cfg := config.Load()
	db, err := database.Connect(cfg.DB.DSN(), true) // quiet logger — we print our own progress
	if err != nil {
		log.Fatalf("seeddemo: database connection failed: %v", err)
	}
	db = db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})

	if err := models.AutoMigrate(db); err != nil {
		log.Fatalf("seeddemo: migration failed: %v", err)
	}

	categoryIDs := ensureCategories(db)
	supplierIDs := ensureSuppliers(db)

	var existing int64
	db.Model(&models.Product{}).Where("sku LIKE ?", skuPrefix+"%").Count(&existing)
	if int(existing) >= target {
		fmt.Printf("seeddemo: already have %d demo products (target %d) — nothing to do.\n", existing, target)
		return
	}

	toCreate := target - int(existing)
	fmt.Printf("seeddemo: creating %d demo products (existing %d, target %d)…\n", toCreate, existing, target)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	start := time.Now()

	batch := make([]models.Product, 0, batchSize)
	for i := 0; i < toCreate; i++ {
		seq := int(existing) + i + 1
		batch = append(batch, generateProduct(seq, categoryIDs, supplierIDs, rng))

		if len(batch) == batchSize || i == toCreate-1 {
			if err := db.CreateInBatches(batch, batchSize).Error; err != nil {
				log.Fatalf("seeddemo: insert failed at %d: %v", seq, err)
			}
			fmt.Printf("\r  inserted %d / %d", seq, target)
			batch = batch[:0]
		}
	}

	var total int64
	db.Model(&models.Product{}).Count(&total)
	fmt.Printf("\nseeddemo: done in %s. Total products in catalogue: %d\n", time.Since(start).Round(time.Millisecond), total)
}

func generateProduct(seq int, categoryIDs, supplierIDs []uint, rng *rand.Rand) models.Product {
	cats := make([]string, 0, len(catalogue))
	for name := range catalogue {
		cats = append(cats, name)
	}
	catName := cats[seq%len(cats)]
	noun := catalogue[catName][rng.Intn(len(catalogue[catName]))]
	brand := brands[rng.Intn(len(brands))]
	variant := variants[rng.Intn(len(variants))]

	cost := float64(rng.Intn(9500)+50) + rng.Float64()
	cost = float64(int(cost*100)) / 100
	price := float64(int(cost*(1.15+rng.Float64()*0.6)*100)) / 100 // 15%–75% markup

	return models.Product{
		Name:         fmt.Sprintf("%s %s %s", brand, noun, variant),
		SKU:          fmt.Sprintf("%s%06d", skuPrefix, seq),
		CategoryID:   categoryIDs[rng.Intn(len(categoryIDs))],
		SupplierID:   supplierIDs[rng.Intn(len(supplierIDs))],
		Price:        price,
		CostPrice:    cost,
		Quantity:     rng.Intn(500),
		ReorderLevel: 10 + rng.Intn(40),
		Unit:         units[rng.Intn(len(units))],
		IsActive:     true,
	}
}

// ensureCategories makes sure the catalogue's categories exist and returns their
// real ids, read back from the database so an id is never zero/invalid.
func ensureCategories(db *gorm.DB) []uint {
	names := make([]string, 0, len(catalogue))
	for name := range catalogue {
		names = append(names, name)
		var n int64
		db.Model(&models.Category{}).Where("name = ?", name).Count(&n)
		if n == 0 {
			_ = db.Create(&models.Category{Name: name, IsActive: true}).Error
		}
	}
	var ids []uint
	db.Model(&models.Category{}).Where("name IN ?", names).Pluck("id", &ids)
	if len(ids) == 0 {
		log.Fatal("seeddemo: no categories available")
	}
	return ids
}

// ensureSuppliers makes sure a handful of demo suppliers exist and returns their ids.
func ensureSuppliers(db *gorm.DB) []uint {
	suppliers := []struct{ name, email string }{
		{"Global Traders Ltd.", "global@demo.local"},
		{"Metro Distribution", "metro@demo.local"},
		{"Prime Wholesale Co.", "prime@demo.local"},
		{"Unity Supplies", "unity@demo.local"},
		{"Apex Imports", "apex@demo.local"},
		{"Summit Agencies", "summit@demo.local"},
	}
	names := make([]string, 0, len(suppliers))
	for _, sup := range suppliers {
		names = append(names, sup.name)
		var n int64
		db.Model(&models.Supplier{}).Where("name = ?", sup.name).Count(&n)
		if n == 0 {
			_ = db.Create(&models.Supplier{Name: sup.name, Email: sup.email, IsActive: true}).Error
		}
	}
	var ids []uint
	db.Model(&models.Supplier{}).Where("name IN ?", names).Pluck("id", &ids)
	if len(ids) == 0 {
		log.Fatal("seeddemo: no suppliers available")
	}
	return ids
}
