package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
)

// NewRouter builds a gin.Engine and registers routes using provided handlers.
func NewRouter(api *API, ph *ProductHandler) *gin.Engine {
	if api == nil {
		api = &API{}
	}
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// health
	startTime := time.Now()
	r.GET("/health", func(c *gin.Context) {
		uptime := int64(time.Since(startTime).Seconds())

		c.JSON(200, gin.H{
			"code":           200,
			"message":        "Microservice API Jendelakode (PT. Jendela Cakra Digital) is operational",
			"service":        "jendelakode-microservice",
			"status":         "ok",
			"timestamp":      time.Now().UTC().Format(time.RFC3339),
			"uptime_seconds": uptime,
			"version":        "1.0.0",
		})
	})

	// auth / user
	r.POST("/register", api.Register)
	r.POST("/login", api.Login)

	// product public
	if ph != nil {
		r.GET("/products", ph.List)
		r.GET("/products/:id", ph.Get)
		// protected create
		// minimal auth middleware: check Authorization header — replace with proper JWT middleware
		protected := r.Group("/", func(c *gin.Context) {
			if c.GetHeader("Authorization") == "" {
				c.AbortWithStatusJSON(401, gin.H{"error": "missing authorization"})
				return
			}
			c.Next()
		})
		protected.POST("/products", ph.Create)
	} else {
		// fallback to API methods if ProductHandler not provided
		r.GET("/products", api.ListProducts)
		r.POST("/products", api.AddProduct) // might need protection
	}

	// Example protected user endpoints (using same minimal middleware)
	protectedUsers := r.Group("/", func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "missing authorization"})
			return
		}
		c.Next()
	})
	protectedUsers.GET("/users", api.ListUsers)
	protectedUsers.POST("/logout", api.Logout)

	return r
}
