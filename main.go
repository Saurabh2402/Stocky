package main

import (
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func main() {
	log.Info("Starting Stocky")

	router := gin.Default()

	router.Run("localhost:8080")
}
