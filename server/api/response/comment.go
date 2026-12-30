package response

import (
	"net/http"

	types "Noviterra/server/api/dto/comment"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/comment/types/commentrpc"

	"github.com/gin-gonic/gin"
)

func CommentAdminList(c *gin.Context, rep *commentrpc.GetCommentAdminListResponse) {
	resp := new(types.GetCommentAdminListResponse)

	resp.Resp = mapCommentRPCResponse(rep.GetResp())
	if resp.Resp.Code != errcode.Success {
		resp.Comments = []types.CommentAdminInfo{}
		write(c, http.StatusOK, resp)
		return
	}

	resp.TotalCount = rep.GetTotalCount()
	resp.Comments = make([]types.CommentAdminInfo, 0, len(rep.GetComments()))
	for _, row := range rep.GetComments() {
		resp.Comments = append(resp.Comments, types.CommentAdminInfo{
			CommentID: row.GetCommentID(),
			Address:   row.GetAddress(),
			ParentID:  row.GetParentID(),
			RootID:    row.GetRootID(),
			SpeakerID: row.GetSpeakerID(),
			Content:   row.GetContent(),
			Status:    int(row.GetStatus()),
			CreatedAt: row.GetCreatedAt(),
		})
	}

	write(c, http.StatusOK, resp)
}

func FailCommentAdminList(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.GetCommentAdminListResponse{
		Comments: []types.CommentAdminInfo{},
		Resp:     result(msg, status, code),
	})
}

func mapCommentRPCResponse(rep *commentrpc.Response) types.Response {
	if rep == nil {
		return result("评论服务响应为空", errcode.InternalError, errcode.Failed)
	}

	return result(rep.GetMessage(), int(rep.GetStatus()), int(rep.GetCode()))
}

func ArticleListInteraction(c *gin.Context, rep *commentrpc.GetArticleListInteractionResponse) {
	resp := new(types.GetArticleListInteractionResponse)

	resp.Logined = rep.Logined

	for _, articleInteraction := range rep.ArticleInteractions {
		resp.ArticleInteractions = append(resp.ArticleInteractions, types.ArticleInteraction{
			ArticleID:    articleInteraction.ArticleID,
			Liked:        articleInteraction.Liked,
			Collected:    articleInteraction.Collected,
			LikeCount:    articleInteraction.LikeCount,
			CollectCount: articleInteraction.CollectCount,
			ViewCount:    articleInteraction.ViewCount,
			Err:          articleInteraction.Err,
		})
	}

	resp.Resp = success("数据加载完成！")

	write(c, http.StatusOK, resp)
}

func FailArticleListInteraction(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.GetArticleListInteractionResponse{
		Resp: result(msg, status, code),
	})
}

func TopComment(c *gin.Context, rep *commentrpc.GetTopCommentResponse) {
	resp := new(types.GetTopCommentResponse)

	resp.Comments = make([]types.CommentInfo, 0, len(rep.Comments))
	for _, commentInfo := range rep.Comments {
		resp.Comments = append(resp.Comments, types.CommentInfo{
			CommentID:     commentInfo.CommentID,
			SpeakerID:     commentInfo.GetSpeakerID(),
			SpeakerName:   commentInfo.SpeakerName,
			SpeakerAvatar: commentInfo.SpeakerAvatar,
			Content:       commentInfo.Content,
			SpeakTime:     commentInfo.SpeakTime,
			Count:         commentInfo.Count,
		})
	}

	resp.Resp = mapCommentRPCResponse(rep.Resp)

	write(c, http.StatusOK, resp)
}

func FailTopComment(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.GetTopCommentResponse{
		Resp: result(msg, status, code),
	})
}

func TreeComment(c *gin.Context, rep *commentrpc.GetTreeCommentResponse) {
	resp := new(types.GetTreeCommentResponse)

	resp.Comments = make([]types.TreeCommentInfo, 0, len(rep.Comments))
	for _, comment := range rep.Comments {
		resp.Comments = append(resp.Comments, types.TreeCommentInfo{
			CommentID:     comment.CommentID,
			ParentID:      comment.ParentID,
			SpeakerID:     comment.GetSpeakerID(),
			SpeakerName:   comment.SpeakerName,
			SpeakerAvatar: comment.SpeakerAvatar,
			Content:       comment.Content,
			SpeakTime:     comment.SpeakTime,
		})
	}

	resp.Resp = mapCommentRPCResponse(rep.Resp)

	write(c, http.StatusOK, resp)
}

func FailTreeComment(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.GetTreeCommentResponse{
		Resp: result(msg, status, code),
	})
}

func ArticleInteraction(c *gin.Context, rep *commentrpc.GetArticleInteractionResponse) {
	item := rep.GetArticleInteraction()

	write(c, http.StatusOK, types.GetArticleInteractionResponse{
		ArticleInteraction: types.ArticleInteraction{
			ArticleID:    item.GetArticleID(),
			Liked:        item.GetLiked(),
			Collected:    item.GetCollected(),
			LikeCount:    item.GetLikeCount(),
			CollectCount: item.GetCollectCount(),
			ViewCount:    item.GetViewCount(),
			Err:          item.GetErr(),
		},
		LoggedIn: rep.GetLoggedIn(),
		Resp:     success("数据加载完成！"),
	})
}

func FailArticleInteraction(c *gin.Context, msg string, status, code int) {
	write(c, status, types.GetArticleInteractionResponse{
		Resp: result(msg, status, code),
	})
}
