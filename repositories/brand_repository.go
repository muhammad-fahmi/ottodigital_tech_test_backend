package repositories

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GormBrandRepository implements BrandRepository using GORM
type GormBrandRepository struct {
	db *gorm.DB
}

// NewBrandRepository creates a new brand repository instance
func NewBrandRepository(db *gorm.DB) BrandRepository {
	return &GormBrandRepository{db: db}
}

// Create creates a new brand
func (r *GormBrandRepository) Create(brand *Brand) error {
	return r.db.Create(brand).Error
}

// GetByID gets a brand by ID
func (r *GormBrandRepository) GetByID(id uuid.UUID) (*Brand, error) {
	var brand Brand
	err := r.db.First(&brand, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &brand, nil
}

// GetAll gets all brands with pagination
func (r *GormBrandRepository) GetAll(page, limit int) ([]*Brand, int64, error) {
	offset := (page - 1) * limit

	var brands []*Brand
	var total int64

	if err := r.db.Model(&Brand{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.Offset(offset).Limit(limit).Find(&brands).Error
	if err != nil {
		return nil, 0, err
	}

	return brands, total, nil
}
