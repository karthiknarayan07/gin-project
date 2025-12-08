package handler

import (
	"net/http"

	"gin-project/internal/core/services"
	"gin-project/pkg/response"

	"github.com/gin-gonic/gin"
)

type PurchaseHandler struct {
	service *services.PurchaseService
}

func NewPurchaseHandler(service *services.PurchaseService) *PurchaseHandler {
	return &PurchaseHandler{service: service}
}

type CreatePurchaseRequest struct {
	Vendor string  `json:"vendor" binding:"required"`
	Amount float64 `json:"amount" binding:"required"`
}

func (h *PurchaseHandler) CreatePurchase(c *gin.Context) {
	var req CreatePurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get(ContextUserIDKey)
	if !exists {
		response.Error(c, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	purchase, err := h.service.CreatePurchase(req.Vendor, req.Amount, userID.(uint))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create purchase")
		return
	}

	response.Created(c, purchase, "Purchase created successfully")
}

func (h *PurchaseHandler) GetAllPurchases(c *gin.Context) {
	purchases, err := h.service.GetAllPurchases()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to fetch purchases")
		return
	}
	response.Success(c, purchases, "Purchases fetched successfully")
}
