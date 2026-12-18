package main

import (
	"fmt"
	"log/slog"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/invon/inventory/infra"
	"github.com/invon/inventory/routes"
)

func main(){
	slog.Info("Initializing environment variables")
	infra.InitEnv()
	config := infra.Configurations
	slog.Info("Connecting to database")
	infra.ConnectDB()
	slog.Info("Connected to database successfully")

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:3000", "http://localhost:5173"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}))
	routes.RegisterRoutes(r)

	slog.Info("Application is running", "port", config.Port)
	if err := r.Run(fmt.Sprintf(":%s", config.Port)); err != nil {
		slog.Error("Server failed", "error", err)
	}
}
