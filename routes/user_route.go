package routes

import (
	"todolist/config"
	"todolist/controller"
	"todolist/repository"
	"todolist/services"

	"github.com/gin-gonic/gin"
)

func UserRoute(r *gin.Engine) {

	repo := repository.NewUserMasterRepository(config.DB)
	service := services.NewUserMasterService(repo)
	controller := controller.NewUserMasterController(service)

	r.POST("/user", controller.Create)
}
