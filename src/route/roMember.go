package route

import (
	"k-link/src/config"
	"k-link/src/controller"
	"k-link/src/middleware"
	"k-link/src/service"

	"github.com/labstack/echo/v4"
)

func RoMember(e *echo.Group) {

	db := config.GetDB()

	MemberGroup := e.Group("/member")
	MemberGroup.Use(middleware.JWTMiddleware())

	MemberService := &service.MemberService{DB: db}
	MemberController := &controller.MemberController{Service: MemberService}

	MemberGroup.GET("", MemberController.GetMemberController)
	MemberGroup.GET("/:id", MemberController.GetMemberByIDController)
	MemberGroup.POST("/create", MemberController.CreateMemberController)
	MemberGroup.PUT("/update/:id", MemberController.UpdateMemberController)
	MemberGroup.DELETE("/delete/:id", MemberController.DeleteMemberController)
}
