package handler

import (
	"net/http"

	"gin-project/internal/core/services"
	"gin-project/pkg/response"

	"github.com/gin-gonic/gin"
)

type SalesHandler struct {
	service *services.SalesService
}

func NewSalesHandler(service *services.SalesService) *SalesHandler {
	return &SalesHandler{service: service}
}

type CreateSaleRequest struct {
	Product string  `json:"product" binding:"required"`
	Amount  float64 `json:"amount" binding:"required"`
}

func (h *SalesHandler) CreateSale(c *gin.Context) {
	var req CreateSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get(ContextUserIDKey)
	if !exists {
		response.Error(c, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	sale, err := h.service.CreateSale(req.Product, req.Amount, userID.(uint))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create sale")
		return
	}

	response.Created(c, sale, "Sale created successfully")
}

func (h *SalesHandler) GetAllSales(c *gin.Context) {
	sales, err := h.service.GetAllSales()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to fetch sales")
		return
	}
	response.Success(c, sales, "Sales fetched successfully")
}
