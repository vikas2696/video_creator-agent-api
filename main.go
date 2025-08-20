package main

import (
	"fmt"
	"net/http"
	"os"
	"video-creator-agent-api/agent"
	"video-creator-agent-api/models"

	"github.com/gin-gonic/gin"
)

func getBaseURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, c.Request.Host)
}

func main() {
	server := gin.Default()

	server.POST("/create-video", handleAgentQuery)
	server.Static("/videos", "./videos")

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
	err := context.ShouldBindJSON(&client_request)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
	}

	_, err = agent.FilterScript(client_request)
	if err != nil {
		fmt.Println(err)
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Script filtering failed!"})
		return
	}

	// err_string := agent.AgentHandler(video_creds)
	// if err_string != "" {
	// 	fmt.Println(err_string)
	// 	context.JSON(http.StatusInternalServerError, gin.H{"error": "Video generation failed!"})
	// 	return
	// }

	baseURL := getBaseURL(context)
	videoURL := fmt.Sprintf("%s/videos/video1.avi", baseURL)

	context.JSON(http.StatusCreated, gin.H{
		"message": "Video created successfully",
		"url":     videoURL,
	})

}
