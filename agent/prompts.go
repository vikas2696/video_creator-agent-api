package agent

import "fmt"

func FilterPrompt(script string) string {

	return fmt.Sprintf(`*You are a content filter assistant for YouTube Shorts.
		You will be given a short script for a video.
		The script is "%s",
		Now,
		Your task is to analyze the script and return:

		Image Search Term → a single word or a very short phrase (max 2-3 words) that best represents the script for the background image. It must not be a sentence.

		Slide Text → the main factual information from the script, rewritten as one clear, informative sentence (max 20 words).

		Do not add explanations.
		Output format must be strictly:

		Image Search Term: "..."
		Slide Text: "..."`, script)

}
