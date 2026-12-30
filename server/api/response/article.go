package response

import (
	"net/http"
	"strconv"

	types "Noviterra/server/api/dto/article"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/rpc/article/types/articlerpc"

	"github.com/gin-gonic/gin"
)

func PublishArticle(c *gin.Context, id int64) {
	write(c, http.StatusOK, types.PublishArticleResponse{
		ArticleID: strconv.FormatInt(id, 10),
		Response:  success("文章发布成功！"),
	})
}

func FailPublishArticle(c *gin.Context, msg string, status, code int) {
	write(c, status, types.PublishArticleResponse{
		Response: result(msg, status, code),
	})
}

func Archive(c *gin.Context, rep *articlerpc.GetArchiveResponse) {
	resp := new(types.GetArchiveResponse)

	resp.Resp = success("归档加载完成！")

	// 数据映射
	articles := make([]types.ArchiveArticle, 0, len(rep.Archives))
	for _, archive := range rep.Archives {
		articles = append(articles, types.ArchiveArticle{
			Title:      archive.Title,
			Action:     archive.Action,
			ActionTime: archive.Time,
		})
	}

	resp.ArticleList = articles

	write(c, http.StatusOK, resp)
}

func FailArchive(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.GetArchiveResponse{
		Resp: result(msg, status, code),
	})
}

func ArticleList(c *gin.Context, rep *articlerpc.GetArticleListResponse, message string) {
	write(c, http.StatusOK, types.GetArticleListResponse{
		ArticlesList: articleItems(rep.Articles),
		TotalCount:   rep.TotalCount,
		Resp:         result(message, int(rep.Resp.Status), int(rep.Resp.Code)),
	})
}

func FailArticleList(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.GetArticleListResponse{
		Resp: result(msg, status, code),
	})
}

func articleItems(rows []*articlerpc.ArticleList) []types.ArticleList {
	items := make([]types.ArticleList, 0, len(rows))
	for _, row := range rows {
		items = append(items, types.ArticleList{
			ArticleID:   row.ArticleID,
			PublisherID: row.PublisherID,
			Title:       row.Title,
			Cover:       row.Cover,
			Category:    row.Category,
			Tags:        row.Tags,
			Information: row.Information,
			CreatedAt:   row.CreatedAt,
		})
	}

	return items
}

func SearchArticle(c *gin.Context, rep *articlerpc.SearchArticleResponse) {
	write(c, http.StatusOK, types.SearchArticleResponse{
		ArticlesList: articleItems(rep.Articles),
		TotalCount:   rep.TotalCount,
		Resp:         success("搜索完成！"),
	})
}

func FailSearchArticle(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.SearchArticleResponse{
		Resp: result(msg, status, code),
	})
}

func ArticleDetail(c *gin.Context, rep *articlerpc.GetArticleDetailResponse) {
	item := rep.A
	utils := common.NewCommonUtils()

	write(c, http.StatusOK, types.GetArticleDetailResponse{
		Article: types.Article{
			ArticleID:   item.ArticleID,
			PublisherID: item.PublisherID,
			Status:      int(item.Status),
			Title:       item.Title,
			Cover:       item.Cover,
			Content:     item.Content,
			Information: item.Information,
			Tags:        item.Tags,
			CreatedAt:   utils.ToStringTime(item.CreatedAt),
			UpdatedAt:   utils.ToStringTime(item.UpdatedAt),
		},
		Resp: success("文章加载完成！"),
	})
}

func FailArticleDetail(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.GetArticleDetailResponse{
		Resp: result(msg, status, code),
	})
}
