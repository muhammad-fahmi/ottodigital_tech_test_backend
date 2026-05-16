package handlers

import (
	"net/http"
	"strconv"

	"my-backend-app/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Handler contains all service dependencies
type Handler struct {
	BrandService      *services.BrandService
	VoucherService    *services.VoucherService
	CustomerService   *services.CustomerService
	TransactionService *services.TransactionService
}

// NewHandler creates a new handler instance with all services
func NewHandler(
	brandService *services.BrandService,
	voucherService *services.VoucherService,
	customerService *services.CustomerService,
	transactionService *services.TransactionService,
) *Handler {
	return &Handler{
		BrandService:       brandService,
		VoucherService:     voucherService,
		CustomerService:    customerService,
		TransactionService: transactionService,
	}
}

// CreateBrandRequest represents the request body for creating a brand
type CreateBrandRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	LogoURL     string `json:"logo_url"`
	IsActive    bool   `json:"is_active"`
}

// CreateBrand creates a new brand
func (h *Handler) CreateBrand(c *gin.Context) {
	var req CreateBrandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := services.CreateBrandInput{
		Name:        req.Name,
		Description: req.Description,
		LogoURL:     req.LogoURL,
		IsActive:    req.IsActive,
	}

	brand, err := h.BrandService.CreateBrand(input)
	if err != nil {
		if err == services.ErrInvalidBrandName {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create brand"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Brand created successfully",
		"data":    brand,
	})
}

// GetBrand gets a single brand by ID
func (h *Handler) GetBrand(c *gin.Context) {
	id := c.Param("id")
	brandID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid brand ID"})
		return
	}

	brand, err := h.BrandService.GetBrand(brandID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Brand not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": brand})
}

// GetBrands gets all brands with pagination
func (h *Handler) GetBrands(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	brands, total, err := h.BrandService.GetAllBrands(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch brands"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": brands,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}
