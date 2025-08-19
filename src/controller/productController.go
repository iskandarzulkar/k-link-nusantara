package controller

import (
	"fmt"
	"k-link/src/model"
	"k-link/src/service"
	"k-link/src/utils/response"
	"net/http"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ProductController struct {
	Service *service.ProductService
}

func (r *ProductController) GetProductController(c echo.Context) error {

	dataProduct, err := r.Service.GetAll()

	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}
	return response.ResponseSuccess(c, http.StatusCreated, "Get Product successfully", dataProduct)
}

func (r *ProductController) GetProductByIDController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid product ID")
	}

	product, err := r.Service.GetByID(objectID)
	if err != nil {
		return response.ResponseError(c, http.StatusNotFound, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Get product successfully", product)
}

func (r *ProductController) CreateProductController(c echo.Context) error {
	var product model.Product

	if err := c.Bind(&product); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	createProduct, err := r.Service.Create(&product)

	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusCreated, "Product created successfully", createProduct)
}

func (r *ProductController) UpdateProductController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid product ID")
	}

	var product model.Product
	if err := c.Bind(&product); err != nil {
		return response.ResponseError(c, http.StatusBadRequest, "Invalid request format")
	}

	updatedProduct, err := r.Service.Update(objectID, &product)
	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Product updated successfully", updatedProduct)
}

func (r *ProductController) DeleteProductController(c echo.Context) error {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		fmt.Println("Error converting to ObjectID:", err)
		return response.ResponseError(c, http.StatusBadRequest, "Invalid product ID")
	}

	err = r.Service.Delete(objectID)
	if err != nil {
		return response.ResponseError(c, http.StatusInternalServerError, err.Error())
	}

	return response.ResponseSuccess(c, http.StatusOK, "Product deleted successfully", nil)
}
