package response

import (
	"net/http"

	types "Noviterra/server/api/dto/notice"
	"Noviterra/server/rpc/notice/types/noticerpc"

	"github.com/gin-gonic/gin"
)

func AllNotice(c *gin.Context, rep *noticerpc.GetAllNoticeResponse) {
	resp := new(types.GetAllNoticeResponse)

	notices := make([]types.NoticeAdmin, 0, len(rep.GetNotices()))
	for _, notice := range rep.GetNotices() {
		notices = append(notices, types.NoticeAdmin{
			ID:        notice.GetID(),
			Publisher: notice.GetPublisher(),
			Title:     notice.GetTitle(),
			Message:   notice.GetMessage(),
			CreatedAt: notice.GetCreatedAt(),
		})
	}

	resp.Notices = notices
	resp.Total = rep.Total

	resp.Resp = success("公告加载完成！")

	write(c, http.StatusOK, resp)
}

func FailAllNotice(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.GetAllNoticeResponse{
		Resp: result("公告加载失败："+msg, status, code),
	})
}

func Notice(c *gin.Context, rep *noticerpc.GetNoticeResponse) {
	resp := new(types.GetNoticeResponse)

	for _, notice := range rep.Notices {
		resp.Notices = append(resp.Notices, types.Notice{
			Title:       notice.Title,
			Message:     notice.Message,
			CreatedTime: notice.CreatedAt,
			Publisher:   notice.Publisher,
		})
	}

	resp.Resp = success("公告加载完成！")

	write(c, http.StatusOK, resp)
}

func FailNotice(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.GetNoticeResponse{
		Resp: result("公告加载失败："+msg, status, code),
	})
}
