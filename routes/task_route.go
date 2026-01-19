package routes

import (
	"todolist/config"
	"todolist/controller"
	"todolist/repository"
	"todolist/services"

	"github.com/gin-gonic/gin"
)

func TaskRoute(r *gin.Engine) {

	repo := repository.NewTaskRepository(config.DB)
	service := services.NewTaskService(repo)
	controller := controller.NewTaskController(service)

	r.POST("/task", controller.Create)
}
