package controllers

import (
	"kfe/src/internal/products/application"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type DeleteProductController struct {
	deleteProduct *application.DeleteProductUseCase
}

func NewDeleteProductController(delete *application.DeleteProductUseCase) *DeleteProductController {
	return &DeleteProductController{deleteProduct: delete}
}

func (ctrl *DeleteProductController) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := ctrl.deleteProduct.Execute(int32(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Producto eliminado correctamente"})
}
