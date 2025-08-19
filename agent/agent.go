package agent

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"video-creator-agent-api/models"

	"github.com/joho/godotenv"
)

func AgentHandler(client_request models.ClientRequest) string {

	err := godotenv.Load()
	if err != nil {
		return "env error: " + err.Error()
	}

	apiKey := os.Getenv("PIXABAY_KEY")

	baseURL := "https://pixabay.com/api/"
	params := url.Values{}
	params.Add("key", apiKey)
	params.Add("q", "Krishna")
	params.Add("image_type", "photo")
	params.Add("orientation", "vertical")

	api_response, err := http.Get(baseURL + "?" + params.Encode())
	if err != nil {
		return "get request calling error: " + err.Error()
	}

	defer api_response.Body.Close()

	body_bytes, err := io.ReadAll(api_response.Body)
	if err != nil {
		return "body_bytes reading error: " + err.Error()
	}

	if api_response.StatusCode != 200 {
		return fmt.Sprintf("API Error %d: %s", api_response.StatusCode, string(body_bytes))
	}

	var pixabay_response models.PixabayResponse
	err = json.Unmarshal(body_bytes, &pixabay_response)
	if err != nil {
		return "image save error: " + err.Error()
	}

	fmt.Println(pixabay_response)

	return ""
}
