package imports

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ratu-kriuk/api/internal/auth"
)

type Handler struct {
	Repo   *Repository
	Parser *CSVParser
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{
		Repo:   repo,
		Parser: NewCSVParser(),
	}
}

func (h *Handler) Upload(c *gin.Context) {
	userClaims, _ := c.Get("user")
	claims := userClaims.(*auth.Claims)

	source := c.PostForm("source")
	if source == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "source is required"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	if file.Size > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file size exceeds 10MB"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
		return
	}
	defer src.Close()

	fileData, err := io.ReadAll(src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read file"})
		return
	}

	rows, err := h.Parser.Parse(fileData)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(rows) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file contains no data rows"})
		return
	}

	job := &ImportJob{
		Source:           source,
		OriginalFilename: file.Filename,
		Status:           "PROCESSING",
		TotalRows:        len(rows),
		CreatedBy:        claims.UserID,
	}

	if err := h.Repo.CreateJob(context.Background(), job); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create import job"})
		return
	}

	successCount := 0
	failedCount := 0
	duplicateCount := 0
	newCustomerCount := 0
	createdOrdersInJob := make(map[string]string)

	for idx, rowData := range rows {
		existingJobOrderID := createdOrdersInJob[rowData.OrderNumber]
		result, err := h.Repo.ProcessImportRow(c.Request.Context(), job.ID, source, claims.UserID, idx+2, rowData, existingJobOrderID)
		if err != nil {
			if result == nil {
				result = &ImportRowResult{
					ImportJobID:         job.ID,
					RowNumber:           idx + 2,
					ExternalOrderNumber: rowData.OrderNumber,
				}
			}
			result.Result = "FAILED"
			result.Message = "Processing error: " + err.Error()
		}
		if result.Result == "SUCCESS" && result.OrderID != "" && rowData.OrderNumber != "" {
			createdOrdersInJob[rowData.OrderNumber] = result.OrderID
		}
		if result.CreatedCustomer {
			newCustomerCount++
		}

		if err := h.Repo.SaveRowResult(context.Background(), result); err != nil {
			log.Printf("Failed to save import result for row %d: %v", idx+2, err)
		}

		switch result.Result {
		case "SUCCESS":
			successCount++
		case "DUPLICATE":
			duplicateCount++
			log.Printf("Import row %d (%q) skipped: %s", idx+2, rowData.OrderNumber, result.Message)
		case "FAILED":
			failedCount++
			log.Printf("Import row %d (%q) failed: %s", idx+2, rowData.OrderNumber, result.Message)
		}
	}

	if err := h.Repo.UpdateJobStatus(context.Background(), job.ID, "COMPLETED", successCount, failedCount, duplicateCount); err != nil {
		log.Printf("Failed to update import job %s status: %v", job.ID, err)
	}

	c.JSON(http.StatusOK, ImportResponse{
		JobID:            job.ID,
		TotalRows:        len(rows),
		SuccessCount:     successCount,
		FailedCount:      failedCount,
		DuplicateCount:   duplicateCount,
		NewCustomerCount: newCustomerCount,
		Message:          fmt.Sprintf("Import completed: %d success, %d failed, %d duplicate", successCount, failedCount, duplicateCount),
	})
}

func (h *Handler) ArchiveImportedCustomers(c *gin.Context) {
	jobID := c.Param("id")
	archivedCount, err := h.Repo.ArchiveImportedCustomers(c.Request.Context(), jobID)
	if err != nil {
		log.Printf("Failed to archive customers for import job %s: %v", jobID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to archive imported customers"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"archived_count": archivedCount})
}

func (h *Handler) GetJobStatus(c *gin.Context) {
	jobID := c.Param("id")
	job, err := h.Repo.GetJobByID(c.Request.Context(), jobID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Import job not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch import job"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": job})
}

func (h *Handler) GetJobResults(c *gin.Context) {
	jobID := c.Param("id")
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

	if _, err := h.Repo.GetJobByID(c.Request.Context(), jobID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Import job not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch import job"})
		return
	}

	rows, total, err := h.Repo.GetJobResults(c.Request.Context(), jobID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch import job rows"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       rows,
		"pagination": gin.H{"total": total, "limit": limit, "offset": offset},
	})
}
