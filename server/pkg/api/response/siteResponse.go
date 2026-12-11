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
