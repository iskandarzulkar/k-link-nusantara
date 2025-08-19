package route

import (
	"k-link/src/config"
	"k-link/src/controller"
	"k-link/src/service"

	"github.com/labstack/echo/v4"
)

func RoAdmin(e *echo.Group) {

	db := config.GetDB()

	adminService := &service.AdminService{DB: db}
	adminController := &controller.AdminController{Service: adminService}

	e.POST("/admin/register", adminController.CreateAdminController)
	e.POST("/admin/login", adminController.LoginAdminController)
}
