package agent

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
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
		return "response unmarshalling error: " + err.Error()
	}

	fmt.Println(pixabay_response)

	for index, image := range pixabay_response.Hits {

		pic_resp, err := http.Get(image.LargeImageURL)
		if err != nil {
			return "image save error: " + err.Error()
		}
		defer pic_resp.Body.Close()

		file, err := os.Create("images/image" + strconv.Itoa(index) + ".jpg")
		if err != nil {
			return "jpg creation error: " + err.Error()
		}
		defer file.Close()

		_, err = io.Copy(file, pic_resp.Body)
		if err != nil {
			return "jpg copying error: " + err.Error()
		}
	}

	return ""
}
