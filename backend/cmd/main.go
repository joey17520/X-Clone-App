package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joey17520/x-clone-rn/config"
	"github.com/joey17520/x-clone-rn/database"
	"github.com/joey17520/x-clone-rn/handler"
	"github.com/joey17520/x-clone-rn/utils"
)

func main() {
	env := config.EnvConfig()
	db := database.DBConnection(env)
	utils.InitOSS(env)

	server := gin.Default()
	gin.SetMode(env.GIN_MODE)

	router := server.Group("/api/v1")
	handler.InitUserHandler(router.Group("/user"), db, env)
	handler.InitPostHandler(router.Group("/post"), db, env)
	handler.InitNotificationHandler(router.Group("/notification"), db, env)
	handler.InitCommentHandler(router.Group("/comment"), db, env)

	if err := server.Run(fmt.Sprintf(":%s", env.PORT)); err != nil {
		log.Fatal("Failed to start server")
	}
}
