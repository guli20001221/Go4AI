//go:build !windows && !onnx
// +build !windows,!onnx

package image

import (
	"errors"
	"fmt"
	"image"
)

type ImageRecognizer struct{}

func NewImageRecognizer(modelPath, labelPath string, inputH, inputW int) (*ImageRecognizer, error) {
	return nil, fmt.Errorf("image recognition is disabled in the default build: rebuild with the 'onnx' build tag to enable local inference")
}

func (r *ImageRecognizer) Close() {}

func (r *ImageRecognizer) PredictFromFile(imagePath string) (string, error) {
	return "", errors.New("image recognition is disabled in the default build")
}

func (r *ImageRecognizer) PredictFromBuffer(buf []byte) (string, error) {
	return "", errors.New("image recognition is disabled in the default build")
}

func (r *ImageRecognizer) PredictFromImage(img image.Image) (string, error) {
	return "", errors.New("image recognition is disabled in the default build")
}
