package server_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"Noviterra/server/api"
	"Noviterra/server/api/dto/identity"
	"Noviterra/server/domain/model"
	"Noviterra/server/internal/interceptor"
	"Noviterra/server/internal/middleware"
	"Noviterra/server/internal/rpcserver"
	"Noviterra/server/internal/settings"
	"Noviterra/server/pkg/rpc/response"
	"Noviterra/server/pkg/security/bcryptinfo"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/router"
	"Noviterra/server/rpc/identity/server"
	"Noviterra/server/rpc/identity/svc"
	pb "Noviterra/server/rpc/identity/types/identityrpc"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

type accounts struct {
	svc.IdentityRepository
	hash  string
	saved chan model.UserRefreshToken
}

func (a accounts) GetUserPasswordByID(context.Context, string) (string, error) { return a.hash, nil }
func (a accounts) InsertUserToken(_ context.Context, token model.UserRefreshToken) error {
	a.saved <- token
	return nil
}
func (a accounts) CheckIDExists(_ context.Context, id string) (bool, error) {
	return id == "author" || id == "banned", nil
}
func (a accounts) GetUserAccountStatus(_ context.Context, id string) (int, error) {
	if id == "banned" {
		return 1, nil
	}
	return 0, nil
}
func (a accounts) GetUserRole(context.Context, string) (int, error) { return 2, nil }

func TestLoginAndAccountMiddleware(t *testing.T) {
	data := ctxdata.NewCtxData()
	parser := jwtauth.NewAuthentication(jwtauth.AuthenticationConfig{AccessSecret: "access-test", AccessExpire: 3600, RefreshSecret: "refresh-test", RefreshExpire: 7200})
	crypt := bcryptinfo.NewCrypt()
	hash, err := crypt.HashPassword("abc123!xyz")
	if err != nil {
		t.Fatal(err)
	}
	store := accounts{hash: hash, saved: make(chan model.UserRefreshToken, 2)}
	deps := &svc.ServiceContext{IdentityRepository: store, Ctxdata: data, Authentication: parser, Crypt: crypt, IdentityResponse: response.NewIdentityResponse()}
	auth := interceptor.NewServiceTokenInterceptor(data, interceptor.ServiceTokenConfig{SecretToken: "internal", SkipToken: "guest"})
	srv := rpcserver.New(settings.Endpoint{}, auth.ServiceTokenInterceptor("internal", "guest"))
	pb.RegisterIdentityServiceServer(srv, server.NewIdentityServiceServer(deps))
	listener := bufconn.Listen(1 << 20)
	go srv.Serve(listener)
	defer srv.Stop()
	cc, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	defer cc.Close()
	client := pb.NewIdentityServiceClient(cc)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if _, err := client.GetAccountState(ctx, &pb.GetAccountStateRequest{}); err == nil {
		t.Fatal("missing service token accepted")
	}
	guest := metadata.AppendToOutgoingContext(ctx, "service-token", "internal", "skip-token", "guest")
	if _, err := client.GetAccountState(guest, &pb.GetAccountStateRequest{}); err == nil {
		t.Fatal("guest read account state")
	}
	fail, err := client.LoginByID(guest, &pb.LoginByIDRequest{ID: "author", Password: "wrong123!"})
	if err != nil || fail.GetResp().GetCode() == 0 || len(store.saved) != 0 {
		t.Fatalf("invalid login %v: %v", fail, err)
	}
	ok, err := client.LoginByID(guest, &pb.LoginByIDRequest{ID: "author", Password: "abc123!xyz"})
	if err != nil || ok.GetToken().GetAccessToken() == "" || len(store.saved) != 1 {
		t.Fatalf("login failed %v: %v", ok, err)
	}
	if stored := <-store.saved; stored.ID != "author" || stored.RefreshToken != ok.Token.RefreshToken {
		t.Fatal("wrong refresh token stored")
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	check := middleware.Auth{Parser: parser, Data: data, ServiceToken: "internal", Accounts: client}
	base := api.Base{Logger: zap.NewNop(), CtxData: data, Tokens: settings.Tokens{ServiceToken: "internal", SkipToken: "guest"}}
	handlers := &api.Handlers{IdentityAPI: &api.IdentityAPI{Base: base, Client: client}}
	engine := router.New(settings.Endpoint{}, handlers, api.Auth{Required: check.Handler(false), Optional: check.Handler(true)})
	request := httptest.NewRequest("POST", "/api/identity/login/id", strings.NewReader(`{"id":"author","password":"abc123!xyz"}`))
	request.Header.Set("Content-Type", "application/json")
	result := httptest.NewRecorder()
	engine.ServeHTTP(result, request)
	var login identity.LoginResponse
	if err := json.Unmarshal(result.Body.Bytes(), &login); err != nil || result.Code != 200 || login.Resp.Code != 0 || login.Token.AccessToken == "" || len(store.saved) != 1 {
		t.Fatalf("HTTP login failed: status=%d, code=%d, err=%v", result.Code, login.Resp.Code, err)
	}
	if stored := <-store.saved; stored.RefreshToken != login.Token.RefreshToken {
		t.Fatal("HTTP token differs from stored token")
	}
	handler := func(c *gin.Context) {
		user := data.GetUserIDFromContext(c.Request.Context())
		if user != "" && data.GetUserRoleFromContext(c.Request.Context()) != 2 {
			t.Error("missing role")
		}
		c.String(200, user)
	}
	r.GET("/private", check.Handler(false), handler)
	r.GET("/optional", check.Handler(true), handler)
	banned, _, err := parser.GenerateDoubleToken("banned")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path, token string
		status      int
		id          string
	}{
		{"/private", "", 401, ""}, {"/private", "bad", 401, ""}, {"/private", banned, 403, ""},
		{"/private", ok.Token.AccessToken, 200, "author"}, {"/optional", ok.Token.AccessToken, 200, "author"},
		{"/optional", "bad", 200, ""}, {"/optional", banned, 200, ""},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		if tc.token != "" {
			req.Header.Set("Authorization", "Bearer "+tc.token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.status || (w.Code == 200 && w.Body.String() != tc.id) {
			t.Errorf("%s got %d %s", tc.path, w.Code, w.Body.String())
		}
	}
}
