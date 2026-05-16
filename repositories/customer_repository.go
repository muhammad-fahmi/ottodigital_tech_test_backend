package repositories

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GormCustomerRepository implements CustomerRepository using GORM
type GormCustomerRepository struct {
	db *gorm.DB
}

// NewCustomerRepository creates a new customer repository instance
func NewCustomerRepository(db *gorm.DB) CustomerRepository {
	return &GormCustomerRepository{db: db}
}

// Create creates a new customer
func (r *GormCustomerRepository) Create(customer *Customer) error {
	return r.db.Create(customer).Error
}

// GetByID gets a customer by ID
func (r *GormCustomerRepository) GetByID(id uuid.UUID) (*Customer, error) {
	var customer Customer
	err := r.db.First(&customer, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// GetByEmail gets a customer by email
func (r *GormCustomerRepository) GetByEmail(email string) (*Customer, error) {
	var customer Customer
	err := r.db.Where("email = ?", email).First(&customer).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// GetAll gets all customers with pagination
func (r *GormCustomerRepository) GetAll(page, limit int) ([]*Customer, int64, error) {
	offset := (page - 1) * limit

	var customers []*Customer
	var total int64

	if err := r.db.Model(&Customer{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.Offset(offset).Limit(limit).Find(&customers).Error
	if err != nil {
		return nil, 0, err
	}

	return customers, total, nil
}

// UpdatePoints updates customer points
func (r *GormCustomerRepository) UpdatePoints(id uuid.UUID, points int) error {
	var customer Customer
	return r.db.Model(&customer).Where("id = ?", id).Update("points", points).Error
}
