package response

import (
	"net/http"

	types "Noviterra/server/api/dto/identity"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/identity/types/identityrpc"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc/status"
)

func Logout(c *gin.Context, rep *identityrpc.Response, err error) {
	if err != nil || rep.GetStatus() == 0 {
		zap.L().Error("撤销凭证 RPC 调用失败或响应不完整", zap.String("grpc-code", status.Code(err).String()))

		Status(c, "退出失败，请重试", errcode.InternalError, errcode.RevokeTokenFail)
		return
	}

	Status(c, rep.Message, int(rep.Status), int(rep.Code))
}

func Login(c *gin.Context, tokenRep *identityrpc.GenerateTokenResponse) {
	resp := new(types.LoginResponse)

	resp.Token.RefreshToken = tokenRep.Token.RefreshToken
	resp.Token.AccessToken = tokenRep.Token.AccessToken

	resp.Resp = success("登录成功！")

	write(c, http.StatusOK, resp)
}

func FailLogin(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.LoginResponse{
		Resp: result(msg, status, code),
	})
}

func RefreshAccessToken(c *gin.Context, rep *identityrpc.RefreshAccessTokenResponse) {
	resp := new(types.RefreshAccessTokenResponse)

	resp.Token.RefreshToken = rep.Token.RefreshToken
	resp.Token.AccessToken = rep.Token.AccessToken

	resp.Resp = success("Token刷新成功！")

	write(c, http.StatusOK, resp)
}

func FailRefreshAccessToken(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.RefreshAccessTokenResponse{
		Resp: result(msg, status, code),
	})
}
