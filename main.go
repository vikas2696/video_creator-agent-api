package main

import (
	"fmt"
	"net/http"
	"os"
	"video-creator-agent-api/agent"
	"video-creator-agent-api/models"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()

	server.POST("/create-video", handleAgentQuery)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // for local dev
	}

	err := server.Run(":" + port)
	if err != nil {
		fmt.Println("error running server: " + err.Error())
	}

}

func handleAgentQuery(context *gin.Context) {

	var client_request models.ClientRequest
	context.ShouldBindJSON(&client_request)
	err := agent.AgentHandler(client_request)
	if err != nil {
		fmt.Println(err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong with the video creation, try again!"})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "video generated successfully!"})

}
