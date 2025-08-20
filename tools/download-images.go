package tools

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"video-creator-agent-api/models"
)

func DownloadBGimages(searchTerm string) string {
	fmt.Println("*****DOWNLOADING BG IMAGE*****")
	apiKey := os.Getenv("PIXABAY_KEY")

	baseURL := "https://pixabay.com/api/"
	params := url.Values{}
	params.Add("key", apiKey)
	params.Add("q", searchTerm)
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

	if len(pixabay_response.Hits) == 0 {
		return "image not found"
	}

	//for index, image := range pixabay_response.Hits {

	// 	pic_resp, err := http.Get(image.LargeImageURL)
	// 	if err != nil {
	// 		return "image save error: " + err.Error()
	// 	}
	// 	defer pic_resp.Body.Close()

	// 	file, err := os.Create("images/" + searchTerm + strconv.Itoa(index) + ".jpg")
	// 	if err != nil {
	// 		return "jpg creation error: " + err.Error()
	// 	}
	// 	defer file.Close()

	// 	_, err = io.Copy(file, pic_resp.Body)
	// 	if err != nil {
	// 		return "jpg copying error: " + err.Error()
	// 	}
	// }

	pic_resp, err := http.Get(pixabay_response.Hits[0].LargeImageURL)
	if err != nil {
		return "image save error: " + err.Error()
	}
	defer pic_resp.Body.Close()

	file, err := os.Create("assets/images/" + searchTerm + "1.jpg")
	if err != nil {
		return "jpg creation error: " + err.Error()
	}
	defer file.Close()

	_, err = io.Copy(file, pic_resp.Body)
	if err != nil {
		return "jpg copying error: " + err.Error()
	}

	fmt.Println("*****DOWNLOAD SUCCESSFUL*****")
	return ""
}
