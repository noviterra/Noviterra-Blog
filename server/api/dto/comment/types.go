package comment

import "Noviterra/server/api/dto"

type ArticleComment struct {
	Address   int64  `json:"root" validate:"required,gt=10"`
	ParentID  int64  `json:"parent_id" validate:"gte=0"` // 评论的唯一标识 评论的唯一ID
	SpeakerID string `json:"speaker_id" validate:"required,min=6,max=10"`
	Content   string `json:"comment" validate:"required,min=1,max=200"`
}

type ArticleInteraction struct {
	ArticleID    int64 `json:"article_id"`
	Liked        bool  `json:"liked"`
	Collected    bool  `json:"collected"`
	LikeCount    int64 `json:"like_count"`
	CollectCount int64 `json:"collect_count"`
	ViewCount    int64 `json:"view_count"`
	Err          bool  `json:"err"`
}

type CollectArticleRequest struct {
	ArticleID int64  `json:"article_id" validate:"gt=10"`
	Action    string `json:"action" validate:"required,oneof=collect uncollect"`
}

type CommentAdminInfo struct {
	CommentID int64  `json:"comment_id"`
	Address   int64  `json:"address"`
	ParentID  int64  `json:"parent_id"`
	RootID    int64  `json:"root_id"`
	SpeakerID string `json:"speaker_id"`
	Content   string `json:"content"`
	Status    int    `json:"status"`
	CreatedAt int64  `json:"created_at"`
}

type CommentArticleRequest struct {
	Comment ArticleComment `json:"comment" validate:"required"`
}

type CommentInfo struct {
	CommentID     int64  `json:"comment_id"`
	SpeakerID     string `json:"speaker_id"`
	SpeakerName   string `json:"speaker_name"`
	SpeakerAvatar string `json:"speaker_avatar"`
	Content       string `json:"content"`
	SpeakTime     int64  `json:"speak_time"`
	Count         int64  `json:"count"`
}

type DeleteCommentRequest struct {
	ID int64 `uri:"id" validate:"gt=0"`
}

type GetArticleInteractionRequest struct {
	ArticleID int64 `uri:"id" json:"article_id" validate:"required,gt=0"`
}

type GetArticleInteractionResponse struct {
	LoggedIn           bool               `json:"logged_in"`
	ArticleInteraction ArticleInteraction `json:"articleInteraction"`
	Resp               Response           `json:"response"`
}

type GetArticleListInteractionRequest struct {
	ArticleIDs []int64 `json:"article_ids" validate:"required"`
}

type GetArticleListInteractionResponse struct {
	Logined             bool                 `json:"logined"`
	ArticleInteractions []ArticleInteraction `json:"articleInteractions"`
	Resp                Response             `json:"response"`
}

type GetCommentAdminListRequest struct {
	Page     int `form:"page,default=1" validate:"min=1,max=1000000"`
	PageSize int `form:"page_size,default=20" validate:"min=1,max=100"`
}

type GetCommentAdminListResponse struct {
	Comments   []CommentAdminInfo `json:"comments"`
	TotalCount int64              `json:"total_count"`
	Resp       Response           `json:"response"`
}

type GetTopCommentRequest struct {
	Address int64 `json:"address" validate:"required,gt=10"`
}

type GetTopCommentResponse struct {
	Comments []CommentInfo `json:"comments"`
	Resp     Response      `json:"response"`
}

type GetTreeCommentRequest struct {
	CommentID int64 `json:"comment_id" validate:"gt=10"`
}

type GetTreeCommentResponse struct {
	Comments []TreeCommentInfo `json:"comments"`
	Resp     Response          `json:"response"`
}

type LikeArticleRequest struct {
	ArticleID int64  `json:"article_id" validate:"gt=10"`
	Action    string `json:"action" validate:"required,oneof=like unlike"`
}

type Response = dto.Response

type TreeCommentInfo struct {
	CommentID     int64  `json:"comment_id"`
	ParentID      int64  `json:"parent_id"`
	SpeakerID     string `json:"speaker_id"`
	SpeakerName   string `json:"speaker_name"`
	SpeakerAvatar string `json:"speaker_avatar"`
	Content       string `json:"content"`
	SpeakTime     int64  `json:"speak_time"`
}
