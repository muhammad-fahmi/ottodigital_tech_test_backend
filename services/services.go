package services

import (
	"errors"
	"time"

	"my-backend-app/repositories"

	"github.com/google/uuid"
)

var (
	ErrBrandNotFound      = errors.New("brand not found")
	ErrInvalidBrandName   = errors.New("brand name must be between 2 and 255 characters")
	ErrVoucherNotFound    = errors.New("voucher not found or inactive")
	ErrCustomerNotFound   = errors.New("customer not found")
	ErrEmailExists        = errors.New("email already exists")
	ErrInsufficientPoints = errors.New("insufficient points")
	ErrInvalidDateRange   = errors.New("valid from date must be before valid to date")
	ErrVoucherNotYetValid = errors.New("voucher is not yet valid")
	ErrVoucherExpired     = errors.New("voucher has expired")
)

// BrandService handles business logic for brands
type BrandService struct {
	brandRepo repositories.BrandRepository
}

// NewBrandService creates a new brand service instance
func NewBrandService(brandRepo repositories.BrandRepository) *BrandService {
	return &BrandService{brandRepo: brandRepo}
}

// CreateBrandInput represents the input for creating a brand
type CreateBrandInput struct {
	Name        string
	Description string
	LogoURL     string
	IsActive    bool
}

// CreateBrand creates a new brand
func (s *BrandService) CreateBrand(input CreateBrandInput) (*repositories.Brand, error) {
	// Validate name length
	if len(input.Name) < 2 || len(input.Name) > 255 {
		return nil, ErrInvalidBrandName
	}

	brand := &repositories.Brand{
		ID:          uuid.New(),
		Name:        input.Name,
		Description: input.Description,
		LogoURL:     input.LogoURL,
		IsActive:    input.IsActive,
	}

	if err := s.brandRepo.Create(brand); err != nil {
		return nil, err
	}

	return brand, nil
}

// GetBrand gets a brand by ID
func (s *BrandService) GetBrand(id uuid.UUID) (*repositories.Brand, error) {
	brand, err := s.brandRepo.GetByID(id)
	if err != nil {
		return nil, ErrBrandNotFound
	}
	return brand, nil
}

// GetAllBrands gets all brands with pagination
func (s *BrandService) GetAllBrands(page, limit int) ([]*repositories.Brand, int64, error) {
	return s.brandRepo.GetAll(page, limit)
}

// VoucherService handles business logic for vouchers
type VoucherService struct {
	voucherRepo repositories.VoucherRepository
	brandRepo   repositories.BrandRepository
}

// NewVoucherService creates a new voucher service instance
func NewVoucherService(voucherRepo repositories.VoucherRepository, brandRepo repositories.BrandRepository) *VoucherService {
	return &VoucherService{
		voucherRepo: voucherRepo,
		brandRepo:   brandRepo,
	}
}

// CreateVoucherInput represents the input for creating a voucher
type CreateVoucherInput struct {
	BrandID     uuid.UUID
	Name        string
	Description string
	CostInPoint int
	ValidFrom   time.Time
	ValidTo     time.Time
}

// CreateVoucher creates a new voucher
func (s *VoucherService) CreateVoucher(input CreateVoucherInput) (*repositories.Voucher, error) {
	// Check if brand exists
	_, err := s.brandRepo.GetByID(input.BrandID)
	if err != nil {
		return nil, ErrBrandNotFound
	}

	// Validate cost in point
	if input.CostInPoint <= 0 {
		return nil, errors.New("cost in point must be greater than 0")
	}

	// Validate date range
	if !input.ValidFrom.IsZero() && !input.ValidTo.IsZero() && input.ValidFrom.After(input.ValidTo) {
		return nil, ErrInvalidDateRange
	}

	voucher := &repositories.Voucher{
		ID:          uuid.New(),
		BrandID:     input.BrandID,
		Name:        input.Name,
		Description: input.Description,
		CostInPoint: input.CostInPoint,
		ValidFrom:   input.ValidFrom,
		ValidTo:     input.ValidTo,
		IsActive:    true,
	}

	if err := s.voucherRepo.Create(voucher); err != nil {
		return nil, err
	}

	return voucher, nil
}

// GetVoucher gets a voucher by ID
func (s *VoucherService) GetVoucher(id uuid.UUID) (*repositories.Voucher, error) {
	voucher, err := s.voucherRepo.GetByID(id)
	if err != nil {
		return nil, ErrVoucherNotFound
	}
	return voucher, nil
}

// GetAllVouchers gets all vouchers with pagination
func (s *VoucherService) GetAllVouchers(page, limit int) ([]*repositories.Voucher, int64, error) {
	return s.voucherRepo.GetAll(page, limit)
}

// GetVouchersByBrand gets all vouchers for a brand
func (s *VoucherService) GetVouchersByBrand(brandID uuid.UUID, page, limit int) ([]*repositories.Voucher, int64, error) {
	return s.voucherRepo.GetByBrandID(brandID, page, limit)
}

// CustomerService handles business logic for customers
type CustomerService struct {
	customerRepo repositories.CustomerRepository
}

// NewCustomerService creates a new customer service instance
func NewCustomerService(customerRepo repositories.CustomerRepository) *CustomerService {
	return &CustomerService{customerRepo: customerRepo}
}

// CreateCustomerInput represents the input for creating a customer
type CreateCustomerInput struct {
	Name   string
	Email  string
	Phone  string
	Points int
}

// CreateCustomer creates a new customer
func (s *CustomerService) CreateCustomer(input CreateCustomerInput) (*repositories.Customer, error) {
	// Validate name length
	if len(input.Name) < 2 || len(input.Name) > 255 {
		return nil, errors.New("customer name must be between 2 and 255 characters")
	}

	// Check if email already exists
	_, err := s.customerRepo.GetByEmail(input.Email)
	if err == nil {
		return nil, ErrEmailExists
	}

	// Set default points if negative
	if input.Points < 0 {
		input.Points = 0
	}

	customer := &repositories.Customer{
		ID:       uuid.New(),
		Name:     input.Name,
		Email:    input.Email,
		Phone:    input.Phone,
		Points:   input.Points,
		IsActive: true,
	}

	if err := s.customerRepo.Create(customer); err != nil {
		return nil, err
	}

	return customer, nil
}

// GetCustomer gets a customer by ID
func (s *CustomerService) GetCustomer(id uuid.UUID) (*repositories.Customer, error) {
	customer, err := s.customerRepo.GetByID(id)
	if err != nil {
		return nil, ErrCustomerNotFound
	}
	return customer, nil
}

// GetAllCustomers gets all customers with pagination
func (s *CustomerService) GetAllCustomers(page, limit int) ([]*repositories.Customer, int64, error) {
	return s.customerRepo.GetAll(page, limit)
}

// UpdateCustomerPoints updates customer points
func (s *CustomerService) UpdateCustomerPoints(id uuid.UUID, points int) (*repositories.Customer, error) {
	if points < 0 {
		return nil, errors.New("points cannot be negative")
	}

	customer, err := s.customerRepo.GetByID(id)
	if err != nil {
		return nil, ErrCustomerNotFound
	}

	if err := s.customerRepo.UpdatePoints(id, points); err != nil {
		return nil, err
	}

	customer.Points = points
	return customer, nil
}

// TransactionService handles business logic for transactions
type TransactionService struct {
	transactionRepo repositories.TransactionRepository
	customerRepo    repositories.CustomerRepository
	voucherRepo     repositories.VoucherRepository
}

// NewTransactionService creates a new transaction service instance
func NewTransactionService(
	transactionRepo repositories.TransactionRepository,
	customerRepo repositories.CustomerRepository,
	voucherRepo repositories.VoucherRepository,
) *TransactionService {
	return &TransactionService{
		transactionRepo: transactionRepo,
		customerRepo:    customerRepo,
		voucherRepo:     voucherRepo,
	}
}

// RedemptionItem represents a voucher item in redemption
type RedemptionItem struct {
	VoucherID uuid.UUID
	Quantity  int
}

// CreateRedemptionInput represents the input for creating a redemption
type CreateRedemptionInput struct {
	CustomerID uuid.UUID
	Items      []RedemptionItem
}

// CreateRedemption creates a new redemption transaction
func (s *TransactionService) CreateRedemption(input CreateRedemptionInput) (*repositories.Transaction, []*repositories.TransactionItem, error) {
	// Check if customer exists
	customer, err := s.customerRepo.GetByID(input.CustomerID)
	if err != nil {
		return nil, nil, ErrCustomerNotFound
	}

	// Calculate total points and validate vouchers
	totalPoints := 0
	var transactionItems []*repositories.TransactionItem

	for _, item := range input.Items {
		// Get voucher details
		voucher, err := s.voucherRepo.GetActiveByID(item.VoucherID)
		if err != nil {
			return nil, nil, ErrVoucherNotFound
		}

		// Validate voucher validity period
		now := time.Now()
		if !voucher.ValidFrom.IsZero() && now.Before(voucher.ValidFrom) {
			return nil, nil, ErrVoucherNotYetValid
		}
		if !voucher.ValidTo.IsZero() && now.After(voucher.ValidTo) {
			return nil, nil, ErrVoucherExpired
		}

		// Calculate points for this item
		itemTotalPoints := voucher.CostInPoint * item.Quantity
		totalPoints += itemTotalPoints

		// Create transaction item
		transactionItem := &repositories.TransactionItem{
			ID:            uuid.New(),
			VoucherID:     item.VoucherID,
			Quantity:      item.Quantity,
			PointsPerUnit: voucher.CostInPoint,
			TotalPoints:   itemTotalPoints,
		}
		transactionItems = append(transactionItems, transactionItem)
	}

	// Check if customer has enough points
	if customer.Points < totalPoints {
		return nil, nil, ErrInsufficientPoints
	}

	// Create transaction
	transaction := &repositories.Transaction{
		ID:          uuid.New(),
		CustomerID:  input.CustomerID,
		TotalPoints: totalPoints,
		Status:      "completed",
	}

	if err := s.transactionRepo.Create(transaction, transactionItems); err != nil {
		return nil, nil, err
	}

	// Deduct points from customer
	if err := s.customerRepo.UpdatePoints(input.CustomerID, customer.Points-totalPoints); err != nil {
		return nil, nil, err
	}

	return transaction, transactionItems, nil
}

// GetTransaction gets a transaction by ID
func (s *TransactionService) GetTransaction(id uuid.UUID) (*repositories.Transaction, error) {
	transaction, err := s.transactionRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("transaction not found")
	}
	return transaction, nil
}

// GetCustomerTransactions gets all transactions for a customer
func (s *TransactionService) GetCustomerTransactions(customerID uuid.UUID) ([]*repositories.Transaction, error) {
	return s.transactionRepo.GetByCustomerID(customerID)
}
