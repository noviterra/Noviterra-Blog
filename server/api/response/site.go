package response

import (
	"net/http"

	types "Noviterra/server/api/dto/site"
	"Noviterra/server/rpc/site/types/siterpc"

	"github.com/gin-gonic/gin"
)

func SubscriptionStatus(c *gin.Context, rep *siterpc.GetSubscriptionStatusResponse) {
	write(c, http.StatusOK, types.GetSubscriptionStatusResponse{
		Email:         rep.GetEmail(),
		Subscribed:    rep.GetSubscribed(),
		PrivacyNotice: rep.GetPrivacyNotice(),
		Resp:          success(rep.GetResp().GetMessage()),
	})
}

func FailSubscriptionStatus(c *gin.Context, msg string, status, code int) {
	write(c, status, types.GetSubscriptionStatusResponse{
		Resp: result(msg, status, code),
	})
}

func FriendLinkAdminList(c *gin.Context, rep *siterpc.FriendLinkAdminListResponse, message string) {
	resp := new(types.FriendLinkAdminListResponse)

	links := make([]types.FriendLinkAdmin, 0, len(rep.GetFriendLinks()))
	for _, link := range rep.GetFriendLinks() {
		links = append(links, types.FriendLinkAdmin{
			ID:              link.GetID(),
			Link:            link.GetLink(),
			LinkName:        link.GetLinkName(),
			LinkLogo:        link.GetLinkLogo(),
			SelfInformation: link.GetSelfInformation(),
			Applicant:       link.GetApplicant(),
			Email:           link.GetEmail(),
			Status:          int(link.GetStatus()),
			CreatedAt:       link.GetCreatedAt(),
		})
	}

	resp.FriendLinks = links

	resp.Resp = success(message)

	write(c, http.StatusOK, resp)
}

func FailFriendLinkAdminList(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.FriendLinkAdminListResponse{
		FriendLinks: []types.FriendLinkAdmin{},
		Resp:        result(msg, status, code),
	})
}

func Subscription(c *gin.Context, rep *siterpc.SubscriptionResponse) {
	write(c, http.StatusOK, types.SubscriptionResponse{
		Subscribed:    rep.GetSubscribed(),
		Changed:       rep.GetChanged(),
		PrivacyNotice: rep.GetPrivacyNotice(),
		Resp:          success(rep.GetResp().GetMessage()),
	})
}

func FailSubscription(c *gin.Context, msg string, status, code int) {
	write(c, status, types.SubscriptionResponse{
		Resp: result(msg, status, code),
	})
}

func FriendLink(c *gin.Context, rep *siterpc.GetFriendLinkListResponse) {
	resp := new(types.GetFriendLinkResponse)

	links := make([]types.FriendLink, 0, len(rep.GetFriendLinks()))
	for _, link := range rep.GetFriendLinks() {
		links = append(links, types.FriendLink{
			Link:            link.GetLink(),
			LinkName:        link.GetLinkName(),
			LinkLogo:        link.GetLinkLogo(),
			SelfInformation: link.GetSelfInformation(),
			Status:          int(link.GetStatus()),
		})
	}

	resp.FriendLinks = links

	resp.Resp = success("友链列表获取成功")

	write(c, resp.Resp.Status, resp)
}

func FailFriendLink(c *gin.Context, msg string, status, code int) {
	write(c, status, types.GetFriendLinkResponse{
		FriendLinks: []types.FriendLink{},
		Resp:        result(msg, status, code),
	})
}

func AboutData(c *gin.Context, rep *siterpc.AboutDataResponse) {
	write(c, http.StatusOK, types.GetAboutDataResponse{
		Field:       rep.AboutData.Field,
		Information: rep.AboutData.Information,
		Title:       rep.AboutData.Title,
		Content:     rep.AboutData.Content,
		Resp:        success("数据加载完成！"),
	})
}

func FailAboutData(c *gin.Context, msg string, status, code int) {
	write(c, status, types.GetAboutDataResponse{
		Resp: result(msg, status, code),
	})
}
