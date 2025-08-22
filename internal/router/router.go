package router

import (
	"expense-api/internal/expense"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	// Healthcheck (termasuk cek koneksi DB)
	r.GET("/health", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(500, gin.H{"status": "db not ready", "error": err.Error()})
			return
		}
		if err := sqlDB.Ping(); err != nil {
			c.JSON(500, gin.H{"status": "db unreachable", "error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"status": "ok"})
	})

	repo := expense.NewRepository(db)
	svc  := expense.NewService(repo)
	h    := expense.NewHandler(svc)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/expenses", h.GetAll)
		v1.GET("/expenses/:id", h.GetByID)
		v1.POST("/expenses", h.Create)
		v1.PUT("/expenses/:id", h.Update)
		v1.DELETE("/expenses/:id", h.Delete)
	}

	return r
}
