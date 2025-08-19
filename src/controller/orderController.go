package controller

import (
	"k-link/src/model"
	"k-link/src/service"
	"k-link/src/utils/response"
	"net/http"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderController struct {
	Service *service.OrderService
}

func (r *OrderController) GetOrderController(c echo.Context) error {

	dataOrder, err := r.Service.GetAll()

	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}
	return response.ResponseSuccess(c, http.StatusCreated, "Get Order successfully", dataOrder)
}

func (r *OrderController) GetOrderByIDController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Order ID")
	}

	dataOrder, err := r.Service.GetByID(objectID)
	if err != nil {
		return response.ResponseError(c, http.StatusNotFound, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Get Order successfully", dataOrder)
}

func (r *OrderController) CreateOrderController(c echo.Context) error {
	var order model.Order

	if err := c.Bind(&order); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	createOrder, err := r.Service.Create(&order)

	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusCreated, "Order created successfully", createOrder)
}

func (r *OrderController) UpdateOrderController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Order ID")
	}

	var Order model.Order
	if err := c.Bind(&Order); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	updatedOrder, err := r.Service.Update(objectID, &Order)
	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Order updated successfully", updatedOrder)
}

func (r *OrderController) DeleteOrderController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid Order ID")
	}

	err = r.Service.Delete(objectID)
	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Order deleted successfully", nil)
}
