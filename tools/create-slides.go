package tools

import (
	"fmt"
	"video-creator-agent-api/utils"

	"github.com/fogleman/gg"
)

func DrawSlides(bgImage string, font string, fontSize int, slideText string) error {
	fmt.Println("*****CREATING SLIDE*****")

	img, err := gg.LoadImage(bgImage)
	if err != nil {
		return err
	}

	// Desired video dimensions
	videoWidth := 1080
	videoHeight := 1920

	// Create canvas with target video size
	canvas := gg.NewContext(videoWidth, videoHeight)

	// Draw background scaled to fit canvas
	canvas.DrawImageAnchored(img, videoWidth/2, videoHeight/2, 0.5, 0.5)

	// Load font
	err = canvas.LoadFontFace(font, float64(fontSize))
	if err != nil {
		return err
	}

	// Calculate text width
	textWidth := float64(videoWidth) * 0.8

	// Auto text color based on background brightness
	avgBrightness := utils.CalculateBrightness(img)
	if avgBrightness > 128 {
		canvas.SetRGB(0, 0, 0)
	} else {
		canvas.SetRGB(1, 1, 1)
	}

	// Draw text
	canvas.DrawStringWrapped(
		slideText,
		float64(videoWidth)/2,
		float64(videoHeight)/4,
		0.5, 0,
		textWidth,
		1.5,
		gg.AlignCenter,
	)

	// Save slide
	err = canvas.SavePNG("slides/slide1.png")
	if err != nil {
		return err
	}

	fmt.Println("*****SLIDE CREATION SUCCESSFUL*****")
	return nil
}
