package route

import (
	"k-link/src/config"
	"k-link/src/controller"
	"k-link/src/middleware"
	"k-link/src/service"

	"github.com/labstack/echo/v4"
)

func RoInvoice(e *echo.Group) {

	db := config.GetDB()

	invoiceGroup := e.Group("/invoice")
	invoiceGroup.Use(middleware.JWTMiddleware())

	invoiceService := &service.InvoiceService{DB: db}
	invoiceController := &controller.InvoiceController{Service: invoiceService}

	invoiceGroup.GET("", invoiceController.GetInvoiceController)
	invoiceGroup.GET("/:id", invoiceController.GetInvoiceByIDController)
	invoiceGroup.POST("/create", invoiceController.CreateInvoiceController)
	invoiceGroup.PUT("/update/:id", invoiceController.UpdateInvoiceController)
	invoiceGroup.DELETE("/delete/:id", invoiceController.DeleteInvoiceController)
}
