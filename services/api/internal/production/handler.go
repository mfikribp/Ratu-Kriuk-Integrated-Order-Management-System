package production

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ratu-kriuk/api/internal/auth"
)

type Handler struct {
	Repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{Repo: repo}
}

func (h *Handler) CreateBatch(c *gin.Context) {
	var req CreateProductionBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userClaims, _ := c.Get("user")
	claims := userClaims.(*auth.Claims)

	product, err := h.Repo.ProductRepo.GetByID(req.ProductID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify product"})
		return
	}
	if !product.IsActive {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Product is inactive"})
		return
	}

	batch := &ProductionBatch{
		ProductID:      req.ProductID,
		Quantity:       req.Quantity,
		ProductionDate: req.ProductionDate,
		BatchCode:      req.BatchCode,
		Notes:          req.Notes,
		RecordedBy:     claims.UserID,
	}

	if err := h.Repo.Create(context.Background(), batch); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create production batch"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": batch})
}

func (h *Handler) GetBatches(c *gin.Context) {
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

	batches, total, err := h.Repo.GetAll(c.Request.Context(), limit, offset)
	if err != nil {
		log.Printf("Failed to fetch production batches: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch batches"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       batches,
		"pagination": gin.H{"total": total, "limit": limit, "offset": offset},
	})
}

func (h *Handler) GetBatch(c *gin.Context) {
	id := c.Param("id")

	batch, err := h.Repo.GetByID(context.Background(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Batch not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": batch})
}
