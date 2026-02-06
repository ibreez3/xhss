package utils

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

// ImageProcessor 图片处理器
type ImageProcessor struct{}

// NewImageProcessor 创建新的图片处理器
func NewImageProcessor() *ImageProcessor {
	return &ImageProcessor{}
}

// ProcessImages 处理图片列表，支持URL下载和本地路径
func ProcessImages(images []string) ([]string, error) {
	ip := NewImageProcessor()
	var processedPaths []string

	for _, img := range images {
		if isURL(img) {
			// 下载URL图片
			localPath, err := ip.downloadImage(img)
			if err != nil {
				return nil, fmt.Errorf("下载图片失败 %s: %v", img, err)
			}
			processedPaths = append(processedPaths, localPath)
		} else {
			// 验证本地路径
			if _, err := os.Stat(img); os.IsNotExist(err) {
				return nil, fmt.Errorf("本地图片文件不存在: %s", img)
			}
			processedPaths = append(processedPaths, img)
		}
	}

	return processedPaths, nil
}

// downloadImage 下载图片到本地
func (ip *ImageProcessor) downloadImage(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败: %d", resp.StatusCode)
	}

	// 创建临时文件
	tmpDir := os.TempDir()
	filename := filepath.Base(url)
	if filename == "." || filename == "/" {
		// 如果URL没有文件名，生成一个
		filename = "temp_image.jpg"
	}

	localPath := filepath.Join(tmpDir, filename)

	file, err := os.Create(localPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// 复制响应体到文件
	_, err = file.ReadFrom(resp.Body)
	if err != nil {
		return "", err
	}

	return localPath, nil
}

// isURL 检查字符串是否为URL
func isURL(str string) bool {
	return len(str) > 7 && (str[:7] == "http://" || str[:8] == "https://")
}