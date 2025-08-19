package utils

import (
	"image"
	"image/jpeg"
	"image/png"
	"os"
)

func LoadJpegImage(filename string) (image.Image, error) {
	var img image.Image
	file, err := os.Open(filename)
	if err != nil {
		return img, err
	}
	defer file.Close()

	img, err = jpeg.Decode(file)
	if err != nil {
		return img, err
	}

	return img, nil
}

func LoadPNGImage(filename string) (image.Image, error) {
	var img image.Image
	file, err := os.Open(filename)
	if err != nil {
		return img, err
	}
	defer file.Close()

	img, err = png.Decode(file)
	if err != nil {
		return img, err
	}

	return img, nil
}

func CalculateBrightness(img image.Image) float64 {
	bounds := img.Bounds()
	var totalBrightness float64
	var count int

	for y := bounds.Min.Y; y < bounds.Max.Y; y += 50 { // sample every 50px for efficiency
		for x := bounds.Min.X; x < bounds.Max.X; x += 50 {
			r, g, b, _ := img.At(x, y).RGBA()
			// Normalize 0–255
			rr := float64(r >> 8)
			ggg := float64(g >> 8)
			bb := float64(b >> 8)
			// Perceived brightness formula
			brightness := 0.299*rr + 0.587*ggg + 0.114*bb
			totalBrightness += brightness
			count++
		}
	}

	avgBrightness := totalBrightness / float64(count)
	return avgBrightness
}
