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

	// Create canvas with same size as background
	bgWidth := img.Bounds().Dx()
	bgHeight := img.Bounds().Dy()
	canvas := gg.NewContext(bgWidth, bgHeight)

	canvas.DrawImage(img, 0, 0)

	err = canvas.LoadFontFace(font, float64(fontSize))
	if err != nil {
		return err
	}

	textWidth := float64(bgWidth) * 0.8

	avgBrightness := utils.CalculateBrightness(img)
	if avgBrightness > 128 {
		canvas.SetRGB(0, 0, 0) // black for light bg
	} else {
		canvas.SetRGB(1, 1, 1) // white for dark bg
	}

	canvas.DrawStringWrapped(
		slideText,
		float64(bgWidth)/2,  // X = center
		float64(bgHeight)/4, // Y = quarter down
		0.5, 0,              // Align center horizontally, top vertically
		textWidth,      // Max width of text
		1.5,            // Line spacing
		gg.AlignCenter, // Center alignment
	)
	err = canvas.SavePNG("slides/slide1.png")
	if err != nil {
		return err
	}

	fmt.Println("*****SLIDE CREATION SUCCESSFUL*****")
	return nil
}
