package logic

import (
	"context"
	"testing"

	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type tokenRepoStub struct{ token string }

func (s *tokenRepoStub) GetUserAccountStatus(context.Context, string) (int, error) {
	return model.AccountActive, nil
}
func (s *tokenRepoStub) RotateUserToken(_ context.Context, old string, new model.UserRefreshToken) (bool, error) {
	if old != s.token {
		return false, nil
	}
	s.token = new.RefreshToken
	return true, nil
}
func (s *tokenRepoStub) RevokeUserToken(_ context.Context, _ string, token string) error {
	if token == s.token {
		s.token = ""
	}
	return nil
}
func (s *tokenRepoStub) RevokeAllUserTokens(context.Context, string) error {
	s.token = ""
	return nil
}

func TestRefreshRotationAndRevocation(t *testing.T) {
	ctx := context.Background()
	auth := jwtauth.NewAuthentication(jwtauth.AuthenticationConfig{
		AccessSecret:  "test-access",
		RefreshSecret: "test-refresh",
		AccessExpire:  60,
		RefreshExpire: 3600,
	})
	_, old, err := auth.GenerateDoubleToken("123456")
	if err != nil {
		t.Fatal(err)
	}
	repo := &tokenRepoStub{token: old}
	responses := response.NewIdentityResponse()
	refresh := RefreshAccessTokenLogic{
		ctx:                ctx,
		identityRepository: repo,
		authentication:     auth,
		identityResponse:   responses,
		Logger:             logx.WithContext(ctx),
	}
	logout := revokeTokenLogic{
		ctx:      ctx,
		repo:     repo,
		auth:     auth,
		response: responses,
		Logger:   logx.WithContext(ctx),
	}
	tryRefresh := func(token string, want int64) *identityrpc.TokenData {
		t.Helper()
		out, err := refresh.RefreshAccessToken(&identityrpc.RefreshAccessTokenARequest{RefreshToken: token})
		if err != nil || out.GetResp().GetCode() != want {
			t.Fatalf("refresh code=%d err=%v, want %d", out.GetResp().GetCode(), err, want)
		}
		return out.GetToken()
	}
	current := tryRefresh(old, errcode.Success)
	if current.GetRefreshToken() == old || current.GetRefreshToken() == "" {
		t.Fatal("refresh credential did not rotate")
	}
	tryRefresh(old, errcode.RefreshTokenInvalid)
	if out, err := logout.revoke(old, false); err != nil || out.GetCode() != errcode.Success || repo.token != current.RefreshToken {
		t.Fatal("stale logout removed current credential")
	}
	if out, err := logout.revoke(current.RefreshToken, false); err != nil || out.GetCode() != errcode.Success {
		t.Fatal("current logout failed")
	}
	tryRefresh(current.RefreshToken, errcode.RefreshTokenInvalid)
	_, next, err := auth.GenerateDoubleToken("123456")
	if err != nil {
		t.Fatal(err)
	}
	repo.token = next
	if out, err := logout.revoke(current.AccessToken, true); err != nil || out.GetCode() != errcode.Success {
		t.Fatal("global logout failed")
	}
	tryRefresh(next, errcode.RefreshTokenInvalid)
}
