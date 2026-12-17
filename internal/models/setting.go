package models

// Setting holds the company's own master data (Firmenstammdaten) — the details
// that appear on invoices and reports. It is a singleton: exactly one row, kept
// at ID 1. A legally compliant invoice must show the seller's name, address and
// tax identifier, which is why these live in their own editable record rather
// than being hard-coded.
type Setting struct {
	BaseModel

	CompanyName   string `gorm:"type:varchar(150);not null" json:"company_name"`
	Logo          string `gorm:"type:varchar(255)" json:"logo"` // uploaded logo URL, shown on invoices
	Address       string `gorm:"type:varchar(255)" json:"address"`
	City          string `gorm:"type:varchar(100)" json:"city"`
	Country       string `gorm:"type:varchar(100)" json:"country"`
	Phone         string `gorm:"type:varchar(50)" json:"phone"`
	Email         string `gorm:"type:varchar(100)" json:"email"`
	Website       string `gorm:"type:varchar(150)" json:"website"`
	TaxID         string `gorm:"type:varchar(50)" json:"tax_id"` // VAT / tax registration number
	RegNo         string `gorm:"type:varchar(50)" json:"reg_no"` // company registration / trade licence no.
	Currency      string `gorm:"type:varchar(10);not null;default:'BDT'" json:"currency"`
	InvoiceFooter string `gorm:"type:varchar(255)" json:"invoice_footer"` // note printed at the bottom of invoices
}
