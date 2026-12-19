package response

import (
	"Noviterra/server/app/model"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"
)

type SiteResponse struct {
}

func NewSiteResponse() *SiteResponse {
	return &SiteResponse{}
}

// SuccessResponse 封装基础Response响应并返回
func (sr *SiteResponse) SuccessResponse(resp *siterpc.Response, msg string) (*siterpc.Response, error) {
	if resp == nil {
		resp = new(siterpc.Response)
	}
	resp.Status = errcode.RequestSuccess
	resp.Code = errcode.Success
	resp.Message = msg

	return resp, nil
}

// FailResponse 返回错误提示而非错误本身
func (sr *SiteResponse) FailResponse(resp *siterpc.Response,
	msg string, status int32, code int64) (*siterpc.Response, error) {
	if resp == nil {
		resp = new(siterpc.Response)
	}
	resp.Status = status
	resp.Code = code
	resp.Message = msg

	return resp, nil
}

// FailResponseWithErr 返回错误本身 rpc层返回error api层不会收到结构体中的内容
func (sr *SiteResponse) FailResponseWithErr(resp *siterpc.Response, err error) (*siterpc.Response, error) {
	if resp == nil {
		resp = new(siterpc.Response)
	}

	return resp, err
}

// SuccessGetFriendLinkListResponse 封装GetFriendLinkListResponse 友链在此完成结构转换
func (sr *SiteResponse) SuccessGetFriendLinkListResponse(resp *siterpc.GetFriendLinkListResponse,
	msg string, links []model.FriendLink) (*siterpc.GetFriendLinkListResponse, error) {
	if resp == nil {
		resp = new(siterpc.GetFriendLinkListResponse)
	}

	resp.FriendLinks = make([]*siterpc.FriendLink, 0, len(links))
	for _, link := range links {
		resp.FriendLinks = append(resp.FriendLinks, &siterpc.FriendLink{
			Link:            link.Link,
			LinkName:        link.LinkName,
			SelfInformation: link.Information,
			LinkLogo:        link.LinkLogo,
			Status:          int32(link.Status),
		})
	}

	resp.Resp = &siterpc.Response{
		Message: msg,
		Code:    errcode.Success,
		Status:  errcode.RequestSuccess,
	}

	return resp, nil
}

// FailGetFriendLinkListResponse 不携带err
func (sr *SiteResponse) FailGetFriendLinkListResponse(resp *siterpc.GetFriendLinkListResponse,
	msg string, status int32, code int64) (*siterpc.GetFriendLinkListResponse, error) {
	if resp == nil {
		resp = new(siterpc.GetFriendLinkListResponse)
	}

	resp.FriendLinks = nil
	resp.Resp = &siterpc.Response{
		Message: msg,
		Code:    code,
		Status:  status,
	}

	return resp, nil
}

// FailGetFriendLinkListResponseWithErr 携带err
func (sr *SiteResponse) FailGetFriendLinkListResponseWithErr(resp *siterpc.GetFriendLinkListResponse,
	err error) (*siterpc.GetFriendLinkListResponse, error) {
	if resp == nil {
		resp = new(siterpc.GetFriendLinkListResponse)
	}

	return resp, err
}

// SuccessFriendLinkAdminListResponse 封装FriendLinkAdminListResponse 后台友链列表与待审列表共用
func (sr *SiteResponse) SuccessFriendLinkAdminListResponse(resp *siterpc.FriendLinkAdminListResponse,
	msg string, links []model.FriendLink) (*siterpc.FriendLinkAdminListResponse, error) {
	if resp == nil {
		resp = new(siterpc.FriendLinkAdminListResponse)
	}

	resp.FriendLinks = make([]*siterpc.FriendLinkAdmin, 0, len(links))
	for _, link := range links {
		resp.FriendLinks = append(resp.FriendLinks, &siterpc.FriendLinkAdmin{
			ID:              link.ID,
			Link:            link.Link,
			LinkName:        link.LinkName,
			LinkLogo:        link.LinkLogo,
			SelfInformation: link.Information,
			Applicant:       link.Applicant,
			Email:           link.Email,
			Status:          int32(link.Status),
			CreatedAt:       link.CreatedAt.Unix(),
		})
	}

	resp.Resp = &siterpc.Response{
		Message: msg,
		Code:    errcode.Success,
		Status:  errcode.RequestSuccess,
	}

	return resp, nil
}

// FailFriendLinkAdminListResponse 不携带err
func (sr *SiteResponse) FailFriendLinkAdminListResponse(resp *siterpc.FriendLinkAdminListResponse,
	msg string, status int32, code int64) (*siterpc.FriendLinkAdminListResponse, error) {
	if resp == nil {
		resp = new(siterpc.FriendLinkAdminListResponse)
	}

	resp.FriendLinks = nil
	resp.Resp = &siterpc.Response{
		Message: msg,
		Code:    code,
		Status:  status,
	}

	return resp, nil
}

// FailFriendLinkAdminListResponseWithErr 携带err
func (sr *SiteResponse) FailFriendLinkAdminListResponseWithErr(resp *siterpc.FriendLinkAdminListResponse,
	err error) (*siterpc.FriendLinkAdminListResponse, error) {
	if resp == nil {
		resp = new(siterpc.FriendLinkAdminListResponse)
	}

	return resp, err
}

// SuccessSubscriptionResponse 封装SubscriptionResponse 订阅与退订共用
func (sr *SiteResponse) SuccessSubscriptionResponse(resp *siterpc.SubscriptionResponse,
	msg string, subscribed, changed bool, privacyNotice string) (*siterpc.SubscriptionResponse, error) {
	if resp == nil {
		resp = new(siterpc.SubscriptionResponse)
	}

	resp.Subscribed = subscribed
	resp.Changed = changed
	resp.PrivacyNotice = privacyNotice
	resp.Resp = &siterpc.Response{
		Message: msg,
		Code:    errcode.Success,
		Status:  errcode.RequestSuccess,
	}

	return resp, nil
}

// FailSubscriptionResponse 不携带err
func (sr *SiteResponse) FailSubscriptionResponse(resp *siterpc.SubscriptionResponse,
	msg string, status int32, code int64) (*siterpc.SubscriptionResponse, error) {
	if resp == nil {
		resp = new(siterpc.SubscriptionResponse)
	}

	resp.Subscribed = false
	resp.Changed = false
	resp.PrivacyNotice = ""
	resp.Resp = &siterpc.Response{
		Message: msg,
		Code:    code,
		Status:  status,
	}

	return resp, nil
}

// FailSubscriptionResponseWithErr 携带err
func (sr *SiteResponse) FailSubscriptionResponseWithErr(resp *siterpc.SubscriptionResponse,
	err error) (*siterpc.SubscriptionResponse, error) {
	if resp == nil {
		resp = new(siterpc.SubscriptionResponse)
	}

	return resp, err
}

// SuccessSubscriptionStatusResponse 封装订阅状态查询响应
func (sr *SiteResponse) SuccessSubscriptionStatusResponse(
	resp *siterpc.GetSubscriptionStatusResponse,
	msg string,
	email string,
	subscribed bool,
	privacyNotice string,
) (*siterpc.GetSubscriptionStatusResponse, error) {
	if resp == nil {
		resp = new(siterpc.GetSubscriptionStatusResponse)
	}

	resp.Email = email
	resp.Subscribed = subscribed
	resp.PrivacyNotice = privacyNotice
	resp.Resp = &siterpc.Response{
		Message: msg,
		Code:    errcode.Success,
		Status:  errcode.RequestSuccess,
	}
	return resp, nil
}

// FailSubscriptionStatusResponse 封装订阅状态查询失败响应
func (sr *SiteResponse) FailSubscriptionStatusResponse(
	resp *siterpc.GetSubscriptionStatusResponse,
	msg string,
	status int32,
	code int64,
) (*siterpc.GetSubscriptionStatusResponse, error) {
	if resp == nil {
		resp = new(siterpc.GetSubscriptionStatusResponse)
	}

	resp.Email = ""
	resp.Subscribed = false
	resp.PrivacyNotice = ""
	resp.Resp = &siterpc.Response{
		Message: msg,
		Code:    code,
		Status:  status,
	}
	return resp, nil
}

func (sr *SiteResponse) SuccessApproveFriendLinkResponse(resp *siterpc.ApproveFrindLinkResponse,
	email, link string) (*siterpc.ApproveFrindLinkResponse, error) {
	if resp == nil {
		resp = new(siterpc.ApproveFrindLinkResponse)
	}

	resp.Email = email
	resp.Link = link

	resp.Resp = &siterpc.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "友链申请审核通过完成！",
	}

	return resp, nil
}

func (sr *SiteResponse) FailApproveFriendLinkResponse(resp *siterpc.ApproveFrindLinkResponse,
	msg string, status int32, code int64) (*siterpc.ApproveFrindLinkResponse, error) {
	if resp == nil {
		resp = new(siterpc.ApproveFrindLinkResponse)
	}

	resp.Resp = &siterpc.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (sr *SiteResponse) FailApproveFriendLinkResponseWithErr(resp *siterpc.ApproveFrindLinkResponse,
	err error) (*siterpc.ApproveFrindLinkResponse, error) {
	if resp == nil {
		resp = new(siterpc.ApproveFrindLinkResponse)
	}

	return resp, err
}

// ===================================================================== 关于数据的硬编码 =======================================================================

func (sr *SiteResponse) SuccessAboutDataResponse(resp *siterpc.AboutDataResponse, field string) (*siterpc.AboutDataResponse, error) {
	if resp == nil {
		resp = new(siterpc.AboutDataResponse)
	}

	switch field {
	case "me", "station":
		resp.AboutData = sr.about(field)
	default:
		return sr.FailAboutDataResponse(resp, "数据加载失败，不存在的路径！", errcode.InvalidParam, errcode.Failed)
	}

	resp.Resp = &siterpc.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "数据加载完成！",
	}

	return resp, nil
}

func (sr *SiteResponse) FailAboutDataResponse(resp *siterpc.AboutDataResponse,
	msg string, status int32, code int64) (*siterpc.AboutDataResponse, error) {
	if resp == nil {
		resp = new(siterpc.AboutDataResponse)
	}

	resp.Resp = &siterpc.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (sr *SiteResponse) about(field string) *siterpc.About {
	data := new(siterpc.About)
	data.Field = field
	switch data.Field {
	case "me":
		data.Information = "我是这座小站的记录者，一个热衷于记录的普通人。"
		data.Title = []string{"记录者", "关于本站"}
		data.Content = []string{
			"暂时没想好怎么写这段......先空住。",
			"我是 Werfy，Noviterra 的独立开发者与维护者。平时喜欢记录写代码、学技术和生活中的片段，把踩过的坑和填坑的过程认真写下来。" +
				"如果你也在记录技术，或者想一起维护这座“小岛”的活力，欢迎随时联系我。\n" +
				"Email：anyoneuolo@gmail.com / 3489673482@qq.com",
		}
	case "station":
		data.Information = "这里没有更新频率的承诺，只有认真写下的记录。"
		data.Title = []string{"用来记录的小站", "本站的真实面貌", "阅读与反馈"}
		data.Content = []string{
			"这是由 Werfy 独立开发的全栈项目 Noviterra，用来记录经历中的所闻所感，会涉及到：\n" +
				"- 写代码时遇到的难题，以及把他们填平的过程\n" +
				"- 学习新技术时，获得的收获与成长\n" +
				"- 在生活中，值得记录与留下的片段",
			"本站采用前后端分离架构，并使用 Docker 一键部署在远程服务器上。前端由 Vue3 + TypeScript 进行构建，" +
				"后端使用 go-zero 微服务架构拆分多个小服务，包括认证服务、用户服务、文章服务、互动服务、通知服务、智能体服务、可拓展领域服务等。" +
				"项目已经完成开源并发布在了 https://github.com/noviterra/Noviterra-Blog 中，附带完整的 README 文件，小白也可以轻松建立属于自己的“小岛”。",
			"Werfy 是一个热爱记录学习过程中小白，非常愿意将自己的所学所想分享出来，也非常愿意与大家共同讨论与进步。" +
				"站主累计在语雀记录了大约 20w+ 字的学习笔记，有较为全面的 C++ 编程基础、Go 后端基础，少量的数据结构、AI Agent、Python 编程基础、PyTorch 基础、人工智能等内容，如果有需要欢迎大家随时来 call 我！" +
				"如果你在使用 Noviterra 时遇到了问题或是影响了阅读体验，也欢迎随时来 call 我。\n" +
				"Email：anyoneuolo@gmail.com / 3489673482@qq.com",
		}
	}

	return data
}
