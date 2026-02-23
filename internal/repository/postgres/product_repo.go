package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"ebay-product-catalog-api/internal/models"

	"github.com/google/uuid"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, product *models.Product) error {
	query := `INSERT INTO products (user_id, category_id, title, description, price, currency, condition, quantity, image_url, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at`
	return r.db.QueryRowContext(ctx, query,
		product.UserID, product.CategoryID, product.Title, product.Description,
		product.Price, product.Currency, product.Condition, product.Quantity,
		product.ImageURL, product.Status,
	).Scan(&product.ID, &product.CreatedAt, &product.UpdatedAt)
}

func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	query := `SELECT id, user_id, category_id, title, description, price, currency, condition, quantity, image_url, status, views, created_at, updated_at
		FROM products WHERE id = $1`
	p := &models.Product{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.UserID, &p.CategoryID, &p.Title, &p.Description,
		&p.Price, &p.Currency, &p.Condition, &p.Quantity, &p.ImageURL,
		&p.Status, &p.Views, &p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

func (r *ProductRepository) List(ctx context.Context, params models.ProductListParams) ([]*models.Product, int, error) {
	offset := (params.Page - 1) * params.Limit
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 || params.Limit > 100 {
		params.Limit = 20
	}
	sortCol := "created_at"
	if params.Sort != "" {
		switch params.Sort {
		case "price", "title", "created_at", "views":
			sortCol = params.Sort
		}
	}
	order := "DESC"
	if params.Order == "asc" {
		order = "ASC"
	}

	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if params.Category != "" {
		where += " AND category_id::text = $" + fmt.Sprint(argIdx)
		args = append(args, params.Category)
		argIdx++
	}
	if params.Status != "" {
		where += " AND status = $" + fmt.Sprint(argIdx)
		args = append(args, params.Status)
		argIdx++
	}

	countQuery := "SELECT COUNT(*) FROM products " + where
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	args = append(args, params.Limit, offset)
	listQuery := `SELECT id, user_id, category_id, title, description, price, currency, condition, quantity, image_url, status, views, created_at, updated_at
		FROM products ` + where + ` ORDER BY ` + sortCol + ` ` + order + ` LIMIT $` + fmt.Sprint(argIdx) + ` OFFSET $` + fmt.Sprint(argIdx+1)

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		p := &models.Product{}
		err := rows.Scan(
			&p.ID, &p.UserID, &p.CategoryID, &p.Title, &p.Description,
			&p.Price, &p.Currency, &p.Condition, &p.Quantity, &p.ImageURL,
			&p.Status, &p.Views, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}
	return products, total, nil
}

func (r *ProductRepository) Update(ctx context.Context, product *models.Product) error {
	query := `UPDATE products SET title=$2, description=$3, price=$4, currency=$5, condition=$6, quantity=$7, image_url=$8, status=$9, category_id=$10, updated_at=NOW()
		WHERE id=$1 RETURNING updated_at`
	return r.db.QueryRowContext(ctx, query,
		product.ID, product.Title, product.Description, product.Price,
		product.Currency, product.Condition, product.Quantity, product.ImageURL,
		product.Status, product.CategoryID,
	).Scan(&product.UpdatedAt)
}

func (r *ProductRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM products WHERE id = $1", id)
	return err
}

func (r *ProductRepository) IncrementViews(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, "UPDATE products SET views = views + 1 WHERE id = $1", id)
	return err
}

func (r *ProductRepository) Search(ctx context.Context, params models.SearchParams) ([]*models.Product, int, error) {
	offset := (params.Page - 1) * params.Limit
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 || params.Limit > 100 {
		params.Limit = 20
	}
	sortCol := "created_at"
	if params.Sort != "" {
		switch params.Sort {
		case "price", "title", "created_at", "views":
			sortCol = params.Sort
		}
	}
	order := "DESC"
	if params.Order == "asc" {
		order = "ASC"
	}

	where := "WHERE status = 'active'"
	args := []interface{}{}
	argIdx := 1

	if params.Query != "" {
		where += " AND (title ILIKE $" + fmt.Sprint(argIdx) + " OR description ILIKE $" + fmt.Sprint(argIdx) + ")"
		args = append(args, "%"+params.Query+"%")
		argIdx++
	}
	if params.Category != "" {
		where += " AND category_id::text = $" + fmt.Sprint(argIdx)
		args = append(args, params.Category)
		argIdx++
	}
	if params.PriceMin != nil {
		where += " AND price >= $" + fmt.Sprint(argIdx)
		args = append(args, *params.PriceMin)
		argIdx++
	}
	if params.PriceMax != nil {
		where += " AND price <= $" + fmt.Sprint(argIdx)
		args = append(args, *params.PriceMax)
		argIdx++
	}

	countQuery := "SELECT COUNT(*) FROM products " + where
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	args = append(args, params.Limit, offset)
	listQuery := `SELECT id, user_id, category_id, title, description, price, currency, condition, quantity, image_url, status, views, created_at, updated_at
		FROM products ` + where + ` ORDER BY ` + sortCol + ` ` + order + ` LIMIT $` + fmt.Sprint(argIdx) + ` OFFSET $` + fmt.Sprint(argIdx+1)

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		p := &models.Product{}
		err := rows.Scan(
			&p.ID, &p.UserID, &p.CategoryID, &p.Title, &p.Description,
			&p.Price, &p.Currency, &p.Condition, &p.Quantity, &p.ImageURL,
			&p.Status, &p.Views, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}
	return products, total, nil
}
