package handlers

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"example.com/jcdservice/internal/service"
)

// Input structs
type registerInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type loginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type createProductInput struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
}

// API adalah pusat handler untuk auth/user dan beberapa product ops.
// Tambahkan JwtSecret agar GenerateToken dapat membuat JWT.
type API struct {
	UserSvc    *service.UserService
	ProductSvc *service.ProductService
	JwtSecret  string
}

// NewAPI membuat instance API dengan dependensi service dan jwt secret.
func NewAPI(userSvc *service.UserService, productSvc *service.ProductService, jwtSecret string) *API {
	return &API{
		UserSvc:    userSvc,
		ProductSvc: productSvc,
		JwtSecret:  jwtSecret,
	}
}

// GenerateToken membuat JWT HS256 dengan sub=id (string UUID) dan email.
// Token berlaku selama 24 jam (ubah sesuai kebutuhan).
func (a *API) GenerateToken(id string, email string) (string, error) {
	if a == nil {
		return "", jwt.ErrInvalidKey
	}
	// minimal secret check
	if a.JwtSecret == "" {
		return "", jwt.ErrInvalidKey
	}

	claims := jwt.MapClaims{
		"sub":   id,
		"email": email,
		"iat":   time.Now().Unix(),
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(a.JwtSecret))
}

// Register (Gin handler)
func (a *API) Register(c *gin.Context) {
	// Capture raw body for debugging (harus hati-hati di production)
	raw, _ := io.ReadAll(c.Request.Body)
	log.Printf("[REGISTER] Incoming body: %s", string(raw))
	c.Request.Body = io.NopCloser(bytes.NewBuffer(raw))

	var input registerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("[REGISTER] Bind error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	log.Printf("[REGISTER] Parsed input: email=%s", input.Email)

	u, err := a.UserSvc.Register(input.Email, input.Password)
	if err != nil {
		log.Printf("[REGISTER] Service error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	log.Printf("[REGISTER] User registered: ID=%v Email=%s", u.ID, u.Email)

	c.JSON(http.StatusCreated, gin.H{"id": u.ID, "email": u.Email})
}

// Login (Gin handler)
func (a *API) Login(c *gin.Context) {
	raw, _ := io.ReadAll(c.Request.Body)
	log.Printf("[LOGIN] Incoming body: %s", string(raw))
	c.Request.Body = io.NopCloser(bytes.NewBuffer(raw))

	var input loginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("[LOGIN] Bind error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	log.Printf("[LOGIN] Parsed input: email=%s", input.Email)

	u, err := a.UserSvc.GetUserByEmail(input.Email)
	if err != nil || u == nil {
		log.Printf("[LOGIN] GetUserByEmail error: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	log.Printf("[LOGIN] User found: ID=%v Email=%s PasswordHashLen=%d", u.ID, u.Email, len(u.Password))

	// Compare password hash
	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(input.Password))
	if err != nil {
		log.Printf("[LOGIN] Password mismatch: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	log.Printf("[LOGIN] Password verified for email=%s", input.Email)

	token, err := a.GenerateToken(u.ID, u.Email)
	if err != nil {
		log.Printf("[LOGIN] Token generation error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	log.Printf("[LOGIN] Token generated for user %v", u.ID)
	c.JSON(http.StatusOK, gin.H{"token": token})
}

// Logout (Gin handler)
func (a *API) Logout(c *gin.Context) {
	// Kalau menggunakan token blacklist (opsional)
	token := c.GetHeader("Authorization")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing token"})
		return
	}

	// Hanya contoh — jika Anda ingin blacklist, tambahkan repository khusus
	// a.UserSvc.BlacklistToken(token)

	c.JSON(http.StatusOK, gin.H{"message": "logout successful"})
}

// List User (Gin Handler)
func (a *API) ListUsers(c *gin.Context) {
	users, err := a.UserSvc.ListUsers()
	if err != nil {
		log.Printf("[USERS] failed to list users: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list users"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": users})
}

// ListProducts (Gin handler)
func (a *API) ListProducts(c *gin.Context) {
	log.Println("[PRODUCT] Listing products...")

	products, err := a.ProductSvc.List()
	if err != nil {
		log.Printf("[PRODUCT] Error listing products: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list products"})
		return
	}

	log.Printf("[PRODUCT] %d products returned", len(products))
	c.JSON(http.StatusOK, gin.H{"data": products})
}

// AddProduct (Gin handler)
func (a *API) AddProduct(c *gin.Context) {
	raw, _ := io.ReadAll(c.Request.Body)
	log.Printf("[PRODUCT] Incoming body: %s", string(raw))
	c.Request.Body = io.NopCloser(bytes.NewBuffer(raw))

	var input createProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("[PRODUCT] Bind error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("[PRODUCT] Creating product: name=%s price=%.2f", input.Name, input.Price)

	p, err := a.ProductSvc.Create(input.Name, input.Description, input.Price)
	if err != nil {
		log.Printf("[PRODUCT] Service error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create product"})
		return
	}

	log.Printf("[PRODUCT] Product created: ID=%v", p.ID)
	c.JSON(http.StatusCreated, gin.H{"data": p})
}
