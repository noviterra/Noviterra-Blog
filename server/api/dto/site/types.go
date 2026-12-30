package site

import "Noviterra/server/api/dto"

type FriendLink struct {
	Link            string `form:"link" json:"link" validate:"required,url"`
	LinkName        string `form:"link_name" json:"link_name" validate:"required,min=1,max=10"`
	LinkLogo        string `form:"link_logo" json:"link_logo" validate:"required,min=1,max=255"`
	SelfInformation string `form:"self_information" json:"self_information" validate:"required,min=1,max=30"`
	Status          int    `json:"status"` // 0:审核中 1:已通过 2:已取消或删除
}

type FriendLinkAdmin struct {
	ID              int64  `json:"id"`
	Link            string `json:"link"`
	LinkName        string `json:"link_name"`
	LinkLogo        string `json:"link_logo"`
	SelfInformation string `json:"self_information"`
	Applicant       string `json:"applicant"`
	Email           string `json:"email"`
	Status          int    `json:"status"`
	CreatedAt       int64  `json:"created_at"`
}

type FriendLinkAdminListResponse struct {
	FriendLinks []FriendLinkAdmin `json:"friend_links"`
	Resp        Response          `json:"response"`
}

type FriendLinkIDRequest struct {
	ID int64 `uri:"id" validate:"gt=0"`
}

type FriendLinkRequest struct {
	Link            string `json:"link" validate:"required,url"`
	LinkName        string `json:"link_name" validate:"required,min=1,max=10"`
	LinkLogo        string `json:"link_logo"`
	SelfInformation string `json:"self_information" validate:"required,min=1,max=30"`
	Email           string `json:"email" validate:"omitempty,email"`
}

type GetAboutDataRequest struct {
	Field string `json:"field" validate:"required,oneof=me station"`
}

type GetAboutDataResponse struct {
	Field       string   `json:"field"`
	Information string   `json:"information"`
	Title       []string `json:"title"`
	Content     []string `json:"content"`
	Resp        Response `json:"response"`
}

type GetFriendLinkResponse struct {
	FriendLinks []FriendLink `json:"friend_links"`
	Resp        Response     `json:"response"`
}

type GetSubscriptionStatusResponse struct {
	Email         string   `json:"email"`
	Subscribed    bool     `json:"subscribed"`
	PrivacyNotice string   `json:"privacy_notice"`
	Resp          Response `json:"response"`
}

type Response = dto.Response

type SubscribeNoviterraRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type SubscriptionResponse struct {
	Subscribed    bool     `json:"subscribed"`
	Changed       bool     `json:"changed"`
	PrivacyNotice string   `json:"privacy_notice"`
	Resp          Response `json:"response"`
}
