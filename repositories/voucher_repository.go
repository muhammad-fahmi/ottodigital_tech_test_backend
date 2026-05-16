package repositories

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GormVoucherRepository implements VoucherRepository using GORM
type GormVoucherRepository struct {
	db *gorm.DB
}

// NewVoucherRepository creates a new voucher repository instance
func NewVoucherRepository(db *gorm.DB) VoucherRepository {
	return &GormVoucherRepository{db: db}
}

// Create creates a new voucher
func (r *GormVoucherRepository) Create(voucher *Voucher) error {
	return r.db.Create(voucher).Error
}

// GetByID gets a voucher by ID
func (r *GormVoucherRepository) GetByID(id uuid.UUID) (*Voucher, error) {
	var voucher Voucher
	err := r.db.First(&voucher, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &voucher, nil
}

// GetActiveByID gets an active voucher by ID
func (r *GormVoucherRepository) GetActiveByID(id uuid.UUID) (*Voucher, error) {
	var voucher Voucher
	err := r.db.First(&voucher, "id = ? AND is_active = ?", id, true).Error
	if err != nil {
		return nil, err
	}
	return &voucher, nil
}

// GetByBrandID gets all vouchers for a brand with pagination
func (r *GormVoucherRepository) GetByBrandID(brandID uuid.UUID, page, limit int) ([]*Voucher, int64, error) {
	offset := (page - 1) * limit

	var vouchers []*Voucher
	var total int64

	if err := r.db.Model(&Voucher{}).Where("brand_id = ?", brandID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.Where("brand_id = ?", brandID).Offset(offset).Limit(limit).Find(&vouchers).Error
	if err != nil {
		return nil, 0, err
	}

	return vouchers, total, nil
}

// GetAll gets all vouchers with pagination
func (r *GormVoucherRepository) GetAll(page, limit int) ([]*Voucher, int64, error) {
	offset := (page - 1) * limit

	var vouchers []*Voucher
	var total int64

	if err := r.db.Model(&Voucher{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.Offset(offset).Limit(limit).Find(&vouchers).Error
	if err != nil {
		return nil, 0, err
	}

	return vouchers, total, nil
}
