package models

// Setting holds the company's own master data (Firmenstammdaten) — the details
// that appear on invoices and reports. It is a singleton: exactly one row, kept
// at ID 1. A legally compliant invoice must show the seller's name, address and
// tax identifier, which is why these live in their own editable record rather
// than being hard-coded.
type Setting struct {
	BaseModel

	CompanyName string `gorm:"type:varchar(150);not null" json:"company_name"`
	Address     string `gorm:"type:varchar(255)" json:"address"`
	Phone       string `gorm:"type:varchar(50)" json:"phone"`
	Email       string `gorm:"type:varchar(100)" json:"email"`
	TaxID       string `gorm:"type:varchar(50)" json:"tax_id"` // VAT / tax registration number
	Currency    string `gorm:"type:varchar(10);not null;default:'BDT'" json:"currency"`
}
