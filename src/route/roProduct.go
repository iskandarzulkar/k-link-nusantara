package route

import (
	"k-link/src/config"
	"k-link/src/controller"
	"k-link/src/middleware"
	"k-link/src/service"

	"github.com/labstack/echo/v4"
)

func RoProduct(e *echo.Group) {

	db := config.GetDB()

	productGroup := e.Group("/product")
	productGroup.Use(middleware.JWTMiddleware())

	productService := &service.ProductService{DB: db}
	productController := &controller.ProductController{Service: productService}

	productGroup.GET("", productController.GetProductController)
	productGroup.GET("/:id", productController.GetProductByIDController)
	productGroup.POST("/create", productController.CreateProductController)
	productGroup.PUT("/update/:id", productController.UpdateProductController)
	productGroup.DELETE("/delete/:id", productController.DeleteProductController)
}
