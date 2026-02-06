package main

import (
	"context"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
	"github.com/ibreez3/xhss/configs"
	"github.com/ibreez3/xhss/routes"
	"github.com/ibreez3/xhss/services"
)

// AppServer 应用服务器结构体
type AppServer struct {
	service  *services.XiaohongshuService
	router   *gin.Engine
	httpServer *http.Server
}

// NewAppServer 创建新的应用服务器实例
func NewAppServer(service *services.XiaohongshuService) *AppServer {
	server := &AppServer{
		service: service,
	}

	// 初始化路由
	server.router = routes.SetupRoutes(server)

	return server
}

// Start 启动服务器
func (s *AppServer) Start(port string) error {
	s.httpServer = &http.Server{
		Addr:    port,
		Handler: s.router,
	}

	// 启动服务器的 goroutine
	go func() {
		logrus.Infof("启动 HTTP 服务器: %s", port)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Errorf("服务器启动失败: %v", err)
			os.Exit(1)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Infof("正在关闭服务器...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		logrus.Warnf("等待连接关闭超时，强制退出: %v", err)
	} else {
		logrus.Infof("服务器已优雅关闭")
	}

	return nil
}

func main() {
	var (
		headless bool
		binPath  string // 浏览器二进制文件路径
		port     string
	)
	flag.BoolVar(&headless, "headless", true, "是否无头模式")
	flag.StringVar(&binPath, "bin", "", "浏览器二进制文件路径")
	flag.StringVar(&port, "port", ":8080", "端口")
	flag.Parse()

	if len(binPath) == 0 {
		binPath = os.Getenv("ROD_BROWSER_BIN")
	}

	configs.InitHeadless(headless)
	configs.SetBinPath(binPath)

	// 初始化浏览器
	browser := rod.New()
	if configs.GetBinPath() != "" {
		browser = browser.ControlURL(configs.GetBinPath())
	}
	if configs.IsHeadless() {
		browser = browser.MustConnect().NoDefaultDevice()
	} else {
		browser = browser.MustConnect()
	}
	defer browser.MustClose()

	// 创建服务实例
	service := services.NewXiaohongshuService(browser)

	// 创建并启动服务器
	appServer := NewAppServer(service)
	if err := appServer.Start(port); err != nil {
		logrus.Fatalf("failed to run server: %v", err)
	}
}