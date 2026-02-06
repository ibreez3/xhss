package configs

import "os"

var (
	// IsHeadless 是否无头模式
	IsHeadlessMode = true
	// Username 用户名
	Username = ""
	// BrowserBinPath 浏览器二进制文件路径
	BrowserBinPath = ""
)

// InitHeadless 初始化无头模式
func InitHeadless(headless bool) {
	IsHeadlessMode = headless
}

// SetBinPath 设置浏览器二进制文件路径
func SetBinPath(path string) {
	BrowserBinPath = path
}

// GetBinPath 获取浏览器二进制文件路径
func GetBinPath() string {
	if BrowserBinPath != "" {
		return BrowserBinPath
	}
	return os.Getenv("ROD_BROWSER_BIN")
}

// IsHeadless 检查是否为无头模式
func IsHeadless() bool {
	return IsHeadlessMode
}