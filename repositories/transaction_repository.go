package repositories

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GormTransactionRepository implements TransactionRepository using GORM
type GormTransactionRepository struct {
	db *gorm.DB
}

// NewTransactionRepository creates a new transaction repository instance
func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &GormTransactionRepository{db: db}
}

// Create creates a new transaction with items
func (r *GormTransactionRepository) Create(transaction *Transaction, items []*TransactionItem) error {
	tx := r.db.Begin()

	if err := tx.Create(transaction).Error; err != nil {
		tx.Rollback()
		return err
	}

	for _, item := range items {
		item.TransactionID = transaction.ID
		if err := tx.Create(item).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

// GetByID gets a transaction by ID
func (r *GormTransactionRepository) GetByID(id uuid.UUID) (*Transaction, error) {
	var transaction Transaction
	err := r.db.First(&transaction, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// GetByCustomerID gets all transactions for a customer
func (r *GormTransactionRepository) GetByCustomerID(customerID uuid.UUID) ([]*Transaction, error) {
	var transactions []*Transaction
	err := r.db.Where("customer_id = ?", customerID).Find(&transactions).Error
	if err != nil {
		return nil, err
	}
	return transactions, nil
}
