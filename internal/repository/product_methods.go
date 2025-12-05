package repository

import (
	"database/sql"
	"time"

	"example.com/jcdservice/internal/models"
	"github.com/google/uuid"
)

// CreateProduct inserts a product row.
// Note: models.Product.ID is expected to be a string. We fill it with uuid if empty.
func (p *Postgres) CreateProduct(pr *models.Product) error {
	if p == nil || p.DB == nil {
		return sql.ErrConnDone
	}
	if pr == nil {
		return sql.ErrNoRows
	}

	if pr.ID == "" {
		pr.ID = uuid.New().String()
	}

	_, err := p.DB.Exec(`
		INSERT INTO products (id, name, description, price, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, pr.ID, pr.Name, pr.Description, pr.Price, time.Now().UTC())
	return err
}

func (p *Postgres) GetProductByID(id string) (*models.Product, error) {
	if p == nil || p.DB == nil {
		return nil, sql.ErrConnDone
	}
	row := p.DB.QueryRow(`
		SELECT id, name, description, price, created_at FROM products WHERE id = $1
	`, id)

	var pr models.Product
	var createdAt sql.NullTime
	if err := row.Scan(&pr.ID, &pr.Name, &pr.Description, &pr.Price, &createdAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if createdAt.Valid {
		pr.CreatedAt = createdAt.Time
	}
	return &pr, nil
}

func (p *Postgres) ListProducts() ([]models.Product, error) {
	if p == nil || p.DB == nil {
		return nil, sql.ErrConnDone
	}
	rows, err := p.DB.Query(`
		SELECT id, name, description, price, created_at FROM products ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Product
	for rows.Next() {
		var pr models.Product
		var createdAt sql.NullTime
		if err := rows.Scan(&pr.ID, &pr.Name, &pr.Description, &pr.Price, &createdAt); err != nil {
			return nil, err
		}
		if createdAt.Valid {
			pr.CreatedAt = createdAt.Time
		}
		out = append(out, pr)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
