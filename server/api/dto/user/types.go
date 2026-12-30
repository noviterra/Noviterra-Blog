package user

import "Noviterra/server/api/dto"

type BatchUserInfoRequest struct {
	Size int `form:"size" json:"size" validate:"required,min=5,max=15"`
	Page int `form:"page" json:"page" validate:"required,min=1"`
}

type BatchUserInfoResponse struct {
	Users []UserInfo `json:"users"`
	Total int64      `json:"total"`
	Resp  Response   `json:"response"`
}

type BlacklistUserRequest struct {
	ID string `json:"id" validate:"required,min=6,max=10"`
}

type ChangePasswordByEmailRequest struct {
	Email            string `json:"email" validate:"required,email"`
	VerificationCode string `json:"verification_code" validate:"required,len=6"`
	NewPassword      string `json:"new_password" validate:"required,min=6,max=20"`
}

type ChangePasswordByIDRequest struct {
	OldPassword string `json:"old_password" validate:"required,min=6,max=20"`
	NewPassword string `json:"new_password" validate:"required,min=6,max=20"`
}

type GetHostIDResponse struct {
	HostID string   `json:"host_id"`
	Resp   Response `json:"response"`
}

type PublicUserInfo struct {
	Province         string     `json:"province,omitempty"`
	City             string     `json:"city,omitempty"`
	ID               string     `json:"id"`
	Role             int        `json:"Role"`
	Username         string     `json:"username"`
	Avatar           string     `json:"avatar"`
	Age              int        `json:"age"`
	Gender           int        `json:"gender"`
	SelfIntroduction string     `json:"self_introduction"`
	SelfLink         []SelfLink `json:"self_link"`
}

type PublicUserInfoRequest struct {
	ID string `uri:"id" validate:"required,min=2,max=36"`
}

type PublicUserInfoResponse struct {
	Info PublicUserInfo `json:"info"`
	Resp Response       `json:"response"`
}

type Response = dto.Response

type SelfLink struct {
	LinkName string `json:"link_name" validate:"required,max=9"`
	Link     string `json:"link" validate:"required,max=2048,http_url"`
}

type UnblacklistUserRequest struct {
	ID string `json:"id" validate:"required,min=6,max=10"`
}

type UpdateUserInfoRequest struct {
	Username         string     `json:"username" validate:"omitempty,min=2,max=20"`
	Avatar           string     `json:"avatar" validate:"omitempty,min=1,max=50"`
	Age              int        `json:"age" validate:"omitempty,gte=0,lte=150"`
	Gender           int        `json:"gender" validate:"omitempty"`
	SelfIntroduction string     `json:"self_introduction" validate:"omitempty,max=200"`
	SelfLink         []SelfLink `json:"self_link" validate:"omitempty,max=10,dive"` // 省略保留原值，空数组清空
}

type WeatherInfo struct {
	Date         string `json:"date"`
	Week         string `json:"week"`
	Dayweather   string `json:"dayweather"`
	Daytemp      string `json:"daytemp"`
	Daywind      string `json:"daywind"`
	Daypower     string `json:"daypower"`
	Nightweather string `json:"nightweather"`
	Nighttemp    string `json:"nighttemp"`
	Nightwind    string `json:"nightwind"`
	Nightpower   string `json:"nightpower"`
}

type UserInfo struct {
	Province         string        `json:"province,omitempty"`
	City             string        `json:"city,omitempty"`
	Weathers         []WeatherInfo `json:"weathers,omitempty"`
	ID               string        `json:"id"`
	Role             int           `json:"Role"` // 0:普通用户 1:管理员 2:超级管理员
	IsBlacklisted    bool          `json:"is_blacklisted"`
	Username         string        `json:"username"`
	Email            string        `json:"email"`
	Avatar           string        `json:"avatar"`
	Age              int           `json:"age"`
	Gender           int           `json:"gender"` // 0:未知 1:男 2:女
	SelfIntroduction string        `json:"self_introduction"`
	SelfLink         []SelfLink    `json:"self_link"`
}

type UserInfoResponse struct {
	Info UserInfo `json:"info"`
	Resp Response `json:"response"`
}
