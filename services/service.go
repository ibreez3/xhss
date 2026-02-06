package services

import (
	"context"
	"fmt"

	"github.com/go-rod/rod"
	"github.com/mattn/go-runewidth"
	"github.com/sirupsen/logrus"
	"github.com/ibreez3/xhs-go/xhs"
	"github.com/ibreez3/xhss/types"
	"github.com/ibreez3/xhss/utils"
)

// XiaohongshuService 小红书业务服务
type XiaohongshuService struct {
	client *xhs.XhsClient
}

// NewXiaohongshuService 创建小红书服务实例
func NewXiaohongshuService(browser *rod.Browser) *XiaohongshuService {
	client := xhs.New(browser)
	return &XiaohongshuService{
		client: client,
	}
}

// CheckLoginStatus 检查登录状态
func (s *XiaohongshuService) CheckLoginStatus(ctx context.Context) (*types.LoginStatusResponse, error) {
	isLoggedIn, err := s.client.CheckLoginStatus(ctx)
	if err != nil {
		return nil, err
	}

	response := &types.LoginStatusResponse{
		IsLoggedIn: isLoggedIn,
		Username:   "",
	}

	return response, nil
}

// GetLoginQrcode 获取登录的扫码二维码
func (s *XiaohongshuService) GetLoginQrcode(ctx context.Context) (*types.LoginQrcodeResponse, error) {
	img, loggedIn, err := s.client.GetLoginQrcode(ctx)
	if err != nil {
		return nil, err
	}

	timeout := "4m0s" // 4 minutes

	return &types.LoginQrcodeResponse{
		Timeout: func() string {
			if loggedIn {
				return "0s"
			}
			return timeout
		}(),
		Img:        img,
		IsLoggedIn: loggedIn,
	}, nil
}

// PublishContent 发布内容
func (s *XiaohongshuService) PublishContent(ctx context.Context, req *types.PublishRequest) (*types.PublishResponse, error) {
	// 验证标题长度
	if titleWidth := runewidth.StringWidth(req.Title); titleWidth > 40 {
		return nil, fmt.Errorf("标题长度超过限制")
	}

	// 处理图片：下载URL图片或使用本地路径
	imagePaths, err := utils.ProcessImages(req.Images)
	if err != nil {
		return nil, err
	}

	// 构建发布内容
	content := xhs.PublishImageContent{
		Title:      req.Title,
		Content:    req.Content,
		Tags:       req.Tags,
		ImagePaths: imagePaths,
	}

	// 执行发布
	if err := s.client.PublishImage(ctx, content); err != nil {
		logrus.Errorf("发布内容失败: title=%s %v", content.Title, err)
		return nil, err
	}

	response := &types.PublishResponse{
		Title:   req.Title,
		Content: req.Content,
		Images:  len(imagePaths),
		Status:  "发布完成",
	}

	return response, nil
}

// PublishVideo 发布视频（本地文件）
func (s *XiaohongshuService) PublishVideo(ctx context.Context, req *types.PublishVideoRequest) (*types.PublishVideoResponse, error) {
	// 标题长度校验
	if titleWidth := runewidth.StringWidth(req.Title); titleWidth > 40 {
		return nil, fmt.Errorf("标题长度超过限制")
	}

	// 本地视频文件校验
	if req.Video == "" {
		return nil, fmt.Errorf("必须提供本地视频文件")
	}

	// 构建发布内容
	content := xhs.PublishVideoContent{
		Title:     req.Title,
		Content:   req.Content,
		Tags:      req.Tags,
		VideoPath: req.Video,
	}

	// 执行发布
	if err := s.client.PublishVideo(ctx, content); err != nil {
		return nil, err
	}

	resp := &types.PublishVideoResponse{
		Title:   req.Title,
		Content: req.Content,
		Video:   req.Video,
		Status:  "发布完成",
	}
	return resp, nil
}

// ListFeeds 获取Feeds列表
func (s *XiaohongshuService) ListFeeds(ctx context.Context) (*types.FeedsListResponse, error) {
	// 获取 Feeds 列表
	feeds, err := s.client.GetFeedsList(ctx)
	if err != nil {
		logrus.Errorf("获取 Feeds 列表失败: %v", err)
		return nil, err
	}

	response := &types.FeedsListResponse{
		Feeds: feeds,
		Count: len(feeds),
	}

	return response, nil
}

func (s *XiaohongshuService) SearchFeeds(ctx context.Context, keyword string) (*types.FeedsListResponse, error) {
	feeds, err := s.client.SearchFeeds(ctx, keyword)
	if err != nil {
		return nil, err
	}

	response := &types.FeedsListResponse{
		Feeds: feeds,
		Count: len(feeds),
	}

	return response, nil
}

// GetFeedDetail 获取Feed详情
func (s *XiaohongshuService) GetFeedDetail(ctx context.Context, feedID, xsecToken string, loadAllComments bool) (*types.FeedDetailResponse, error) {
	config := xhs.DefaultCommentLoadConfig()
	result, err := s.client.GetFeedDetail(ctx, feedID, xsecToken, loadAllComments, config)
	if err != nil {
		return nil, err
	}

	response := &types.FeedDetailResponse{
		FeedID: feedID,
		Data:   result,
	}

	return response, nil
}

// GetFeedDetailWithConfig 使用配置获取Feed详情
func (s *XiaohongshuService) GetFeedDetailWithConfig(ctx context.Context, feedID, xsecToken string, loadAllComments bool, config xhs.CommentLoadConfig) (*types.FeedDetailResponse, error) {
	result, err := s.client.GetFeedDetail(ctx, feedID, xsecToken, loadAllComments, config)
	if err != nil {
		return nil, err
	}

	response := &types.FeedDetailResponse{
		FeedID: feedID,
		Data:   result,
	}

	return response, nil
}

// UserProfile 获取用户信息
func (s *XiaohongshuService) UserProfile(ctx context.Context, userID, xsecToken string) (*types.UserProfileResponse, error) {
	result, err := s.client.GetUserProfile(ctx, userID, xsecToken)
	if err != nil {
		return nil, err
	}

	response := &types.UserProfileResponse{
		UserBasicInfo: result.UserBasicInfo,
		Interactions:  result.Interactions,
		Feeds:         result.Feeds,
	}

	return response, nil
}

// PostCommentToFeed 发表评论到Feed
func (s *XiaohongshuService) PostCommentToFeed(ctx context.Context, feedID, xsecToken, content string) (*types.PostCommentResponse, error) {
	if err := s.client.PostComment(ctx, feedID, xsecToken, content); err != nil {
		return nil, err
	}

	return &types.PostCommentResponse{FeedID: feedID, Success: true, Message: "评论发表成功"}, nil
}

// LikeFeed 点赞笔记
func (s *XiaohongshuService) LikeFeed(ctx context.Context, feedID, xsecToken string) (*types.ActionResult, error) {
	if err := s.client.LikeFeed(ctx, feedID, xsecToken); err != nil {
		return nil, err
	}
	return &types.ActionResult{FeedID: feedID, Success: true, Message: "点赞成功或已点赞"}, nil
}

// UnlikeFeed 取消点赞笔记
func (s *XiaohongshuService) UnlikeFeed(ctx context.Context, feedID, xsecToken string) (*types.ActionResult, error) {
	if err := s.client.UnlikeFeed(ctx, feedID, xsecToken); err != nil {
		return nil, err
	}
	return &types.ActionResult{FeedID: feedID, Success: true, Message: "取消点赞成功或未点赞"}, nil
}

// FavoriteFeed 收藏笔记
func (s *XiaohongshuService) FavoriteFeed(ctx context.Context, feedID, xsecToken string) (*types.ActionResult, error) {
	if err := s.client.FavoriteFeed(ctx, feedID, xsecToken); err != nil {
		return nil, err
	}
	return &types.ActionResult{FeedID: feedID, Success: true, Message: "收藏成功或已收藏"}, nil
}

// UnfavoriteFeed 取消收藏笔记
func (s *XiaohongshuService) UnfavoriteFeed(ctx context.Context, feedID, xsecToken string) (*types.ActionResult, error) {
	if err := s.client.UnfavoriteFeed(ctx, feedID, xsecToken); err != nil {
		return nil, err
	}
	return &types.ActionResult{FeedID: feedID, Success: true, Message: "取消收藏成功或未收藏"}, nil
}

// ReplyCommentToFeed 回复指定评论
func (s *XiaohongshuService) ReplyCommentToFeed(ctx context.Context, feedID, xsecToken, commentID, userID, content string) (*types.ReplyCommentResponse, error) {
	if err := s.client.ReplyToComment(ctx, feedID, xsecToken, commentID, userID, content); err != nil {
		return nil, err
	}

	return &types.ReplyCommentResponse{
		FeedID:          feedID,
		TargetCommentID: commentID,
		TargetUserID:    userID,
		Success:         true,
		Message:         "评论回复成功",
	}, nil
}

// GetMyProfile 获取当前登录用户的个人信息
func (s *XiaohongshuService) GetMyProfile(ctx context.Context) (*types.UserProfileResponse, error) {
	result, err := s.client.GetMyProfile(ctx)
	if err != nil {
		return nil, err
	}

	response := &types.UserProfileResponse{
		UserBasicInfo: result.UserBasicInfo,
		Interactions:  result.Interactions,
		Feeds:         result.Feeds,
	}

	return response, nil
}

// DeleteCookies 删除 cookies 文件，用于登录重置
func (s *XiaohongshuService) DeleteCookies(ctx context.Context) error {
	// TODO: 实现删除cookies逻辑
	return nil
}