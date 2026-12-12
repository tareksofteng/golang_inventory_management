package services

import (
	"errors"

	"inventory-api/internal/models"
	"inventory-api/internal/repositories"

	"gorm.io/gorm"
)

// ErrCompanyNameRequired is returned when settings are saved without a company
// name — the one field an invoice cannot legally omit.
var ErrCompanyNameRequired = errors.New("company name is required")

type SettingService interface {
	Get() (*models.Setting, error)
	Update(in *models.Setting) (*models.Setting, error)
}

type settingService struct {
	repo repositories.SettingRepository
}

func NewSettingService(repo repositories.SettingRepository) SettingService {
	return &settingService{repo: repo}
}

// Get returns the saved settings, or sensible defaults when none have been saved
// yet, so the UI and invoices always have something to show.
func (s *settingService) Get() (*models.Setting, error) {
	setting, err := s.repo.Get()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Setting{CompanyName: "My Company", Currency: "BDT"}, nil
		}
		return nil, err
	}
	return setting, nil
}

// Update validates and persists the company settings.
func (s *settingService) Update(in *models.Setting) (*models.Setting, error) {
	if in.CompanyName == "" {
		return nil, ErrCompanyNameRequired
	}
	if in.Currency == "" {
		in.Currency = "BDT"
	}
	if err := s.repo.Save(in); err != nil {
		return nil, err
	}
	return s.repo.Get()
}
