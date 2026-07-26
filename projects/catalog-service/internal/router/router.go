package router

import (
	"catalog-service/internal/cache"
	"catalog-service/internal/handler"
	"catalog-service/internal/middleware"
	"catalog-service/internal/repository"
	"catalog-service/internal/service"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB, redisCache *cache.Cache) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	r.Use(gin.Recovery())
	r.Use(middleware.PanicRecovery())
	r.Use(middleware.Logging())
	r.Use(gin.LoggerWithFormatter(func(params gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - %s %s %d %s\n",
			params.ClientIP,
			params.Method,
			params.Path,
			params.StatusCode,
			params.Latency,
		)
	}))

	categoryRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)
	tagRepo := repository.NewTagRepository(db)

	categorySvc := service.NewCategoryService(categoryRepo, redisCache, nil)
	productSvc := service.NewProductService(productRepo, redisCache, nil)
	tagSvc := service.NewTagService(tagRepo)

	categoryHandler := handler.NewCategoryHandler(categorySvc)
	productHandler := handler.NewProductHandler(productSvc)
	tagHandler := handler.NewTagHandler(tagSvc)

	api := r.Group("/api/v1")
	{
		categories := api.Group("/categories")
		{
			categories.GET("", categoryHandler.List)
			categories.GET("/tree", categoryHandler.GetTree)
			categories.GET("/active", categoryHandler.GetActive)
			categories.GET("/:id", categoryHandler.GetByID)
			categories.POST("", categoryHandler.Create)
			categories.PATCH("/:id", categoryHandler.Update)
			categories.DELETE("/:id", categoryHandler.Delete)
		}

		products := api.Group("/products")
		{
			products.GET("", productHandler.List)
			products.GET("/:id", productHandler.GetByID)
			products.GET("/sku/:sku", productHandler.GetBySKU)
			products.GET("/:id/similar", productHandler.GetSimilar)
			products.POST("", productHandler.Create)
			products.PATCH("/:id", productHandler.Update)
			products.DELETE("/:id", productHandler.Delete)
		}

		tags := api.Group("/tags")
		{
			tags.GET("", tagHandler.List)
			tags.GET("/search", tagHandler.Search)
			tags.GET("/:id", tagHandler.GetByID)
			tags.GET("/slug/:slug", tagHandler.GetBySlug)
			tags.POST("", tagHandler.Create)
			tags.PATCH("/:id", tagHandler.Update)
			tags.DELETE("/:id", tagHandler.Delete)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"service": "catalog-service",
		})
	})

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	return r
}
