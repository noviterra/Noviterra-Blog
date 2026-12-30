package notice

import "Noviterra/server/api/dto"

type DeleteNoticeRequest struct {
	ID int64 `uri:"id" validate:"gt=0"`
}

type GetAllNoticeResponse struct {
	Notices []NoticeAdmin `json:"notices"`
	Total   int64         `json:"total"`
	Resp    Response      `json:"response"`
}

type GetNoticeResponse struct {
	Notices []Notice `json:"notices"`
	Resp    Response `json:"response"`
}

type Notice struct {
	Publisher   string `json:"publisher" validate:"required,min=1,max=20"`
	Title       string `json:"title" validate:"required,min=1,max=20"`
	Message     string `json:"message" validate:"required,min=10,max=100"`
	CreatedTime int64  `json:"time"`
}

type NoticeAdmin struct {
	ID        int64  `json:"id"`
	Publisher string `json:"publisher"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	CreatedAt int64  `json:"created_at"`
}

type PublishStationNoticeRequest struct {
	Title   string `json:"title" validate:"required,min=1,max=20"`
	Message string `json:"message" validate:"required,min=10,max=300"`
}

type Response = dto.Response

type SendVerificationCodeRequest struct {
	Email string `json:"email" validate:"required,email"`
	Type  string `json:"type" validate:"required,oneof=register login change_password forget_password"`
}
