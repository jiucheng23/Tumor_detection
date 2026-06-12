package services

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

func UploadToOSS(localFile string) (string, error) {
	endpoint := os.Getenv("OSS_ENDPOINT")
	accessKeyId := os.Getenv("OSS_ACCESS_KEY_ID")
	accessKeySecret := os.Getenv("OSS_ACCESS_KEY_SECRET")
	bucketName := os.Getenv("OSS_BUCKET_NAME")
	ossPath := "images/" + filepath.Base(localFile)

	client, err := oss.New(endpoint, accessKeyId, accessKeySecret)
	if err != nil {
		return "", err
	}

	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return "", err
	}

	err = bucket.PutObjectFromFile(ossPath, localFile)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("https://%s.%s/%s", bucketName, endpoint, ossPath), nil
}
