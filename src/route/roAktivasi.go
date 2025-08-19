package route

import (
	"k-link/src/config"
	"k-link/src/controller"
	"k-link/src/middleware"
	"k-link/src/service"

	"github.com/labstack/echo/v4"
)

func RoAktivasi(e *echo.Group) {

	db := config.GetDB()

	AktivasiGroup := e.Group("/aktivasi")
	AktivasiGroup.Use(middleware.JWTMiddleware())

	AktivasiService := &service.AktivasiService{DB: db}
	AktivasiController := &controller.AktivasiController{Service: AktivasiService}

	AktivasiGroup.GET("", AktivasiController.GetAktivasiController)
	AktivasiGroup.GET("/:id", AktivasiController.GetAktivasiByIDController)
	AktivasiGroup.POST("/create", AktivasiController.CreateAktivasiController)
	AktivasiGroup.PUT("/update/:id", AktivasiController.UpdateAktivasiController)
	AktivasiGroup.DELETE("/delete/:id", AktivasiController.DeleteAktivasiController)
}
