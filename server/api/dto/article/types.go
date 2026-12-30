package article

import "Noviterra/server/api/dto"

type ArchiveArticle struct {
	Title      string `json:"title" validate:"required,min=1,max=100"`
	Action     string `json:"action" validate:"required,min=1,max=10,oneof=publish update"` // 创建与更新
	ActionTime int64  `json:"action_time" validate:"required"`
}

type Article struct {
	PublisherID string   `json:"publisher_id" validate:"required,min=1,max=100"`
	ArticleID   int64    `json:"article_id" validate:"required,gt=0"`
	Title       string   `json:"title" validate:"required,min=1,max=100"`
	Content     string   `json:"content" validate:"required,min=1"`
	Cover       string   `json:"cover" validate:"required,min=1,max=50"`
	Tags        []string `json:"tags" validate:"required,min=1,max=5,dive,required,min=1,max=20"`
	Information string   `json:"information" validate:"required,min=1,max=200"`
	Status      int      `json:"status"` // 0:草稿 1:已发布 2:私密 3:删除
	CreatedAt   string   `json:"created_at" validate:"required,timeformat=2006-01-02 15:04:05"`
	UpdatedAt   string   `json:"updated_at" validate:"required,timeformat=2006-01-02 15:04:05"`
}

type ArticleList struct {
	ArticleID   int64    `json:"article_id" validate:"required,gt=0"`
	PublisherID string   `json:"publisher_id" validate:"required,min=1,max=100"`
	Title       string   `json:"title" validate:"required,min=1,max=100"`
	Cover       string   `json:"cover" validate:"required,min=1,max=50"`
	Category    string   `json:"category" validate:"required,oneof=学习 生活 游戏 阅读 分享"`
	Tags        []string `json:"tags" validate:"required,min=1,max=5,dive,required,min=1,max=20"`
	Information string   `json:"information" validate:"required,min=1,max=200"`
	CreatedAt   int64    `json:"created_at" validate:"required,timeformat=2006-01-02 15:04:05"`
}

type DeleteArticleRequest struct {
	ArticleID int64 `json:"article_id" validate:"required,gt=0"`
}

type GetArchiveResponse struct {
	ArticleList []ArchiveArticle `json:"article_list" validate:"required"`
	Resp        Response         `json:"response"`
}

type GetArticleDetailRequest struct {
	ArticleID int64 `uri:"article" json:"article_id" validate:"required,gt=0"`
}

type GetArticleDetailResponse struct {
	Article Article  `json:"article"`
	Resp    Response `json:"response"`
}

type GetArticleListRequest struct {
	Page     int    `form:"page" json:"page" validate:"required,min=1"`
	PageSize int    `form:"page_size" json:"page_size" validate:"required,min=5,max=15"`
	Category string `form:"category" json:"category" validate:"omitempty,oneof=学习 生活 游戏 阅读 分享"`
	Tag      string `form:"tag" json:"tag" validate:"omitempty,max=20"`
	Sort     string `form:"sort" json:"sort" validate:"omitempty,oneof=latest oldest"`
}

type GetArticleListResponse struct {
	ArticlesList []ArticleList `json:"articles_list"`
	TotalCount   int64         `json:"total_count"`
	Resp         Response      `json:"response"`
}

type GetUserLikeCollectListRequest struct {
	UserID   string `form:"user_id" json:"user_id" validate:"required,min=1,max=100"`
	Page     int    `form:"page" json:"page" validate:"required,min=1"`
	PageSize int    `form:"page_size" json:"page_size" validate:"required,min=5,max=15"`
	Fields   string `form:"fields" json:"fields" validate:"omitempty,oneof=like collect"`
}

type GetUsersArticleListRequest struct {
	UserID   string `form:"user_id" json:"user_id" validate:"required,min=1,max=100"`
	Page     int    `form:"page" json:"page" validate:"required,min=1"`
	PageSize int    `form:"page_size" json:"page_size" validate:"required,min=5,max=15"`
}

type PublishArticleRequest struct {
	Title       string   `form:"title" json:"title" validate:"required,min=1,max=100"`
	Content     string   `form:"content" json:"content" validate:"required,min=1"`
	Category    string   `form:"category" json:"category" validate:"required,oneof=学习 生活 游戏 阅读 分享"`
	Cover       string   `form:"cover" json:"cover" validate:"required,min=1,max=50"`
	Tags        []string `form:"tags" json:"tags" validate:"required,min=1,max=5,dive,required,min=1,max=20"`
	Information string   `form:"information" json:"information" validate:"required,min=1,max=200"` // 作为一篇文章的总结or简短介绍
}

type PublishArticleResponse struct {
	Response
	ArticleID string `json:"article_id,omitempty"` // 雪花 ID 使用十进制字符串，避免 JavaScript 精度丢失
}

type Response = dto.Response

type SearchArticleRequest struct {
	Query    string `json:"query" validate:"required,min=1,max=20"`
	Page     int    `json:"page" validate:"required,min=1"`
	PageSize int    `json:"page_size" validate:"required,min=5,max=15"`
	Category string `form:"category" json:"category" validate:"omitempty,oneof=学习 生活 游戏 阅读 分享"`
	Tag      string `json:"tag" validate:"omitempty,max=20"`
	Sort     string `json:"sort" validate:"omitempty,oneof=latest oldest"`
}

type SearchArticleResponse struct {
	ArticlesList []ArticleList `json:"articles_list"`
	TotalCount   int64         `json:"total_count"`
	Resp         Response      `json:"response"`
}

type UpdateArticleRequest struct {
	ArticleID   int64    `json:"article_id" validate:"required,gt=0"`
	Title       string   `json:"title" validate:"omitempty,min=1,max=100"`
	Content     string   `json:"content" validate:"omitempty,min=1"`
	Category    string   `form:"category" json:"category" validate:"omitempty,oneof=学习 生活 游戏 阅读 分享"`
	Cover       string   `json:"cover" validate:"omitempty,min=1,max=50"`
	Tags        []string `json:"tags" validate:"omitempty,min=1,max=5,dive,required,min=1,max=20"`
	Information string   `json:"information" validate:"omitempty,min=1,max=200"`
}
