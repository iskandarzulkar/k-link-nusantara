package controller

import (
	"k-link/src/model"
	"k-link/src/service"
	"k-link/src/utils/response"
	"net/http"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MemberController struct {
	Service *service.MemberService
}

func (r *MemberController) GetMemberController(c echo.Context) error {

	dataMember, err := r.Service.GetAll()

	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}
	return response.ResponseSuccess(c, http.StatusCreated, "Get Member successfully", dataMember)
}

func (r *MemberController) GetMemberByIDController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Member ID")
	}

	dataMember, err := r.Service.GetByID(objectID)
	if err != nil {
		return response.ResponseError(c, http.StatusNotFound, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Get Member successfully", dataMember)
}

func (r *MemberController) CreateMemberController(c echo.Context) error {
	var member model.Member

	if err := c.Bind(&member); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	createMember, err := r.Service.Create(&member)

	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusCreated, "Member created successfully", createMember)
}

func (r *MemberController) UpdateMemberController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Member ID")
	}

	var Member model.Member
	if err := c.Bind(&Member); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	updatedMember, err := r.Service.Update(objectID, &Member)
	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Member updated successfully", updatedMember)
}

func (r *MemberController) DeleteMemberController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Member ID")
	}

	err = r.Service.Delete(objectID)
	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Member deleted successfully", nil)
}
