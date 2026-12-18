package routes

import (
	"github.com/gin-gonic/gin"
	handlers "github.com/invon/inventory/handler"
	"github.com/invon/inventory/middleware"
)

func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	userHandler := handlers.RegisterUserHandler()
	users := api.Group("/users")
	users.POST("/register", middlewares.Authenticate(), middleware.RequireRole("ADMIN"), userHandler.CreateUser)
	users.POST("/login", userHandler.LoginUser)
	users.POST("/refresh-token", middleware.RefreshAuthenticate(), userHandler.RefreshToken)
	users.GET("/whoami", middlewares.Authenticate(), userHandler.WhoAmI)
	users.POST("/change-password", middleware.Authenticate(), userHandler.ChangePassword)
	users.GET("", middlewares.Authenticate(), middlewares.RequireRole("ADMIN"), userHandler.ListUsers)

	catalogHandler := handler.RegisterCatalogHandler()
	categories := api.Group("/categories")
	categories.Use(middleware.Authenticate())
	categories.POST("", middleware.RequireRole("ADMIN", "EMPLOYEE"), catalogHandler.CreateCategory)
	categories.GET("", catalogHandler.ListCategories)
	categories.GET("/:id", catalogHandler.GetCategory)
	categories.PUT("/:id", middleware.RequireRole("ADMIN", "EMPLOYEE"), catalogHandler.UpdateCategory)
	categories.DELETE("/:id", middleware.RequireRole("ADMIN"), catalogHandler.DeleteCategory)

	brands := api.Group("/brands")
	brands.Use(middlewares.Authenticate())
	brands.POST("", middlewares.RequireRole("ADMIN", "EMPLOYEE"), catalogHandler.CreateBrand)
	brands.GET("", catalogHandler.ListBrands)
	brands.GET("/:id", catalogHandler.GetBrand)
	brands.PUT("/:id", middlewares.RequireRole("ADMIN", "EMPLOYEE"), catalogHandler.UpdateBrand)
	brands.DELETE("/:id", middlewares.RequireRole("ADMIN"), catalogHandler.DeleteBrand)

	products := api.Group("/products")
	products.Use(middlewares.Authenticate())
	products.POST("", middlewares.RequireRole("ADMIN", "EMPLOYEE"), catalogHandler.CreateProduct)
	products.GET("", catalogHandler.ListProducts)
	products.GET("/:id", catalogHandler.GetProduct)
	products.PUT("/:id", middlewares.RequireRole("ADMIN", "EMPLOYEE"), catalogHandler.UpdateProduct)
	products.DELETE("/:id", middlewares.RequireRole("ADMIN"), catalogHandler.DeleteProduct)

	inventoryHandler := handler.RegisterInventoryHandler()
	warehouses := api.Group("/warehouses")
	warehouses.Use(middlewares.Authenticate())
	warehouses.POST("", middleware.RequireRole("ADMIN", "EMPLOYEE"), inventoryHandler.CreateWarehouse)
	warehouses.GET("", inventoryHandler.ListWarehouses)
	warehouses.GET("/:id", inventoryHandler.GetWarehouse)
	warehouses.PUT("/:id", middleware.RequireRole("ADMIN", "EMPLOYEE"), inventoryHandler.UpdateWarehouse)
	warehouses.DELETE("/:id", middleware.RequireRole("ADMIN"), inventoryHandler.DeleteWarehouse)

	inventory := api.Group("/inventory")
	inventory.Use(middlewares.Authenticate())
	inventory.POST("/adjust", middlewares.RequireRole("ADMIN", "EMPLOYEE"), inventoryHandler.AdjustStock)
	inventory.POST("/stock-in", middlewares.RequireRole("ADMIN", "EMPLOYEE"), inventoryHandler.StockIn)
	inventory.POST("/stock-out", middlewares.RequireRole("ADMIN", "EMPLOYEE"), inventoryHandler.StockOut)
	inventory.POST("/transfers", middlewares.RequireRole("ADMIN", "EMPLOYEE"), inventoryHandler.TransferStock)
	inventory.GET("/movements", inventoryHandler.ListMovements)

	partnerHandler := handlers.RegisterPartnerHandler()
	suppliers := api.Group("/suppliers")
	suppliers.Use(middlewares.Authenticate())
	suppliers.POST("", middlewares.RequireRole("ADMIN", "EMPLOYEE"), partnerHandler.CreateSupplier)
	suppliers.GET("", partnerHandler.ListSuppliers)
	suppliers.GET("/:id", partnerHandler.GetSupplier)
	suppliers.PUT("/:id", middlewares.RequireRole("ADMIN", "EMPLOYEE"), partnerHandler.UpdateSupplier)
	suppliers.DELETE("/:id", middlewares.RequireRole("ADMIN"), partnerHandler.DeleteSupplier)

	customers := api.Group("/customers")
	customers.Use(middlewares.Authenticate())
	customers.POST("", middlewares.RequireRole("ADMIN", "EMPLOYEE"), partnerHandler.CreateCustomer)
	customers.GET("", partnerHandler.ListCustomers)
	customers.GET("/:id", partnerHandler.GetCustomer)
	customers.PUT("/:id", middlewares.RequireRole("ADMIN", "EMPLOYEE"), partnerHandler.UpdateCustomer)
	customers.DELETE("/:id", middlewares.RequireRole("ADMIN"), partnerHandler.DeleteCustomer)

	transactionHandler := handlers.RegisterTransactionHandler()
	purchases := api.Group("/purchases")
	purchases.Use(middlewares.Authenticate())
	purchases.POST("", middlewares.RequireRole("ADMIN", "EMPLOYEE"), transactionHandler.CreatePurchase)
	purchases.GET("", transactionHandler.ListPurchases)
	purchases.GET("/:id", transactionHandler.GetPurchase)
	purchases.POST("/:id/receive", middlewares .RequireRole("ADMIN", "EMPLOYEE"), transactionHandler.ReceivePurchase)
	purchases.POST("/:id/cancel", middlewares.RequireRole("ADMIN"), transactionHandler.CancelPurchase)

	sales := api.Group("/sales")
	sales.Use(middlewares.Authenticate())
	sales.POST("", middlewares.RequireRole("ADMIN", "EMPLOYEE"), transactionHandler.CreateSale)
	sales.GET("", transactionHandler.ListSales)
	sales.GET("/:id", transactionHandler.GetSale)
	sales.POST("/:id/fulfill", middlewares.RequireRole("ADMIN", "EMPLOYEE"), transactionHandler.FulfillSale)
	sales.POST("/:id/cancel", middlewares.RequireRole("ADMIN"), transactionHandler.CancelSale)

	payments := api.Group("/payments")
	payments.Use(middlewares.Authenticate())
	payments.POST("", middlewares.RequireRole("ADMIN", "EMPLOYEE"), transactionHandler.RecordPayment)

	dashboardHandler := handlers.RegisterDashboardHandler()
	dashboard := api.Group("/dashboard")
	dashboard.Use(middlewares.Authenticate())
	dashboard.GET("/summary", dashboardHandler.Summary)
	dashboard.GET("/lists", dashboardHandler.Lists)
}
