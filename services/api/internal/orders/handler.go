package orders

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ratu-kriuk/api/internal/auth"
	"github.com/ratu-kriuk/api/internal/catalog"
)

type Handler struct {
	Repo         *Repository
	ProductRepo  *catalog.ProductRepository
	CustomerRepo *catalog.CustomerRepository
}

func NewHandler(repo *Repository, productRepo *catalog.ProductRepository, customerRepo *catalog.CustomerRepository) *Handler {
	return &Handler{
		Repo:         repo,
		ProductRepo:  productRepo,
		CustomerRepo: customerRepo,
	}
}

func (h *Handler) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userClaims, _ := c.Get("user")
	claims := userClaims.(*auth.Claims)

	customer, err := h.CustomerRepo.GetByID(req.CustomerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("Customer %s not found", req.CustomerID)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify customer"})
		return
	}
	if !customer.IsActive {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Customer is inactive"})
		return
	}

	var productTotal float64
	var orderItems []OrderItem
	seenProducts := make(map[string]bool, len(req.Items))

	for _, itemReq := range req.Items {
		if seenProducts[itemReq.ProductID] {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Duplicate product %s in order items", itemReq.ProductID)})
			return
		}
		seenProducts[itemReq.ProductID] = true

		product, err := h.ProductRepo.GetByID(itemReq.ProductID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("Product %s not found", itemReq.ProductID)})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify product"})
			return
		}
		if !product.IsActive {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Product %s is inactive", product.Name)})
			return
		}

		subtotal := product.UnitPrice * float64(itemReq.Quantity)
		productTotal += subtotal

		orderItems = append(orderItems, OrderItem{
			ProductID:           product.ID,
			ProductNameSnapshot: product.Name,
			UnitPriceSnapshot:   product.UnitPrice,
			Quantity:            itemReq.Quantity,
			Subtotal:            subtotal,
		})
	}

	order := &Order{
		Source:       "MANUAL",
		CustomerID:   req.CustomerID,
		OrderDate:    req.OrderDate,
		Status:       "Diproses",
		ProductTotal: productTotal,
		ShippingCost: req.ShippingCost,
		GrandTotal:   productTotal + req.ShippingCost,
		Notes:        req.Notes,
		CreatedBy:    claims.UserID,
		UpdatedBy:    claims.UserID,
	}

	if err := h.Repo.Create(context.Background(), order, orderItems); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": order})
}

func (h *Handler) GetOrders(c *gin.Context) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if err != nil || limit < 1 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be between 1 and 100"})
		return
	}
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "offset must be zero or greater"})
		return
	}

	orders, total, err := h.Repo.GetAll(context.Background(), limit, offset, c.Query("search"), c.Query("status"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch orders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       orders,
		"pagination": gin.H{"total": total, "limit": limit, "offset": offset},
	})
}

func (h *Handler) GetOrderSummary(c *gin.Context) {
	counts, total, err := h.Repo.GetStatusCounts(context.Background())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch order summary"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"total": total, "statuses": counts})
}

func (h *Handler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	order, items, err := h.Repo.GetByID(context.Background(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  order,
		"items": items,
	})
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	var req UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userClaims, _ := c.Get("user")
	claims := userClaims.(*auth.Claims)

	order, _, err := h.Repo.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch order"})
		return
	}

	if !IsValidStatus(req.NewStatus) {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid status: %s", req.NewStatus)})
		return
	}
	if order.Status == req.NewStatus {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Order is already in %s status", order.Status)})
		return
	}
	if !CanTransition(order.Status, req.NewStatus) {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Cannot transition order from %s to %s", order.Status, req.NewStatus)})
		return
	}

	if err := h.Repo.UpdateStatus(c.Request.Context(), id, order.Status, req.NewStatus, claims.UserID, req.Note); err != nil {
		if errors.Is(err, ErrOrderStatusConflict) {
			c.JSON(http.StatusConflict, gin.H{"error": "Order status changed concurrently, please retry"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update status: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Status updated successfully"})
}
