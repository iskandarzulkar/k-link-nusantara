package route

import (
	"k-link/src/config"
	"k-link/src/controller"
	"k-link/src/middleware"
	"k-link/src/service"

	"github.com/labstack/echo/v4"
)

func RoOrder(e *echo.Group) {

	db := config.GetDB()

	OrderGroup := e.Group("/Order")
	OrderGroup.Use(middleware.JWTMiddleware())

	OrderService := &service.OrderService{DB: db}
	OrderController := &controller.OrderController{Service: OrderService}

	OrderGroup.GET("", OrderController.GetOrderController)
	OrderGroup.GET("/:id", OrderController.GetOrderByIDController)
	OrderGroup.POST("/create", OrderController.CreateOrderController)
	OrderGroup.PUT("/update/:id", OrderController.UpdateOrderController)
	OrderGroup.DELETE("/delete/:id", OrderController.DeleteOrderController)
}
