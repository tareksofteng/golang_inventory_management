package repositories

import (
	"inventory-api/internal/models"

	"gorm.io/gorm"
)

// SettingRepository reads and writes the singleton company settings row.
type SettingRepository interface {
	Get() (*models.Setting, error) // returns gorm.ErrRecordNotFound when unset
	Save(setting *models.Setting) error
}

type settingRepository struct {
	db *gorm.DB
}

func NewSettingRepository(db *gorm.DB) SettingRepository {
	return &settingRepository{db: db}
}

func (r *settingRepository) Get() (*models.Setting, error) {
	var s models.Setting
	if err := r.db.First(&s, 1).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// Save upserts the single settings row, always at ID 1.
func (r *settingRepository) Save(setting *models.Setting) error {
	setting.ID = 1
	return r.db.Save(setting).Error
}
