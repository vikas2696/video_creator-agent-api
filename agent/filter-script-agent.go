package agent

import (
	"errors"
	"fmt"
	"video-creator-agent-api/models"
	"video-creator-agent-api/utils"
)

func FilterScript(clientRequest models.ClientRequest) (models.VideoRequest, error) {

	var message_to_filterAgent models.Message
	message_to_filterAgent.Role = "system"
	message_to_filterAgent.Content = FilterPrompt(clientRequest.Script)

	var video_creds models.VideoRequest
	video_creds.SearchTerm = ""
	video_creds.SlideText = ""

	messages := []models.Message{message_to_filterAgent}
	filtered_result, err := utils.LLMcall(messages, "llama3-8b-8192")
	if err != nil {
		return video_creds, err
	}
	filtered_response, err := utils.ConvertLLMResult(filtered_result)
	if err != nil {
		return video_creds, err
	}
	fmt.Println("..........FILTERED SCRIPT..........")
	fmt.Println(filtered_response.Content)

	searchTerm, slideText := utils.ParseResponse(filtered_response.Content)
	fmt.Println("Image Search Term:", searchTerm)
	fmt.Println("Slide Text:", slideText)
	if searchTerm == "" || slideText == "" {
		return video_creds, errors.New("parsing error")
	} else {
		video_creds.SearchTerm = searchTerm
		video_creds.SlideText = slideText
	}

	return video_creds, err

}
