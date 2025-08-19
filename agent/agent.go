package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"video-creator-agent-api/models"

	"github.com/joho/godotenv"
)

func AgentHandler(client_request models.ClientRequest) error {

	err := godotenv.Load()
	if err != nil {
		return err
	}

	hf_url := "https://api-inference.huggingface.co/models/CompVis/stable-diffusion-v1-4"
	hf_token := os.Getenv("IMAGE_GENERATOR_TOKEN")

	bodyData := struct {
		Inputs string `json:"inputs"`
	}{
		Inputs: "a flat animation image of Krishna showing his ultimate form to arjuna to motivate him in the mahabharata war.",
	}

	jsonBody, err := json.Marshal(bodyData)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", hf_url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", hf_token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	api_response, err := client.Do(req)
	if err != nil {
		return err
	}

	defer api_response.Body.Close()

	body_bytes, err := io.ReadAll(api_response.Body)
	if err != nil {
		return err
	}

	var result map[string]any
	err = json.Unmarshal(body_bytes, &result)
	if err != nil {
		return err
	}

	fmt.Println(result)

	return nil
}
