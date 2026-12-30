package router

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"Noviterra/server/api"
	pb "Noviterra/server/rpc/article/types/articlerpc"
	"Noviterra/server/rpc/user/types/userrpc"
	"go.uber.org/zap"

	"Noviterra/server/internal/settings"
	"Noviterra/server/pkg/shared/ctxdata"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// 在生成的客户端和传输层之间检查 Gin 绑定后的消息与用户身份。
type capture struct {
	grpc.ClientConnInterface
	t     *testing.T
	calls int
}

func (c *capture) Invoke(ctx context.Context, method string, in, out any, _ ...grpc.CallOption) error {
	c.calls++
	md, _ := metadata.FromOutgoingContext(ctx)
	if got := md.Get("service-token"); len(got) != 1 || got[0] != "service" {
		c.t.Error("missing service token")
	}
	ok := &pb.Response{Status: 200}
	switch req := in.(type) {
	case *pb.GetArticleDetailRequest:
		if !req.GetSkipView() || req.GetArticleID() != 123 || len(md.Get("skip-token")) != 1 {
			c.t.Fatalf("detail: %v, %v", req, md)
		}
		r := out.(*pb.GetArticleDetailResponse)
		r.Resp = ok
		r.A = &pb.Article{ArticleID: 123, Title: "hello"}
	case *pb.GetArticleListRequest:
		if req.Page != 2 || req.PageSize != 10 || req.Tag != "go" {
			c.t.Fatalf("query: %v", req)
		}
		out.(*pb.GetArticleListResponse).Resp = ok
	case *pb.PublishArticleRequest:
		if len(req.Tags) != 2 || req.Tags[1] != "RPC" || len(md.Get("user-id")) != 1 {
			c.t.Fatalf("publish: %v, %v", req, md)
		}
		r := out.(*pb.PublishArticleResponse)
		r.ArticleID = 987654321012345678
		r.Resp = ok
	default:
		c.t.Fatalf("unexpected method %q", method)
	}
	return nil
}

func TestArticleRoutes(t *testing.T) {
	data := ctxdata.NewCtxData()
	conn := &capture{t: t}
	deps := &api.ArticleAPI{Client: pb.NewArticleServiceClient(conn)}
	deps.Logger = zap.NewNop()
	var auth api.Auth
	deps.CtxData = data
	deps.Tokens = settings.Tokens{ServiceToken: "service", SkipToken: "guest"}
	auth.Optional = func(c *gin.Context) { c.Next() }
	auth.Required = func(c *gin.Context) {
		ctx := data.StoreUserIDInContext(c.Request.Context(), "author")
		c.Request = c.Request.WithContext(data.StoreUserRoleInContext(ctx, 2))
		c.Next()
	}
	r := New(settings.Endpoint{}, &api.Handlers{ArticleAPI: deps}, auth)
	if len(r.Routes()) != 64 {
		t.Fatalf("unexpected route count %d", len(r.Routes()))
	}
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/123?t=edit", 200}, {"/invalid", 400}, {"/list?page=2&page_size=10&tag=go", 200},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/api/article"+tc.path, nil))
		if w.Code != tc.want {
			t.Errorf("%s: %d %s", tc.path, w.Code, w.Body.String())
		}
	}
	var b bytes.Buffer
	form := multipart.NewWriter(&b)
	for k, v := range map[string]string{"title": "title", "content": "content", "category": "学习", "cover": "cover", "information": "info", "tags": "Go"} {
		if err := form.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.WriteField("tags", "RPC"); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/article/publish", &b)
	req.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if conn.calls != 3 || w.Code != 200 || !strings.Contains(w.Body.String(), "\"987654321012345678\"") {
		t.Fatalf("calls=%d, publish=%d %s", conn.calls, w.Code, w.Body.String())
	}
}

type profiles struct {
	userrpc.UserServiceClient
	t *testing.T
}

func (p profiles) GetSelfInfo(ctx context.Context, req *userrpc.GetUserInfoRequest, _ ...grpc.CallOption) (*userrpc.UserInfoResponse, error) {
	md, _ := metadata.FromOutgoingContext(ctx)
	if ids := md.Get("user-id"); len(ids) != 1 || ids[0] != "author" || req.ID != "author" {
		p.t.Fatalf("unexpected self lookup %v %v", req, md)
	}
	return userProfile(req.ID), nil
}

func (p profiles) GetPublicUserInfo(ctx context.Context, req *userrpc.GetUserInfoRequest, _ ...grpc.CallOption) (*userrpc.UserInfoResponse, error) {
	md, _ := metadata.FromOutgoingContext(ctx)
	if req.ID != "reader" || len(md.Get("user-id")) != 0 || len(md.Get("skip-token")) != 1 {
		p.t.Fatalf("unexpected public lookup %v %v", req, md)
	}
	return userProfile(req.ID), nil
}

func userProfile(id string) *userrpc.UserInfoResponse {
	return &userrpc.UserInfoResponse{Resp: &userrpc.Response{Status: 200}, Data: &userrpc.UserInfo{ID: id, Email: "private@example.com"}}
}

func TestUserProfiles(t *testing.T) {
	data := ctxdata.NewCtxData()
	base := api.Base{Logger: zap.NewNop(), CtxData: data, Tokens: settings.Tokens{ServiceToken: "service", SkipToken: "guest"}}
	auth := api.Auth{Required: func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.AbortWithStatus(401)
			return
		}
		c.Request = c.Request.WithContext(data.StoreUserIDInContext(c.Request.Context(), "author"))
	}, Optional: func(c *gin.Context) { c.Next() }}
	r := New(settings.Endpoint{}, &api.Handlers{UserAPI: &api.UserAPI{Base: base, Client: profiles{t: t}}}, auth)
	for _, tc := range []struct {
		path   string
		auth   bool
		status int
		id     string
	}{
		{"/info", false, 401, ""},
		{"/info?id=reader", true, 200, "author"},
		{"/profile/reader", false, 200, "reader"},
		{"/profile/x", false, 400, ""},
	} {
		req := httptest.NewRequest("GET", "/api/user"+tc.path, nil)
		if tc.auth {
			req.Header.Set("Authorization", "Bearer test")
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		body := w.Body.String()
		if w.Code != tc.status || (tc.id != "" && !strings.Contains(body, `"id":"`+tc.id+`"`)) || strings.Contains(body, "private@example.com") != tc.auth {
			t.Errorf("%s: %d %s", tc.path, w.Code, body)
		}
	}
}
