package controller

import (
	"net/http"
	models "todolist/models"
	"todolist/services"

	"github.com/gin-gonic/gin"
)

type UserMasterController struct {
	service *services.UserMasterService
}

func NewUserMasterController(service *services.UserMasterService) *UserMasterController {
	return &UserMasterController{service: service}
}

func (um *UserMasterController) Create(c *gin.Context) {
	var user models.UserMaster

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := um.service.Create(c.Request.Context(), &user)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}
