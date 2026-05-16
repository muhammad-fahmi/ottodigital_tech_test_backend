package repositories

import (
	"github.com/google/uuid"
)

// BrandRepository defines the interface for brand data operations
type BrandRepository interface {
	Create(brand *Brand) error
	GetByID(id uuid.UUID) (*Brand, error)
	GetAll(page, limit int) ([]*Brand, int64, error)
}

// VoucherRepository defines the interface for voucher data operations
type VoucherRepository interface {
	Create(voucher *Voucher) error
	GetByID(id uuid.UUID) (*Voucher, error)
	GetByBrandID(brandID uuid.UUID, page, limit int) ([]*Voucher, int64, error)
	GetAll(page, limit int) ([]*Voucher, int64, error)
	GetActiveByID(id uuid.UUID) (*Voucher, error)
}

// CustomerRepository defines the interface for customer data operations
type CustomerRepository interface {
	Create(customer *Customer) error
	GetByID(id uuid.UUID) (*Customer, error)
	GetByEmail(email string) (*Customer, error)
	GetAll(page, limit int) ([]*Customer, int64, error)
	UpdatePoints(id uuid.UUID, points int) error
}

// TransactionRepository defines the interface for transaction data operations
type TransactionRepository interface {
	Create(transaction *Transaction, items []*TransactionItem) error
	GetByID(id uuid.UUID) (*Transaction, error)
	GetByCustomerID(customerID uuid.UUID) ([]*Transaction, error)
}
