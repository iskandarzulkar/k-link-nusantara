package controller

import (
	"k-link/src/model"
	"k-link/src/service"
	"k-link/src/utils/response"
	"net/http"

	"github.com/labstack/echo/v4"
)

type AdminController struct {
	Service *service.AdminService
}

func (r *AdminController) CreateAdminController(c echo.Context) error {
	var admin model.Admin

	if err := c.Bind(&admin); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	createdAdmin, err := r.Service.CreateAdmin(&admin)
	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	createdAdmin.Password = ""

	return response.ResponseSuccess(c, http.StatusCreated, "Admin created successfully", createdAdmin)
}

func (r *AdminController) LoginAdminController(c echo.Context) error {

	var loginRequest model.Admin

	if err := c.Bind(&loginRequest); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	token, admin, err := r.Service.LoginAdmin(&loginRequest)
	if err != nil {
		return response.ResponseError(c, http.StatusUnauthorized, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Login successful", map[string]interface{}{
		"token": token,
		"user":  admin,
	})
}
