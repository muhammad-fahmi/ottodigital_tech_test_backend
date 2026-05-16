package handlers

import (
	"net/http"
	"strconv"
	"time"

	"my-backend-app/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateVoucherRequest represents the request body for creating a voucher
type CreateVoucherRequest struct {
	BrandID     string    `json:"brand_id" binding:"required"`
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description"`
	CostInPoint int       `json:"cost_in_point" binding:"required,min=1"`
	ValidFrom   time.Time `json:"valid_from"`
	ValidTo     time.Time `json:"valid_to"`
}

// CreateVoucher creates a new voucher
func (h *Handler) CreateVoucher(c *gin.Context) {
	var req CreateVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse brand ID
	brandID, err := uuid.Parse(req.BrandID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid brand ID"})
		return
	}

	input := services.CreateVoucherInput{
		BrandID:     brandID,
		Name:        req.Name,
		Description: req.Description,
		CostInPoint: req.CostInPoint,
		ValidFrom:   req.ValidFrom,
		ValidTo:     req.ValidTo,
	}

	voucher, err := h.VoucherService.CreateVoucher(input)
	if err != nil {
		if err == services.ErrBrandNotFound || err.Error() == "cost in point must be greater than 0" || err == services.ErrInvalidDateRange {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create voucher"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Voucher created successfully",
		"data":    voucher,
	})
}

// GetVoucher gets a single voucher by ID
func (h *Handler) GetVoucher(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Voucher ID is required"})
		return
	}

	voucherID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid voucher ID"})
		return
	}

	voucher, err := h.VoucherService.GetVoucher(voucherID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Voucher not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": voucher})
}

// GetVouchersByBrand gets all vouchers for a specific brand
func (h *Handler) GetVouchersByBrand(c *gin.Context) {
	brandID := c.Query("id")
	if brandID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Brand ID is required"})
		return
	}

	parsedBrandID, err := uuid.Parse(brandID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid brand ID"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	vouchers, total, err := h.VoucherService.GetVouchersByBrand(parsedBrandID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch vouchers"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": vouchers,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// GetVouchers gets all vouchers with pagination
func (h *Handler) GetVouchers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	vouchers, total, err := h.VoucherService.GetAllVouchers(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch vouchers"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": vouchers,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}
