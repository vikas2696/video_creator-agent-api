package tools

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"video-creator-agent-api/utils"

	"github.com/icza/mjpeg"
)

func CreateVideo() error {
	fmt.Println("*****STARTING VIDEO CREATION*****")

	// Create video with 30 FPS
	video, err := mjpeg.New("videos/video1.avi", 1080, 1920, 30)
	if err != nil {
		return err
	}
	defer video.Close() // Ensure video is closed even if error occurs

	// Load the slide image
	slide, err := utils.LoadPNGImage("slides/slide1.png")
	if err != nil {
		return err
	}

	// Convert image to JPEG bytes
	buf := new(bytes.Buffer)
	err = jpeg.Encode(buf, slide, &jpeg.Options{Quality: 90})
	if err != nil {
		return err
	}
	frameBytes := buf.Bytes()

	// Calculate frames needed for desired duration
	fps := 30
	durationSeconds := 5                 // 5 second video
	totalFrames := fps * durationSeconds // 150 frames for 5 seconds

	// Add the same frame multiple times to create duration
	for i := 0; i < totalFrames; i++ {
		err = video.AddFrame(frameBytes)
		if err != nil {
			return fmt.Errorf("failed to add frame %d: %v", i, err)
		}

		// Optional: Print progress every 30 frames (1 second)
		if (i+1)%30 == 0 {
			fmt.Printf("Added %d/%d frames (%.1f seconds)\n", i+1, totalFrames, float64(i+1)/float64(fps))
		}
	}

	fmt.Printf("*****VIDEO CREATION SUCCESSFUL - %d frames, %.1f seconds*****\n", totalFrames, float64(totalFrames)/float64(fps))
	return nil
}

// Alternative version for multiple slides
func CreateVideoWithMultipleSlides(slidePaths []string, durationPerSlide int) error {
	fmt.Println("*****STARTING VIDEO CREATION WITH MULTIPLE SLIDES*****")

	fps := 30
	video, err := mjpeg.New("videos/video1.avi", 1080, 1920, 30)
	if err != nil {
		return err
	}
	defer video.Close()

	totalFrames := 0

	for slideIndex, slidePath := range slidePaths {
		fmt.Printf("Processing slide %d: %s\n", slideIndex+1, slidePath)

		// Load slide
		slide, err := utils.LoadPNGImage(slidePath)
		if err != nil {
			return fmt.Errorf("failed to load slide %s: %v", slidePath, err)
		}

		// Convert to JPEG
		buf := new(bytes.Buffer)
		err = jpeg.Encode(buf, slide, &jpeg.Options{Quality: 90})
		if err != nil {
			return fmt.Errorf("failed to encode slide %s: %v", slidePath, err)
		}
		frameBytes := buf.Bytes()

		// Add frames for this slide duration
		framesForSlide := fps * durationPerSlide
		for i := 0; i < framesForSlide; i++ {
			err = video.AddFrame(frameBytes)
			if err != nil {
				return fmt.Errorf("failed to add frame for slide %s: %v", slidePath, err)
			}
			totalFrames++
		}

		fmt.Printf("Added %d frames for slide %d (%.1f seconds)\n", framesForSlide, slideIndex+1, float64(framesForSlide)/float64(fps))
	}

	fmt.Printf("*****VIDEO CREATION SUCCESSFUL - %d total frames, %.1f seconds*****\n", totalFrames, float64(totalFrames)/float64(fps))
	return nil
}
