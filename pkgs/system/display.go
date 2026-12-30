package system

import (
	"image/png"
	"os"

	"github.com/kbinani/screenshot"
)

func GetActiveDisplay() (int, error) {
	n := screenshot.NumActiveDisplays()

	return n, nil
}

func Screenshot(index int, fileName string) error {
	bounds := screenshot.GetDisplayBounds(index)

	img, err := screenshot.CaptureRect(bounds)
	if err != nil {
		return err
	}

	file, err := os.Create(fileName)
	if err != nil {
		return err
	}
	if err := png.Encode(file, img); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}
