package handlers

import (
	"net/http"

	"my-backend-app/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RedemptionItem represents a voucher item in redemption request
type RedemptionItem struct {
	VoucherID string `json:"voucher_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

// RedemptionRequest represents the request body for redemption
type RedemptionRequest struct {
	CustomerID string           `json:"customer_id" binding:"required"`
	Items      []RedemptionItem `json:"items" binding:"required,min=1"`
}

// CreateRedemption creates a new redemption transaction
func (h *Handler) CreateRedemption(c *gin.Context) {
	var req RedemptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse customer ID
	customerID, err := uuid.Parse(req.CustomerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	// Parse items
	items := make([]services.RedemptionItem, len(req.Items))
	for i, item := range req.Items {
		voucherID, err := uuid.Parse(item.VoucherID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid voucher ID"})
			return
		}
		items[i] = services.RedemptionItem{
			VoucherID: voucherID,
			Quantity:  item.Quantity,
		}
	}

	input := services.CreateRedemptionInput{
		CustomerID: customerID,
		Items:      items,
	}

	transaction, _, err := h.TransactionService.CreateRedemption(input)
	if err != nil {
		switch err {
		case services.ErrCustomerNotFound:
			c.JSON(http.StatusBadRequest, gin.H{"error": "Customer not found"})
		case services.ErrVoucherNotFound:
			c.JSON(http.StatusBadRequest, gin.H{"error": "Voucher not found or inactive"})
		case services.ErrVoucherNotYetValid:
			c.JSON(http.StatusBadRequest, gin.H{"error": "Voucher is not yet valid"})
		case services.ErrVoucherExpired:
			c.JSON(http.StatusBadRequest, gin.H{"error": "Voucher has expired"})
		case services.ErrInsufficientPoints:
			c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient points"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create transaction"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Redemption successful",
		"data":    transaction,
	})
}

// GetTransactionDetail gets transaction details by transaction ID
func (h *Handler) GetTransactionDetail(c *gin.Context) {
	transactionID := c.Query("transactionId")
	if transactionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Transaction ID is required"})
		return
	}

	parsedTransactionID, err := uuid.Parse(transactionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction ID"})
		return
	}

	transaction, err := h.TransactionService.GetTransaction(parsedTransactionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": transaction})
}

// GetCustomerTransactions gets all transactions for a customer
func (h *Handler) GetCustomerTransactions(c *gin.Context) {
	customerID := c.Query("customerId")
	if customerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Customer ID is required"})
		return
	}

	parsedCustomerID, err := uuid.Parse(customerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	transactions, err := h.TransactionService.GetCustomerTransactions(parsedCustomerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch transactions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": transactions})
}
