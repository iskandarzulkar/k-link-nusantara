package controller

import (
	"k-link/src/model"
	"k-link/src/service"
	"k-link/src/utils/response"
	"net/http"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type InvoiceController struct {
	Service *service.InvoiceService
}

func (r *InvoiceController) GetInvoiceController(c echo.Context) error {

	dataInvoice, err := r.Service.GetAll()

	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}
	return response.ResponseSuccess(c, http.StatusCreated, "Get Invoice successfully", dataInvoice)
}

func (r *InvoiceController) GetInvoiceByIDController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Invoice ID")
	}

	dataInvoice, err := r.Service.GetByID(objectID)
	if err != nil {
		return response.ResponseError(c, http.StatusNotFound, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Get Invoice successfully", dataInvoice)
}

func (r *InvoiceController) CreateInvoiceController(c echo.Context) error {
	var Invoice model.Invoice

	if err := c.Bind(&Invoice); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	createInvoice, err := r.Service.Create(&Invoice)

	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusCreated, "Invoice created successfully", createInvoice)
}

func (r *InvoiceController) UpdateInvoiceController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Invoice ID")
	}

	var invoice model.Invoice
	if err := c.Bind(&invoice); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	updatedInvoice, err := r.Service.Update(objectID, &invoice)
	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Invoice updated successfully", updatedInvoice)
}

func (r *InvoiceController) DeleteInvoiceController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Invoice ID")
	}

	err = r.Service.Delete(objectID)
	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Invoice deleted successfully", nil)
}
