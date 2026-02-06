package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ibreez3/xhss/handlers"
)

// SetupRoutes 设置路由配置
func SetupRoutes(server *handlers.AppServer) *gin.Engine {
	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// 添加中间件
	router.Use(errorHandlingMiddleware())
	router.Use(corsMiddleware())

	// 健康检查
	router.GET("/health", healthHandler)

	// API 路由组
	api := router.Group("/api/v1")
	{
		api.GET("/login/status", server.CheckLoginStatusHandler)
		api.GET("/login/qrcode", server.GetLoginQrcodeHandler)
		api.DELETE("/login/cookies", server.DeleteCookiesHandler)
		api.POST("/publish", server.PublishHandler)
		api.POST("/publish_video", server.PublishVideoHandler)
		api.GET("/feeds/list", server.ListFeedsHandler)
		api.GET("/feeds/search", server.SearchFeedsHandler)
		api.POST("/feeds/search", server.SearchFeedsHandler)
		api.POST("/feeds/detail", server.GetFeedDetailHandler)
		api.POST("/user/profile", server.UserProfileHandler)
		api.POST("/feeds/comment", server.PostCommentHandler)
		api.POST("/feeds/comment/reply", server.ReplyCommentHandler)
		api.GET("/user/me", server.MyProfileHandler)
	}

	return router
}

// healthHandler 健康检查
func healthHandler(c *gin.Context) {
	respondSuccess(c, map[string]any{
		"status":    "healthy",
		"service":   "xhss-server",
		"timestamp": "now",
	}, "服务正常")
}

// errorHandlingMiddleware 错误处理中间件
func errorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

// corsMiddleware CORS中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// respondSuccess 返回成功响应
func respondSuccess(c *gin.Context, data any, message string) {
	response := map[string]any{
		"success": true,
		"data":    data,
		"message": message,
	}

	c.JSON(http.StatusOK, response)
}