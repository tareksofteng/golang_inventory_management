package services

import (
	"errors"
	"testing"

	"inventory-api/internal/models"

	"gorm.io/gorm"
)

// stubSettingRepo serves one settings row (or none) and records what was saved.
type stubSettingRepo struct {
	current *models.Setting
	saved   *models.Setting
}

func (s *stubSettingRepo) Get() (*models.Setting, error) {
	if s.current == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return s.current, nil
}

func (s *stubSettingRepo) Save(setting *models.Setting) error {
	s.saved = setting
	s.current = setting
	return nil
}

// Before anything is configured, Get must hand back usable defaults rather than
// an error, so the UI and invoices are never left blank.
func TestSettingDefaultsWhenUnset(t *testing.T) {
	svc := NewSettingService(&stubSettingRepo{})

	got, err := svc.Get()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.CompanyName == "" || got.Currency == "" {
		t.Errorf("defaults should fill company name and currency, got %+v", got)
	}
}

// Update guards the one field an invoice may not omit, and fills a missing
// currency so the record is always complete.
func TestSettingUpdate(t *testing.T) {
	t.Run("rejects an empty company name", func(t *testing.T) {
		repo := &stubSettingRepo{}
		svc := NewSettingService(repo)

		_, err := svc.Update(&models.Setting{CompanyName: ""})
		if !errors.Is(err, ErrCompanyNameRequired) {
			t.Fatalf("got %v, want ErrCompanyNameRequired", err)
		}
		if repo.saved != nil {
			t.Error("nothing should be saved when validation fails")
		}
	})

	t.Run("saves and defaults the currency when omitted", func(t *testing.T) {
		repo := &stubSettingRepo{}
		svc := NewSettingService(repo)

		got, err := svc.Update(&models.Setting{CompanyName: "Bdtask Ltd.", TaxID: "DE123456789"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.saved == nil {
			t.Fatal("expected the settings to be saved")
		}
		if got.Currency != "BDT" {
			t.Errorf("currency should default to BDT, got %q", got.Currency)
		}
		if got.TaxID != "DE123456789" {
			t.Errorf("tax id not persisted: %q", got.TaxID)
		}
	})
}
