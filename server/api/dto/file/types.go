package file

import "Noviterra/server/api/dto"

type DeleteImageFileRequest struct {
	Field         string `json:"field" validate:"required,oneof=avatar cover content comment friendlink station"`
	ImageFileName string `json:"image_file_name" validate:"required,max=64"` // 不含路径和后缀
}

type Response = dto.CodeResponse

type UploadImageRequest struct {
	Field      string `form:"field" validate:"required,oneof=avatar cover content comment friendlink station"` // 图片使用领域
	OperatorID string `form:"operator_id" validate:"required,min=6,max=10"`                                    // 当前操作用户ID，服务端同时与登录态用户ID核对
}

type UploadImageResponse struct {
	FileName string   `json:"file_name"`
	Resp     Response `json:"response"`
}
