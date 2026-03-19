package image

import (
	"GopherAI/common/image"
	"context"
	"io"
	"log"
	"mime/multipart"
)

func RecognizeImage(file *multipart.FileHeader) (string, error) {
	recognizer, err := image.NewVisionRecognizerFromEnv()
	if err != nil {
		log.Println("NewVisionRecognizerFromEnv fail err is : ", err)
		return "", err
	}

	src, err := file.Open()
	if err != nil {
		log.Println("file open fail err is : ", err)
		return "", err
	}
	defer src.Close()

	buf, err := io.ReadAll(src)
	if err != nil {
		log.Println("io.ReadAll fail err is : ", err)
		return "", err
	}

	return recognizer.PredictFromBuffer(context.Background(), buf)
}
