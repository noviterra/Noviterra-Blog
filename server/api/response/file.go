package response

import (
	"net/http"

	types "Noviterra/server/api/dto/file"
	"Noviterra/server/rpc/file/types/filerpc"

	"github.com/gin-gonic/gin"
)

func UploadImage(c *gin.Context, rep *filerpc.UploadImageResponse) {
	write(c, http.StatusOK, types.UploadImageResponse{
		FileName: rep.File.FileName,
		Resp:     codeSuccess("图片上传成功！"),
	})
}

func FailUploadImage(c *gin.Context, msg string, status, code int) {
	write(c, status, types.UploadImageResponse{
		Resp: coded(msg, status, code),
	})
}
