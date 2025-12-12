package handler

import (
	_ "github.com/SurovIvan/drustore_project/docs"
	"github.com/SurovIvan/drustore_project/internal/service"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handler struct {
	AuthHandler           *AuthHandler
	ProductHandler        *ProductHandler
	OrderHandler          *OrderHandler
	AuthMiddleware        *AuthMiddleware
	PharmacyReviewHandler *PharmacyReviewHandler
	StockHandler          *StockHandler
	PrescriptionHandler   *PrescriptionHandler
	ImportHandler         *ImportHandler
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{
		AuthHandler:           NewAuthHandler(service.AuthService),
		ProductHandler:        NewProductHandler(service.ProductService),
		OrderHandler:          NewOrderHandler(service.OrderService),
		AuthMiddleware:        NewAuthMiddleware(),
		PharmacyReviewHandler: NewPharmacyReviewHandler(service.PharmacyReviewService),
		StockHandler:          NewStockHandler(service.StockService),
		PrescriptionHandler:   NewPrescriptionHandler(service.PrescriptionService),
		ImportHandler:         NewImportHandler(service.ImportService),
	}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api")

	auth := api.Group("/auth")
	auth.POST("/register", h.AuthHandler.Register)
	auth.POST("/login", h.AuthHandler.Login)

	customer := api.Group("/customer")
	customer.GET("/products", h.ProductHandler.Search)
	customer.GET("/pharmacies/:pharmacy_id/reviews", h.PharmacyReviewHandler.GetPharmacyReviews)

	customerAuth := api.Group("/customer")
	customerAuth.Use(h.AuthMiddleware.RequireAuth())
	customerAuth.POST("/orders", h.OrderHandler.CreateOrder)
	customerAuth.POST("/pharmacies/:pharmacy_id/reviews", h.PharmacyReviewHandler.CreatePharmacyReview)
	customerAuth.POST("/prescriptions", h.PrescriptionHandler.CreatePrescription)
	customerAuth.GET("/prescriptions", h.PrescriptionHandler.GetUserPrescriptions)

	operator := api.Group("/operator")
	operator.Use(h.AuthMiddleware.RequireAuth())
	operator.GET("/orders", h.OrderHandler.GetPharmacyOrders)
	operator.POST("/orders/confirm", h.OrderHandler.ConfirmOrder)
	operator.POST("/orders/complete", h.OrderHandler.CompleteOrder)

	operator.GET("/stock", h.StockHandler.GetOperatorStock)
	operator.POST("/stock", h.StockHandler.CreateOperatorStock)
	operator.PATCH("/stock/:id", h.StockHandler.UpdateOperatorStock)
	operator.POST("/import/products", h.ImportHandler.ImportProducts)

	return router
}
