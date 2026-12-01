package imports

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/ratu-kriuk/api/internal/catalog"
)

type Repository struct {
	DB           *sql.DB
	ProductRepo  *catalog.ProductRepository
	CustomerRepo *catalog.CustomerRepository
}

func NewRepository(db *sql.DB, productRepo *catalog.ProductRepository, customerRepo *catalog.CustomerRepository) *Repository {
	return &Repository{
		DB:           db,
		ProductRepo:  productRepo,
		CustomerRepo: customerRepo,
	}
}

func (r *Repository) CreateJob(ctx context.Context, job *ImportJob) error {
	query := `INSERT INTO import_jobs (id, source, original_filename, status, total_rows, success_count, failed_count, duplicate_count, created_by, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(3))`

	job.ID = uuid.New().String()
	_, err := r.DB.ExecContext(ctx, query, job.ID, job.Source, job.OriginalFilename, job.Status, job.TotalRows, job.SuccessCount, job.FailedCount, job.DuplicateCount, job.CreatedBy)
	return err
}

func (r *Repository) UpdateJobStatus(ctx context.Context, jobID, status string, successCount, failedCount, duplicateCount int) error {
	query := `UPDATE import_jobs SET status = ?, success_count = ?, failed_count = ?, duplicate_count = ?, finished_at = NOW(3) WHERE id = ?`
	_, err := r.DB.ExecContext(ctx, query, status, successCount, failedCount, duplicateCount, jobID)
	return err
}

func (r *Repository) SaveRowResult(ctx context.Context, result *ImportRowResult) error {
	query := `INSERT INTO import_row_results (id, import_job_id, ` + "`row_number`" + `, external_order_number, result, message, order_id, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, NOW(3))`

	result.ID = uuid.New().String()
	_, err := r.DB.ExecContext(ctx, query, result.ID, result.ImportJobID, result.RowNumber, result.ExternalOrderNumber, result.Result, result.Message, sql.NullString{String: result.OrderID, Valid: result.OrderID != ""})
	return err
}

func (r *Repository) IsOrderNumberExists(ctx context.Context, orderNumber string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM orders WHERE order_number = ?)`
	err := r.DB.QueryRowContext(ctx, query, orderNumber).Scan(&exists)
	return exists, err
}

func (r *Repository) ProcessImportRow(ctx context.Context, jobID, source, createdBy string, rowNum int, rowData ImportRowData, existingJobOrderID string) (*ImportRowResult, error) {
	result := &ImportRowResult{
		ImportJobID:         jobID,
		RowNumber:           rowNum,
		ExternalOrderNumber: rowData.OrderNumber,
	}

	if rowData.ParseError != "" {
		result.Result = "FAILED"
		result.Message = rowData.ParseError
		return result, nil
	}

	if rowData.OrderNumber == "" {
		result.Result = "FAILED"
		result.Message = "Order number is required"
		return result, nil
	}

	if rowData.Quantity <= 0 {
		result.Result = "FAILED"
		result.Message = "Quantity must be positive"
		return result, nil
	}

	if rowData.ShippingCost < 0 {
		result.Result = "FAILED"
		result.Message = "Shipping cost cannot be negative"
		return result, nil
	}

	if existingJobOrderID == "" {
		exists, err := r.IsOrderNumberExists(ctx, rowData.OrderNumber)
		if err != nil {
			log.Printf("Import job %s row %d: failed to check order number %q: %v", jobID, rowNum, rowData.OrderNumber, err)
			result.Result = "FAILED"
			result.Message = "Database error checking order number"
			return result, nil
		}
		if exists {
			result.Result = "DUPLICATE"
			result.Message = "Order number already exists"
			return result, nil
		}
		if rowData.CustomerName == "" {
			result.Result = "FAILED"
			result.Message = "Customer name is required"
			return result, nil
		}
	}

	product, err := r.ProductRepo.GetBySKU(rowData.ProductSKU)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			result.Result = "FAILED"
			result.Message = fmt.Sprintf("Product not found: %s", rowData.ProductSKU)
			return result, nil
		}
		log.Printf("Import job %s row %d: failed to look up product SKU %q: %v", jobID, rowNum, rowData.ProductSKU, err)
		result.Result = "FAILED"
		result.Message = "Failed to look up product"
		return result, nil
	}
	if !product.IsActive {
		result.Result = "FAILED"
		result.Message = fmt.Sprintf("Product is inactive: %s", rowData.ProductSKU)
		return result, nil
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("Import job %s row %d: failed to begin transaction: %v", jobID, rowNum, err)
		result.Result = "FAILED"
		result.Message = "Database error starting transaction"
		return result, nil
	}
	defer tx.Rollback()

	subtotal := product.UnitPrice * float64(rowData.Quantity)

	// If this order_number was already created in the same import job, append a new item if SKU differs.
	if existingJobOrderID != "" {
		var itemExists bool
		if err := tx.QueryRowContext(
			ctx,
			`SELECT EXISTS(SELECT 1 FROM order_items WHERE order_id = ? AND product_id = ?)`,
			existingJobOrderID, product.ID,
		).Scan(&itemExists); err != nil {
			log.Printf("Import job %s row %d: failed to check duplicate item for order %q: %v", jobID, rowNum, rowData.OrderNumber, err)
			result.Result = "FAILED"
			result.Message = "Database error checking order item"
			return result, nil
		}
		if itemExists {
			result.Result = "DUPLICATE"
			result.Message = "Order number and product already exist in this import"
			return result, nil
		}

		itemQuery := `INSERT INTO order_items (id, order_id, product_id, product_name_snapshot, unit_price_snapshot, quantity, subtotal)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
		if _, err := tx.ExecContext(ctx, itemQuery, uuid.New().String(), existingJobOrderID, product.ID, product.Name, product.UnitPrice, rowData.Quantity, subtotal); err != nil {
			log.Printf("Import job %s row %d: failed to append order item for order %q: %v", jobID, rowNum, rowData.OrderNumber, err)
			result.Result = "FAILED"
			result.Message = "Failed to append order item"
			return result, nil
		}

		if _, err := tx.ExecContext(
			ctx,
			`UPDATE orders SET product_total = product_total + ?, grand_total = grand_total + ?, updated_by = ?, updated_at = NOW(3) WHERE id = ?`,
			subtotal, subtotal, createdBy, existingJobOrderID,
		); err != nil {
			log.Printf("Import job %s row %d: failed to update order totals for %q: %v", jobID, rowNum, rowData.OrderNumber, err)
			result.Result = "FAILED"
			result.Message = "Failed to update order totals"
			return result, nil
		}

		if err := tx.Commit(); err != nil {
			log.Printf("Import job %s row %d: failed to commit multi-item order %q: %v", jobID, rowNum, rowData.OrderNumber, err)
			result.Result = "FAILED"
			result.Message = "Failed to commit order item"
			return result, nil
		}

		result.Result = "SUCCESS"
		result.OrderID = existingJobOrderID
		return result, nil
	}

	var customerID string
	err = tx.QueryRowContext(
		ctx,
		`SELECT id FROM customers WHERE name = ? AND customer_type = 'REGULAR' AND is_active = true LIMIT 1`,
		rowData.CustomerName,
	).Scan(&customerID)
	if errors.Is(err, sql.ErrNoRows) {
		customerID = uuid.New().String()
		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO customers (id, name, phone, address, city_region_postal_code, customer_type, is_active, imported_by_job_id, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 'REGULAR', true, ?, NOW(3), NOW(3))`,
			customerID, rowData.CustomerName, rowData.CustomerPhone, rowData.CustomerAddress, "", jobID,
		)
		if err != nil {
			log.Printf("Import job %s row %d: failed to create customer %q: %v", jobID, rowNum, rowData.CustomerName, err)
			result.Result = "FAILED"
			result.Message = "Failed to create customer"
			return result, nil
		}
		result.CreatedCustomer = true
	} else if err != nil {
		log.Printf("Import job %s row %d: failed to look up customer %q: %v", jobID, rowNum, rowData.CustomerName, err)
		result.Result = "FAILED"
		result.Message = "Failed to look up customer"
		return result, nil
	}

	orderDate := rowData.OrderDate
	if orderDate.IsZero() {
		orderDate = time.Now()
	}
	if source == "" {
		source = "MARKETPLACE"
	}

	productTotal := subtotal
	grandTotal := productTotal + rowData.ShippingCost
	orderID := uuid.New().String()

	orderQuery := `INSERT INTO orders (id, order_number, source, customer_id, order_date, status, product_total, shipping_cost, grand_total, created_by, updated_by, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(3), NOW(3))`
	if _, err := tx.ExecContext(ctx, orderQuery, orderID, rowData.OrderNumber, source, customerID, orderDate, "Diproses", productTotal, rowData.ShippingCost, grandTotal, createdBy, createdBy); err != nil {
		log.Printf("Import job %s row %d: failed to create order %q: %v", jobID, rowNum, rowData.OrderNumber, err)
		result.Result = "FAILED"
		result.Message = "Failed to create order"
		return result, nil
	}

	itemQuery := `INSERT INTO order_items (id, order_id, product_id, product_name_snapshot, unit_price_snapshot, quantity, subtotal)
	VALUES (?, ?, ?, ?, ?, ?, ?)`
	if _, err := tx.ExecContext(ctx, itemQuery, uuid.New().String(), orderID, product.ID, product.Name, product.UnitPrice, rowData.Quantity, subtotal); err != nil {
		log.Printf("Import job %s row %d: failed to create order item for order %q and SKU %q: %v", jobID, rowNum, rowData.OrderNumber, rowData.ProductSKU, err)
		result.Result = "FAILED"
		result.Message = "Failed to create order item"
		return result, nil
	}

	historyQuery := `INSERT INTO order_status_history (id, order_id, old_status, new_status, changed_by, note, created_at)
	VALUES (?, ?, ?, ?, ?, ?, NOW(3))`
	if _, err := tx.ExecContext(ctx, historyQuery, uuid.New().String(), orderID, nil, "Diproses", createdBy, "Imported from "+source); err != nil {
		log.Printf("Import job %s row %d: failed to create status history for order %q: %v", jobID, rowNum, rowData.OrderNumber, err)
		result.Result = "FAILED"
		result.Message = "Failed to create order status history"
		return result, nil
	}

	if err := tx.Commit(); err != nil {
		log.Printf("Import job %s row %d: failed to commit order %q: %v", jobID, rowNum, rowData.OrderNumber, err)
		result.Result = "FAILED"
		result.Message = "Failed to commit order"
		return result, nil
	}

	result.Result = "SUCCESS"
	result.OrderID = orderID
	return result, nil
}

func (r *Repository) ArchiveImportedCustomers(ctx context.Context, jobID string) (int64, error) {
	return r.CustomerRepo.ArchiveImportedByJob(jobID)
}

func (r *Repository) GetJobByID(ctx context.Context, jobID string) (*ImportJob, error) {
	query := `SELECT id, source, original_filename, status, total_rows, success_count, failed_count, duplicate_count, created_by, created_at, finished_at
	FROM import_jobs WHERE id = ?`
	var job ImportJob
	var origFilename sql.NullString
	var finishedAt sql.NullTime
	err := r.DB.QueryRowContext(ctx, query, jobID).Scan(
		&job.ID, &job.Source, &origFilename, &job.Status,
		&job.TotalRows, &job.SuccessCount, &job.FailedCount, &job.DuplicateCount,
		&job.CreatedBy, &job.CreatedAt, &finishedAt,
	)
	if err != nil {
		return nil, err
	}
	job.OriginalFilename = origFilename.String
	if finishedAt.Valid {
		t := finishedAt.Time
		job.FinishedAt = &t
	}
	return &job, nil
}

func (r *Repository) GetJobResults(ctx context.Context, jobID string, limit, offset int) ([]ImportRowResult, int, error) {
	var total int
	if err := r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM import_row_results WHERE import_job_id = ?`, jobID).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT id, import_job_id, ` + "`row_number`" + `, external_order_number, result, message, order_id, created_at
	FROM import_row_results WHERE import_job_id = ? ORDER BY ` + "`row_number`" + ` ASC LIMIT ? OFFSET ?`
	rows, err := r.DB.QueryContext(ctx, query, jobID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	results := make([]ImportRowResult, 0)
	for rows.Next() {
		var item ImportRowResult
		var extOrder, msg, orderID sql.NullString
		if err := rows.Scan(&item.ID, &item.ImportJobID, &item.RowNumber, &extOrder, &item.Result, &msg, &orderID, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		item.ExternalOrderNumber = extOrder.String
		item.Message = msg.String
		item.OrderID = orderID.String
		results = append(results, item)
	}
	return results, total, rows.Err()
}
