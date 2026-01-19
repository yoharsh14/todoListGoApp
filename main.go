package main

import (
	config "todolist/config"
	"todolist/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	r := gin.Default()
	r.Use(config.LoggerMiddleware())

	routes.TaskRoute(r)
	routes.UserRoute(r)

	r.Run(":8080")
}
