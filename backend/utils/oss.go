package utils

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/joey17520/x-clone-rn/config"
)

// OSSClient 封装阿里云 OSS 客户端
type OSSClient struct {
	client *oss.Client
	bucket *oss.Bucket
	config *config.Env
}

var ossClient *OSSClient

// InitOSS 初始化阿里云 OSS 客户端
func InitOSS(env *config.Env) error {
	// 创建 OSS 客户端
	client, err := oss.New(
		fmt.Sprintf("https://%s.aliyuncs.com", env.OSS_REGION),
		env.OSS_ACCESS_KEY_ID,
		env.OSS_ACCESS_KEY_SECRET,
	)
	if err != nil {
		return fmt.Errorf("failed to create OSS client: %v", err)
	}

	// 获取存储空间
	bucket, err := client.Bucket(env.OSS_BUCKET)
	if err != nil {
		return fmt.Errorf("failed to get bucket: %v", err)
	}

	ossClient = &OSSClient{
		client: client,
		bucket: bucket,
		config: env,
	}

	return nil
}

// GetOSSClient 获取 OSS 客户端实例
func GetOSSClient() *OSSClient {
	return ossClient
}

// UploadFile 上传文件到 OSS
func (o *OSSClient) UploadFile(fileHeader *multipart.FileHeader, folder string) (string, error) {
	// 打开文件
	file, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	// 生成文件名
	ext := filepath.Ext(fileHeader.Filename)
	filename := fmt.Sprintf("%s/%d%s", folder, time.Now().UnixNano(), ext)

	// 上传文件
	err = o.bucket.PutObject(filename, file)
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %v", err)
	}

	// 返回文件 URL
	url := fmt.Sprintf("https://%s.%s.aliyuncs.com/%s", o.config.OSS_BUCKET, o.config.OSS_REGION, filename)
	return url, nil
}

// DeleteFile 从 OSS 删除文件
func (o *OSSClient) DeleteFile(fileURL string) error {
	// 从 URL 中提取文件路径
	prefix := fmt.Sprintf("https://%s.%s/", o.config.OSS_BUCKET, o.config.OSS_REGION)
	filename := strings.TrimPrefix(fileURL, prefix)

	if filename == fileURL {
		return fmt.Errorf("invalid file URL")
	}

	// 删除文件
	err := o.bucket.DeleteObject(filename)
	if err != nil {
		return fmt.Errorf("failed to delete file: %v", err)
	}

	return nil
}
