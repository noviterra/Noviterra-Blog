package response

import (
	"Noviterra/server/app/file/filerpc/types/filerpc"
	"Noviterra/server/pkg/shared/errcode"
)

type FileResponse struct {
}

func NewFileResponse() *FileResponse {
	return &FileResponse{}
}

func (fr *FileResponse) FailResponse(msg string, status int32, code int64) (*filerpc.Response, error) {
	return &filerpc.Response{Message: msg, Status: status, Code: code}, nil
}

func (fr *FileResponse) SuccessResponse(msg string) (*filerpc.Response, error) {
	return &filerpc.Response{Message: msg, Status: errcode.RequestSuccess, Code: errcode.Success}, nil
}

func (fr *FileResponse) FailUploadImageResponse(resp *filerpc.UploadImageResponse,
	msg string, status int32, code int64) (*filerpc.UploadImageResponse, error) {
	if resp == nil {
		resp = new(filerpc.UploadImageResponse)
	}

	resp.Resp = &filerpc.Response{
		Message: msg,
		Code:    code,
		Status:  status,
	}

	return resp, nil
}

func (fr *FileResponse) SuccessUploadImageResponse(resp *filerpc.UploadImageResponse,
	fileName, address, field string) (*filerpc.UploadImageResponse, error) {
	if resp == nil {
		resp = new(filerpc.UploadImageResponse)
	}
	if resp.File == nil {
		resp.File = new(filerpc.File)
	}

	resp.File.FileName = fileName
	resp.File.Address = address
	resp.File.Field = field
	resp.Resp = &filerpc.Response{
		Message: "图片上传成功！",
		Code:    errcode.Success,
		Status:  errcode.RequestSuccess,
	}

	return resp, nil
}

func (fr *FileResponse) FailUploadImageResponseWithErr(resp *filerpc.UploadImageResponse,
	err error) (*filerpc.UploadImageResponse, error) {
	if resp == nil {
		resp = new(filerpc.UploadImageResponse)
	}

	return resp, err
}
