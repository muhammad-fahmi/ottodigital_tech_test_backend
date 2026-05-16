package routes

import (
	"my-backend-app/handlers"
	"my-backend-app/repositories"
	"my-backend-app/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes configures all API routes
func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	// Initialize repositories
	brandRepo := repositories.NewBrandRepository(db)
	voucherRepo := repositories.NewVoucherRepository(db)
	customerRepo := repositories.NewCustomerRepository(db)
	transactionRepo := repositories.NewTransactionRepository(db)

	// Initialize services
	brandService := services.NewBrandService(brandRepo)
	voucherService := services.NewVoucherService(voucherRepo, brandRepo)
	customerService := services.NewCustomerService(customerRepo)
	transactionService := services.NewTransactionService(transactionRepo, customerRepo, voucherRepo)

	// Initialize handlers
	handler := handlers.NewHandler(brandService, voucherService, customerService, transactionService)

	// API v1 group
	v1 := r.Group("/api/v1")
	{
		// Brand routes
		brands := v1.Group("/brand")
		{
			brands.POST("", handler.CreateBrand)
			brands.GET("", handler.GetBrands)
			brands.GET("/:id", handler.GetBrand)
		}

		// Voucher routes
		vouchers := v1.Group("/voucher")
		{
			vouchers.POST("", handler.CreateVoucher)
			vouchers.GET("", handler.GetVoucher)
			vouchers.GET("/brand", handler.GetVouchersByBrand)
			vouchers.GET("/all", handler.GetVouchers)
		}

		// Customer routes
		customers := v1.Group("/customer")
		{
			customers.POST("", handler.CreateCustomer)
			customers.GET("", handler.GetCustomers)
			customers.GET("/:id", handler.GetCustomer)
			customers.PUT("/:id/points", handler.UpdateCustomerPoints)
		}

		// Transaction routes
		transactions := v1.Group("/transaction")
		{
			transactions.POST("/redemption", handler.CreateRedemption)
			transactions.GET("/redemption", handler.GetTransactionDetail)
			transactions.GET("/customer", handler.GetCustomerTransactions)
		}
	}

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Voucher System API is running",
		})
	})
}
