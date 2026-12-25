package response

import (
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
)

type CommentResponse struct {
}

func NewCommentResponse() *CommentResponse {
	return &CommentResponse{}
}

func (cr *CommentResponse) SuccessResponse(resp *commentrpc.Response, msg string) (*commentrpc.Response, error) {
	if resp == nil {
		resp = new(commentrpc.Response)
	}
	resp.Status = errcode.RequestSuccess
	resp.Code = errcode.Success
	resp.Message = msg

	return resp, nil
}

func (cr *CommentResponse) FailResponse(resp *commentrpc.Response, msg string, status int32, code int64) (*commentrpc.Response, error) {
	if resp == nil {
		resp = new(commentrpc.Response)
	}
	resp.Status = status
	resp.Code = code
	resp.Message = msg

	return resp, nil
}

func (cr *CommentResponse) FailResponseWithErr(resp *commentrpc.Response, err error) (*commentrpc.Response, error) {
	if resp == nil {
		resp = new(commentrpc.Response)
	}

	return resp, err
}

func (cr *CommentResponse) FailGetTopCommentResponseWithErr(resp *commentrpc.GetTopCommentResponse,
	err error) (*commentrpc.GetTopCommentResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetTopCommentResponse)
	}

	return resp, err
}

func (cr *CommentResponse) FailGetTopCommentResponse(resp *commentrpc.GetTopCommentResponse,
	msg string, status int32, code int64) (*commentrpc.GetTopCommentResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetTopCommentResponse)
	}

	resp.Comments = nil
	resp.Resp = &commentrpc.Response{
		Message: msg,
		Status:  status,
		Code:    code,
	}

	return resp, nil
}

func (cr *CommentResponse) SuccessGetTopCommentResponseDataNil(resp *commentrpc.GetTopCommentResponse) (*commentrpc.GetTopCommentResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetTopCommentResponse)
	}
	resp.Comments = []*commentrpc.CommentInfo{}
	resp.Resp = &commentrpc.Response{
		Message: "评论加载完成！",
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
	}

	return resp, nil
}

func (cr *CommentResponse) SuccessGetTopCommentResponse(resp *commentrpc.GetTopCommentResponse,
	topComments []model.TopCommentNode,
	speakers map[string]model.CommentSpeaker,
	loginStatus bool) (*commentrpc.GetTopCommentResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetTopCommentResponse)
	}

	if len(topComments) == 0 || len(speakers) == 0 {
		resp.Comments = []*commentrpc.CommentInfo{}
	} else {
		for _, comment := range topComments {
			speakerID := comment.SpeakerID
			speaker, ok := speakers[speakerID]
			if !ok {
				continue
			}

			resp.Comments = append(resp.Comments, &commentrpc.CommentInfo{
				CommentID:     comment.CommentID,
				SpeakerID:     speakerID,
				SpeakerName:   speaker.Name,
				SpeakerAvatar: speaker.Avatar,
				Content:       comment.Content,
				Count:         comment.Count,
				SpeakTime:     comment.CreatedAt.Unix(),
			})
		}
	}

	resp.Resp = &commentrpc.Response{
		Message: "评论加载完成！",
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
	}

	return resp, nil
}

func (cr *CommentResponse) SuccessCommentResponse(resp *commentrpc.CommentResponse,
	commentID int64) (*commentrpc.CommentResponse, error) {
	if resp == nil {
		resp = new(commentrpc.CommentResponse)
	}
	resp.CommentID = commentID
	resp.Resp = &commentrpc.Response{
		Message: "评论成功！",
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
	}
	return resp, nil
}

func (cr *CommentResponse) FailCommentResponse(resp *commentrpc.CommentResponse,
	msg string, status int32, code int64) (*commentrpc.CommentResponse, error) {
	if resp == nil {
		resp = new(commentrpc.CommentResponse)
	}
	resp.CommentID = 0
	resp.Resp = &commentrpc.Response{
		Message: msg,
		Status:  status,
		Code:    code,
	}
	return resp, nil
}

func (cr *CommentResponse) FailCommentResponseWithErr(resp *commentrpc.CommentResponse,
	err error) (*commentrpc.CommentResponse, error) {
	if resp == nil {
		resp = new(commentrpc.CommentResponse)
	}

	return resp, err
}

func (cr *CommentResponse) SuccessGetTreeResponse(resp *commentrpc.GetTreeCommentResponse,
	comments []model.CommentNode,
	speakers map[string]model.CommentSpeaker,
	loginStatus bool) (*commentrpc.GetTreeCommentResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetTreeCommentResponse)
	}
	if len(comments) == 0 || len(speakers) == 0 {
		resp.Comments = []*commentrpc.TreeCommentInfo{}
	} else {
		// 展开评论时一次返回整棵评论森林，前端负责分批展示。
		for _, comment := range comments {
			speakerID := comment.SpeakerID
			speaker, ok := speakers[speakerID]
			if !ok {
				continue
			}

			resp.Comments = append(resp.Comments, &commentrpc.TreeCommentInfo{
				CommentID:     comment.CommentID,
				ParentID:      comment.ParentID,
				SpeakerID:     speakerID,
				SpeakerName:   speaker.Name,
				SpeakerAvatar: speaker.Avatar,
				Content:       comment.Content,
				SpeakTime:     comment.CreatedAt.Unix(),
			})
		}
	}
	resp.Resp = &commentrpc.Response{
		Message: "评论加载完成！",
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
	}

	return resp, nil
}

func (cr *CommentResponse) FailGetTreeResponse(resp *commentrpc.GetTreeCommentResponse,
	msg string, status int32, code int64) (*commentrpc.GetTreeCommentResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetTreeCommentResponse)
	}
	resp.Comments = nil
	resp.Resp = &commentrpc.Response{
		Message: msg,
		Status:  status,
		Code:    code,
	}

	return resp, nil
}

func (cr *CommentResponse) FailGetTreeResponseWithErr(resp *commentrpc.GetTreeCommentResponse,
	err error) (*commentrpc.GetTreeCommentResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetTreeCommentResponse)
	}

	return resp, err
}

func (cr *CommentResponse) SuccessTreeResponseNoData(resp *commentrpc.GetTreeCommentResponse) (*commentrpc.GetTreeCommentResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetTreeCommentResponse)
	}
	resp.Comments = []*commentrpc.TreeCommentInfo{}
	resp.Resp = &commentrpc.Response{
		Message: "评论加载完成！",
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
	}

	return resp, nil
}

func (cr *CommentResponse) SuccessGetArticleListInteraction(resp *commentrpc.GetArticleListInteractionResponse,
	logined bool, datas []*commentrpc.ArticleInteraction) (*commentrpc.GetArticleListInteractionResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetArticleListInteractionResponse)
	}
	resp.Logined = logined

	if logined || len(datas) > 0 {
		for _, data := range datas {
			resp.ArticleInteractions = append(resp.ArticleInteractions, data)
		}
	}
	resp.Resp = &commentrpc.Response{
		Message: "数据加载完成！",
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
	}

	return resp, nil
}

func (cr *CommentResponse) FailGetArticleListInteraction(resp *commentrpc.GetArticleListInteractionResponse,
	msg string, status int32, code int64) (*commentrpc.GetArticleListInteractionResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetArticleListInteractionResponse)
	}

	resp.Resp = &commentrpc.Response{
		Message: msg,
		Status:  status,
		Code:    code,
	}

	return resp, nil
}

func (cr *CommentResponse) FailGetArticleListInteractionWithErr(resp *commentrpc.GetArticleListInteractionResponse,
	err error) (*commentrpc.GetArticleListInteractionResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetArticleListInteractionResponse)
	}

	return resp, err
}

func (cr *CommentResponse) SuccessGetArticleInteractionResponse(resp *commentrpc.GetArticleInteractionResponse,
	logined bool, data *commentrpc.ArticleInteraction) (*commentrpc.GetArticleInteractionResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetArticleInteractionResponse)
	}

	resp.LoggedIn = logined
	resp.ArticleInteraction = data

	resp.Resp = &commentrpc.Response{
		Message: "文章互动数据加载完成！",
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
	}

	return resp, nil
}

func (cr *CommentResponse) FailGetArticleInteractionResponse(resp *commentrpc.GetArticleInteractionResponse,
	msg string, status int32, code int64) (*commentrpc.GetArticleInteractionResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetArticleInteractionResponse)
	}

	resp.Resp = &commentrpc.Response{
		Message: msg,
		Status:  status,
		Code:    code,
	}

	return resp, nil
}

func (cr *CommentResponse) FailGetArticleInteractionResponseWithErr(resp *commentrpc.GetArticleInteractionResponse,
	err error) (*commentrpc.GetArticleInteractionResponse, error) {
	if resp == nil {
		resp = new(commentrpc.GetArticleInteractionResponse)
	}

	return resp, err
}
