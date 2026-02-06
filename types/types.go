package types

import "github.com/ibreez3/xhs-go/xhs"

// LoginStatusResponse 登录状态响应
type LoginStatusResponse struct {
	IsLoggedIn bool   `json:"is_logged_in"`
	Username   string `json:"username,omitempty"`
}

// LoginQrcodeResponse 登录扫码二维码
type LoginQrcodeResponse struct {
	Timeout    string `json:"timeout"`
	IsLoggedIn bool   `json:"is_logged_in"`
	Img        string `json:"img,omitempty"`
}

// PublishRequest 发布请求
type PublishRequest struct {
	Title      string   `json:"title" binding:"required"`
	Content    string   `json:"content" binding:"required"`
	Images     []string `json:"images" binding:"required,min=1"`
	Tags       []string `json:"tags,omitempty"`
	ScheduleAt string   `json:"schedule_at,omitempty"` // 定时发布时间，ISO8601格式，为空则立即发布
}

// PublishResponse 发布响应
type PublishResponse struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Images  int    `json:"images"`
	Status  string `json:"status"`
	PostID  string `json:"post_id,omitempty"`
}

// PublishVideoRequest 发布视频请求（仅支持本地单个视频文件）
type PublishVideoRequest struct {
	Title      string   `json:"title" binding:"required"`
	Content    string   `json:"content" binding:"required"`
	Video      string   `json:"video" binding:"required"`
	Tags       []string `json:"tags,omitempty"`
	ScheduleAt string   `json:"schedule_at,omitempty"` // 定时发布时间，ISO8601格式，为空则立即发布
}

// PublishVideoResponse 发布视频响应
type PublishVideoResponse struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Video   string `json:"video"`
	Status  string `json:"status"`
	PostID  string `json:"post_id,omitempty"`
}

// FeedsListResponse Feeds列表响应
type FeedsListResponse struct {
	Feeds []xhs.Feed `json:"feeds"`
	Count int        `json:"count"`
}

// UserProfileResponse 用户主页响应
type UserProfileResponse struct {
	UserBasicInfo xhs.UserBasicInfo      `json:"userBasicInfo"`
	Interactions  []xhs.UserInteractions `json:"interactions"`
	Feeds         []xhs.Feed             `json:"feeds"`
}

// FeedDetailResponse Feed详情响应
type FeedDetailResponse struct {
	FeedID string      `json:"feed_id"`
	Data   interface{} `json:"data"`
}

// FeedDetailRequest Feed详情请求
type FeedDetailRequest struct {
	FeedID         string                  `json:"feed_id" binding:"required"`
	XsecToken      string                  `json:"xsec_token" binding:"required"`
	LoadAllComments bool                   `json:"load_all_comments"`
	CommentConfig  *xhs.CommentLoadConfig `json:"comment_config,omitempty"`
}

// UserProfileRequest 用户主页请求
type UserProfileRequest struct {
	UserID    string `json:"user_id" binding:"required"`
	XsecToken string `json:"xsec_token" binding:"required"`
}

// PostCommentRequest 发表评论请求
type PostCommentRequest struct {
	FeedID    string `json:"feed_id" binding:"required"`
	XsecToken string `json:"xsec_token" binding:"required"`
	Content   string `json:"content" binding:"required,max=2000"`
}

// PostCommentResponse 发表评论响应
type PostCommentResponse struct {
	FeedID  string `json:"feed_id"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ReplyCommentRequest 回复评论请求
type ReplyCommentRequest struct {
	FeedID        string `json:"feed_id" binding:"required"`
	XsecToken     string `json:"xsec_token" binding:"required"`
	CommentID     string `json:"comment_id" binding:"required"`
	TargetUserID  string `json:"target_user_id" binding:"required"`
	Content       string `json:"content" binding:"required,max=2000"`
}

// ReplyCommentResponse 回复评论响应
type ReplyCommentResponse struct {
	FeedID          string `json:"feed_id"`
	TargetCommentID string `json:"target_comment_id"`
	TargetUserID    string `json:"target_user_id"`
	Success         bool   `json:"success"`
	Message         string `json:"message"`
}

// ActionResult 通用操作结果
type ActionResult struct {
	FeedID  string `json:"feed_id"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// SearchFeedsRequest 搜索Feeds请求
type SearchFeedsRequest struct {
	Keyword string `json:"keyword" binding:"required"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code"`
	Details any    `json:"details,omitempty"`
}

// SuccessResponse 成功响应
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    any         `json:"data"`
	Message string      `json:"message"`
}