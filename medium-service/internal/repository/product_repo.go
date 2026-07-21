package repository

import (
	"context"
	"database/sql"

	"medium-service/internal/models"
)

type ProductRepository struct {
	DB *sql.DB
}

func (r *ProductRepository) GetAll(
	ctx context.Context,
) ([]models.Product, error) {
	rows, err := r.DB.QueryContext(
		ctx,
		"SELECT id, name, price FROM products",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var product models.Product
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Price,
		)
		if err != nil {
			return nil, err
		}
		products = append(
			products,
			product,
		)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

// MemoryProductRepository is a workable stand-in when no SQL database is configured.
type MemoryProductRepository struct {
	Products []models.Product
}

func (r *MemoryProductRepository) GetAll(ctx context.Context) ([]models.Product, error) {
	_ = ctx
	out := make([]models.Product, len(r.Products))
	copy(out, r.Products)
	return out, nil
}
