package agent

import (
	"video-creator-agent-api/models"
	"video-creator-agent-api/tools"

	"github.com/joho/godotenv"
)

func AgentHandler(video_creds models.VideoRequest) string {

	err := godotenv.Load()
	if err != nil {
		return "env error: " + err.Error()
	}

	bgImage := "assets/images/" + video_creds.SearchTerm + "1.jpg"
	font := "assets/fonts/RobotoRegular.ttf"
	fontSize := 60

	image_response := tools.DownloadBGimages(video_creds.SearchTerm)
	if image_response != "" {
		return "pixabay error"
	}

	err = tools.DrawSlides(bgImage, font, fontSize, video_creds.SlideText)
	if err != nil {
		return err.Error()
	}

	err = tools.CreateVideo()
	if err != nil {
		return err.Error()
	}

	return ""
}
