package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"example.com/jcdservice/internal/service"
)

type ProductHandler struct {
	Svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{Svc: svc}
}

// Create (Gin) - protected route
func (ph *ProductHandler) Create(c *gin.Context) {
	if ph == nil || ph.Svc == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server misconfiguration"})
		return
	}

	var req struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pr, err := ph.Svc.Create(req.Name, req.Description, req.Price)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Header("Location", "/products/"+pr.ID)
	c.JSON(http.StatusCreated, pr)
}

// List (Gin) - public
func (ph *ProductHandler) List(c *gin.Context) {
	if ph == nil || ph.Svc == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server misconfiguration"})
		return
	}
	items, err := ph.Svc.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list products"})
		return
	}
	c.JSON(http.StatusOK, items)
}

// Get (Gin) - public
func (ph *ProductHandler) Get(c *gin.Context) {
	if ph == nil || ph.Svc == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server misconfiguration"})
		return
	}
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id required"})
		return
	}
	pr, err := ph.Svc.Get(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get product"})
		return
	}
	if pr == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}
	c.JSON(http.StatusOK, pr)
}
