package agent

import (
	"video-creator-agent-api/models"
)

func FilterScript(clientRequest models.ClientRequest) models.VideoRequest {

	var message_to_filterAgent models.Message
	message_to_filterAgent.Role = "system"
	message_to_filterAgent.Content = FilterPrompt()

	var video_creds models.VideoRequest
	video_creds.SearchTerm = ""
	video_creds.SlideText = ""

	return video_creds

}
