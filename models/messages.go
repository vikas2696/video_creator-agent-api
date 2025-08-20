package models

type ClientRequest struct {
	Script string `json:"script"`
}

type VideoRequest struct {
	SearchTerm string `json:"searchTerm"`
	SlideText  string `json:"slideText"`
}

type LLMRequestBody struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type PixabayResponse struct {
	Total     int `json:"total"`
	TotalHits int `json:"totalHits"`
	Hits      []struct {
		ID            int    `json:"id"`
		PageURL       string `json:"pageURL"`
		Type          string `json:"type"`
		Tags          string `json:"tags"`
		PreviewURL    string `json:"previewURL"`
		LargeImageURL string `json:"largeImageURL"`
	} `json:"hits"`
}
