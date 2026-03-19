//go:build windows
// +build windows

package image

import (
	"errors"
	"fmt"
	"image"
)

type ImageRecognizer struct{}

func NewImageRecognizer(modelPath, labelPath string, inputH, inputW int) (*ImageRecognizer, error) {
	return nil, fmt.Errorf("image recognition is not supported on windows: ONNX runtime requires a non-Windows build")
}

func (r *ImageRecognizer) Close() {}

func (r *ImageRecognizer) PredictFromFile(imagePath string) (string, error) {
	return "", errors.New("image recognition is not supported on windows")
}

func (r *ImageRecognizer) PredictFromBuffer(buf []byte) (string, error) {
	return "", errors.New("image recognition is not supported on windows")
}

func (r *ImageRecognizer) PredictFromImage(img image.Image) (string, error) {
	return "", errors.New("image recognition is not supported on windows")
}
