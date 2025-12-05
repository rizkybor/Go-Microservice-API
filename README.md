# Penyesuaian & Panduan: **API Scaffold with Go + PostgreSQL (your_project)**

---

# 1. Rekomendasi Arsitektur & Keputusan Teknis singkat (pendirian saya)

* **Gunakan UUID untuk ID resource** (lebih aman dan mudah di-scale dibanding auto-increment numeric).
* **Pisahkan DTO (request/response) dari model DB.**
* **Gunakan `migrate` (golang-migrate) untuk migrasi DB**: populer, mudah dipakai di CI/CD.
* **Gunakan structured logger (zap)** dan `context` di seluruh lapisan.
* **Gunakan dependency injection ringan** untuk memudahkan testability (constructor injection di `main`).
* **Validasi input**: gunakan `github.com/go-playground/validator/v10`.
* **Gunakan transactions** untuk multi-step DB ops.
* **Simpan secret di vault/secret manager untuk production**; `.env` hanya lokal/dev.

---

# 2. Perubahan .env & koneksi DB

Contoh `.env` (sesuaikan):

```env
PORT=
DB_HOST=
DB_PORT=
DB_USER=
DB_PASSWORD=
DB_NAME=
DB_SSLMODE=
JWT_SECRET=
APP_ENV=
LOG_LEVEL=
```

Connection string GORM (di `configs/db.go`):

```go
dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
    cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode)
db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
```

Jika Anda ingin `DATABASE_URL` style:

```
export DATABASE_URL="postgres://user:pass@host:5432/dbname?sslmode=disable"
```

---

# 3. Docker Compose (contoh minimal)

File: `jcdigital-docker-container/docker-compose.yml`

```yaml
version: "3.8"
services:
  db:
    image: postgres:15
    environment:
      POSTGRES_USER: {db_user}
      POSTGRES_PASSWORD: {db_password}
      POSTGRES_DB: {db_name}
    ports:
      - "5432:5432"
    volumes:
      - db_data:/var/lib/postgresql/data
  app:
    build:
      context: ..
      dockerfile: root_folder/Dockerfile
    env_file:
      - ../.env
    depends_on:
      - db
    ports:
      - "8080:8080"
volumes:
  db_data:
```

Tambahkan script `wait-for-postgres.sh` agar app menunggu DB siap.

---

# 4. Makefile (tambahan target penting untuk developer)

```make
.PHONY: tidy build run test docker-build docker-up migrate

tidy:
	go mod tidy

build:
	go build -o bin/your_project ./cmd/your_project

run:
	go run ./cmd/your_project

test:
	go test ./... -v

docker-build:
	docker build -t yourorg/your_project:latest .

docker-up:
	docker-compose -f jcdigital-docker-container/docker-compose.yml up -d

migrate-up:
	migrate -path migrations -database "$$DATABASE_URL" up

migrate-down:
	migrate -path migrations -database "$$DATABASE_URL" down
```

Catatan: `migrate` CLI harus diinstall lokal/CI.

---

# 5. Struktur kode (penyesuaian ringkas)

Tetap pakai struktur Anda, tapi tambahkan folder `dto` dan `config`:

```
cmd/your_project/main.go
configs/
  config.go
internal/
  handlers/
    auth.go
    product_handler.go
    routes.go
  models/
    product.go
  dto/
    product_dto.go
  repository/
    product_repo.go
  service/
    product_service.go
  middleware/
    jwt.go
  util/
    response.go
migrations/
Dockerfile
.env.example
Makefile
README.md
```

---

# 6. Contoh Model (menggunakan UUID)

`internal/models/product.go`

```go
package models

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Name        string    `gorm:"size:255;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Price       float64   `gorm:"not null" json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
```

Saat create, set `p.ID = uuid.New()` sebelum `db.Create`.

---

# 7. Contoh DTO (pisahkan dari model)

`internal/dto/product_dto.go`

```go
package dto

type CreateProductRequest struct {
    Name        string  `json:"name" binding:"required,min=2,max=255"`
    Description string  `json:"description"`
    Price       float64 `json:"price" binding:"required,gt=0"`
}

type ProductResponse struct {
    ID          string  `json:"id"`
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
    CreatedAt   string  `json:"created_at"`
    UpdatedAt   string  `json:"updated_at"`
}
```

Gunakan Gin binding + validator.

---

# 8. Repository minimal (implementasi)

`internal/repository/product_repo.go`

```go
package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"github.com/yourorg/your_project/internal/models"
)

type ProductRepo interface {
	Create(ctx context.Context, p *models.Product) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Product, error)
	List(ctx context.Context) ([]models.Product, error)
}

type productRepo struct {
	db *gorm.DB
}

func NewProductRepo(db *gorm.DB) ProductRepo {
	return &productRepo{db: db}
}

func (r *productRepo) Create(ctx context.Context, p *models.Product) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *productRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	var p models.Product
	if err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *productRepo) List(ctx context.Context) ([]models.Product, error) {
	var products []models.Product
	if err := r.db.WithContext(ctx).Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}
```

---

# 9. Service layer contoh

`internal/service/product_service.go`

```go
package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/yourorg/your_project/internal/models"
	"github.com/yourorg/your_project/internal/repository"
)

type ProductService interface {
	Create(ctx context.Context, p *models.Product) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Product, error)
	List(ctx context.Context) ([]models.Product, error)
}

type productService struct {
	repo repository.ProductRepo
}

func NewProductService(r repository.ProductRepo) ProductService {
	return &productService{repo: r}
}

func (s *productService) Create(ctx context.Context, p *models.Product) error {
	// any business logic here
	return s.repo.Create(ctx, p)
}

func (s *productService) GetByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *productService) List(ctx context.Context) ([]models.Product, error) {
	return s.repo.List(ctx)
}
```

---

# 10. Handler & Route (contoh lengkap)

`internal/handlers/product_handler.go`

```go
package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/your_project/internal/dto"
	"github.com/yourorg/your_project/internal/models"
	"github.com/yourorg/your_project/internal/service"
)

type ProductHandler struct {
	svc service.ProductService
}

func NewProductHandler(svc service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req dto.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p := &models.Product{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := h.svc.Create(c.Request.Context(), p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create product"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": p.ID})
}

func (h *ProductHandler) List(c *gin.Context) {
	products, err := h.svc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch products"})
		return
	}
	c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	prod, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}
	c.JSON(http.StatusOK, prod)
}
```

`internal/handlers/routes.go` — integrasi:

```go
func RegisterRoutes(r *gin.Engine, db *gorm.DB) {
	productRepo := repository.NewProductRepo(db)
	productSvc := service.NewProductService(productRepo)
	productHandler := NewProductHandler(productSvc)

	api := r.Group("/api")
	{
		api.GET("/products", productHandler.List)
		api.GET("/products/:id", productHandler.GetByID)
		api.POST("/products", productHandler.Create) // protect with auth if needed
	}
}
```

---

# 11. JWT Middleware per best practice (ringkas)

`internal/middleware/jwt.go` — gunakan `github.com/golang-jwt/jwt/v5`

```go
package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuthMiddleware() gin.HandlerFunc {
	secret := os.Getenv("JWT_SECRET")
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid header"})
			return
		}
		tokenStr := parts[1]
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		// set claims for handlers
		c.Set("claims", token.Claims)
		c.Next()
	}
}
```

---

# 12. Migrasi contoh (SQL)

`migrations/000001_create_products.up.sql`:

```sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS products (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name varchar(255) NOT NULL,
  description text,
  price numeric NOT NULL,
  created_at timestamp with time zone DEFAULT now(),
  updated_at timestamp with time zone DEFAULT now()
);
```

Down:

`migrations/000001_create_products.down.sql`

```sql
DROP TABLE IF EXISTS products;
```

---

# 13. Testing (unit test tips)

* Test service logic dengan mock repo (gunakan `github.com/stretchr/testify/mock` atau buat interface stub manual).
* Test handler dengan `httptest` dan Gin router (set `gin.SetMode(gin.TestMode)`).
* Jangan logic heavy di handler — pindahkan ke service sehingga unit test mudah.

---

# 14. Dokumentasi API & OpenAPI

* Saran: tambahkan `swaggo/swag` untuk generate Swagger docs (`swag init`) — memudahkan integrasi frontend/QA.
* Versi API: gunakan `/api/v1/...` sejak awal.

---

# 15. Checklist final untuk integrasi (saya sertakan sebagai TODO yang bisa Anda cek)

* [ ] Update `go.mod` module path (contoh `github.com/yourorg/your_project`)
* [ ] Implement `configs/config.go` untuk baca `.env` (viper atau godotenv)
* [ ] Setup GORM connection & AutoMigrate (hanya di dev) atau pakai migrations
* [ ] Tambah `migrations` SQL dan configure `migrate`
* [ ] Implement repository/service/handler sesuai contoh
* [ ] Tambah middleware JWT & proteksi route jika perlu
* [ ] Tambah logging (zap) dan proper error handling
* [ ] Tambah input validation (`validator`)
* [ ] Add unit tests untuk service + handler
* [ ] Tambah CI: build, test, migrate, image build
* [ ] Pastikan `JWT_SECRET` diganti untuk production

---

# 16. Contoh `README.md` ringkas (intinya)

* Cara run lokal: `.env` -> `make docker-up` -> `make migrate-up` -> `make run`
* Contoh curl untuk create product (sesuai DTO) — gunakan UUID di responses.

---

# 17. Kesimpulan & tindakan yang saya rekomendasikan sekarang

Saya merekomendasikan Anda mulai dengan:

1. Menentukan `module name` (`go mod init github.com/yourorg/your_project`)
2. Membuat `migrations/` dan menyiapkan `migrate` CLI di lokal/CI.
3. Mengimplementasikan model/repo/service/handler contoh di atas, lalu jalankan `make run` dan test endpoint.

created : rizkyak994@gmail.com @2025