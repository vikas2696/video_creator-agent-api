package agent

import (
	"video-creator-agent-api/models"
	"video-creator-agent-api/tools"

	"github.com/joho/godotenv"
)

func AgentHandler(client_request models.ClientRequest) string {

	err := godotenv.Load()
	if err != nil {
		return "env error: " + err.Error()
	}

	searchTerm := "krishna"
	bgImage := "assets/images/" + searchTerm + "1.jpg"
	font := "assets/fonts/RobotoRegular.ttf"
	fontSize := 60
	slideText := "Krishna was the nineth avatar of Vishnu"

	image_response := tools.DownloadBGimages(searchTerm)
	if image_response != "" {
		return "pixabay error"
	}

	err = tools.DrawSlides(bgImage, font, fontSize, slideText)
	if err != nil {
		return err.Error()
	}

	err = tools.CreateVideo()
	if err != nil {
		return err.Error()
	}

	return ""
}
