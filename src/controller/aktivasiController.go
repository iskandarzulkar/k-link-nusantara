package controller

import (
	"k-link/src/model"
	"k-link/src/service"
	"k-link/src/utils/response"
	"net/http"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AktivasiController struct {
	Service *service.AktivasiService
}

func (r *AktivasiController) GetAktivasiController(c echo.Context) error {

	dataAktivasi, err := r.Service.GetAll()

	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}
	return response.ResponseSuccess(c, http.StatusCreated, "Get Aktivasi successfully", dataAktivasi)
}

func (r *AktivasiController) GetAktivasiByIDController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Aktivasi ID")
	}

	dataAktivasi, err := r.Service.GetByID(objectID)
	if err != nil {
		return response.ResponseError(c, http.StatusNotFound, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Get Aktivasi successfully", dataAktivasi)
}

func (r *AktivasiController) CreateAktivasiController(c echo.Context) error {
	var Aktivasi model.Aktivasi

	if err := c.Bind(&Aktivasi); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	createAktivasi, err := r.Service.Create(&Aktivasi)

	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusCreated, "Aktivasi created successfully", createAktivasi)
}

func (r *AktivasiController) UpdateAktivasiController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Aktivasi ID")
	}

	var Aktivasi model.Aktivasi
	if err := c.Bind(&Aktivasi); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	updatedAktivasi, err := r.Service.Update(objectID, &Aktivasi)
	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Aktivasi updated successfully", updatedAktivasi)
}

func (r *AktivasiController) DeleteAktivasiController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Aktivasi ID")
	}

	err = r.Service.Delete(objectID)
	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Aktivasi deleted successfully", nil)
}
