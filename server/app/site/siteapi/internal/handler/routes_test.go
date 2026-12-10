package handler

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/app/internal/middleware"
	"Noviterra/server/app/model"
	"Noviterra/server/app/notice/noticerpc/noticeservice"
	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
	"Noviterra/server/app/site/siterpc/siteservice"
	validate2 "Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/rest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestSiteProtectedRoutesRejectAnonymous(t *testing.T) {
	server := rest.MustNewServer(rest.RestConf{
		Host: "127.0.0.1",
		Port: 8006,
	})
	defer server.Stop()
	// 无认证请求必须在进入 handler / RPC 之前终止。
	auth := middleware.NewAuthMiddleware(nil, nil, nil)
	RegisterHandlers(server, &svc.ServiceContext{JwtAuth: auth.JwtAuthMiddleware()})
	protected := map[string]bool{
		"POST /novblog/site/dashboard/home":       true,
		"POST /novblog/site/friendlink/apply":     true,
		"POST /novblog/site/subscribe":            true,
		"POST /novblog/site/unsubscribe":          true,
		"POST /novblog/site/feedback":             true,
		"GET /novblog/site/feedback/pending":      true,
		"PATCH /novblog/site/feedback/:id":        true,
		"DELETE /novblog/site/feedback/:id":       true,
		"GET /novblog/site/friendlink/pending":    true,
		"GET /novblog/site/friendlink/admin/list": true,
		"PATCH /novblog/site/friendlink/:id":      true,
		"DELETE /novblog/site/friendlink/:id":     true,
	}
	for _, route := range server.Routes() {
		key := route.Method + " " + route.Path
		if !protected[key] {
			continue
		}
		delete(protected, key)
		t.Run(key, func(t *testing.T) {
			rr := httptest.NewRecorder()
			route.Handler(rr, httptest.NewRequest(route.Method, route.Path, nil))
			var result types.Response
			if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if rr.Code != http.StatusUnauthorized || result.Code != errcode.AccessTokenInvalid {
				t.Fatalf("status=%d body=%s", rr.Code, rr.Body)
			}
		})
	}
	if len(protected) != 0 {
		t.Fatalf("缺少受保护路由：%v", protected)
	}
}

type siteAuthRepoStub struct{}

func (siteAuthRepoStub) CheckIDExists(context.Context, string) (bool, error) { return true, nil }
func (siteAuthRepoStub) GetUserAccountStatus(context.Context, string) (int, error) {
	return model.AccountActive, nil
}
func (siteAuthRepoStub) GetUserRole(context.Context, string) (int, error) {
	return model.RoleAdmin, nil
}

type siteClientStub struct {
	siteservice.SiteService
	t *testing.T
}

func (s siteClientStub) requireIdentity(ctx context.Context) {
	s.t.Helper()
	md, _ := metadata.FromOutgoingContext(ctx)
	ids := md.Get("user-id")
	if len(ids) != 1 || ids[0] != "123456" {
		s.t.Fatalf("unexpected RPC user-id: %v", ids)
	}
}
func (s siteClientStub) AccessDashboard(ctx context.Context, _ *siteservice.AccessDashboardRequest, _ ...grpc.CallOption) (*siteservice.Response, error) {
	s.requireIdentity(ctx)
	return &siteservice.Response{Status: errcode.RequestSuccess}, nil
}
func (s siteClientStub) CreateFeedback(
	ctx context.Context,
	req *siteservice.CreateFeedbackRequest,
	_ ...grpc.CallOption,
) (*siteservice.CreateFeedbackResponse, error) {
	s.requireIdentity(ctx)
	if req.GetComment() != "纯文字评论" || (req.GetParentID() != 0 && req.GetParentID() != 42) {
		s.t.Fatalf("comment or reply parent lost in HTTP→RPC mapping: %v", req)
	}
	return &siteservice.CreateFeedbackResponse{
		Feedback: &siteservice.Feedback{
			ID:       43,
			Comment:  req.GetComment(),
			ParentID: req.GetParentID(),
			RootID:   41,
		},
		Resp: &siteservice.Response{
			Status: errcode.RequestSuccess,
		},
	}, nil
}

func (s siteClientStub) ApplyFriendLink(ctx context.Context, req *siteservice.FriendLinkRequest, _ ...grpc.CallOption) (*siteservice.Response, error) {
	s.requireIdentity(ctx)
	if req.GetRequestInfo().GetLinkLogo() != "logoExample" {
		s.t.Fatalf("logo lost in HTTP→RPC mapping: %v", req)
	}
	return &siteservice.Response{Status: errcode.RequestSuccess}, nil
}

type noticeClientStub struct{ noticeservice.NoticeService }

func (noticeClientStub) SendApplyResult(_ context.Context, _ *noticeservice.SendApplyResultRequest, _ ...grpc.CallOption) (*noticeservice.Response, error) {
	return &noticeservice.Response{Status: errcode.RequestSuccess}, nil
}

func TestSiteBearerReachesDashboardAndFriendLinkRPC(t *testing.T) {
	server := rest.MustNewServer(rest.RestConf{
		Host: "127.0.0.1",
		Port: 8006,
	})
	defer server.Stop()
	cd := ctxdata.NewCtxData()
	jwt := jwtauth.NewAuthentication(jwtauth.AuthenticationConfig{
		AccessSecret: "test",
		AccessExpire: 60,
	})
	token, err := jwt.GenerateAccessToken("123456")
	if err != nil {
		t.Fatal(err)
	}
	RegisterHandlers(server, &svc.ServiceContext{
		JwtAuth:      middleware.NewAuthMiddleware(jwt, siteAuthRepoStub{}, cd).JwtAuthMiddleware(),
		CtaData:      cd,
		SiteModel:    siteClientStub{t: t},
		NoticeModel:  noticeClientStub{},
		SiteValidate: validate2.NewSiteValidate(),
		ServiceTokenInterceptor: interceptor.NewServiceTokenInterceptor(
			cd,
			interceptor.ServiceTokenConfig{SecretToken: "test"},
		),
	})
	requests := map[string]string{
		"/novblog/site/dashboard/home": "",
	}
	for _, route := range server.Routes() {
		body, found := requests[route.Path]
		if !found || route.Method != http.MethodPost {
			continue
		}
		delete(requests, route.Path)
		r := httptest.NewRequest(route.Method, route.Path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		route.Handler(w, r)
		var out types.Response
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatalf("route=%s parse: %v, body=%s", route.Path, err, w.Body)
		}
		if w.Code != http.StatusOK || out.Code != errcode.Success || out.Status != errcode.RequestSuccess {
			t.Fatalf("route=%s status=%d body=%s", route.Path, w.Code, w.Body)
		}
	}
	if len(requests) != 0 {
		t.Fatalf("routes missing: %v", requests)
	}

	var formBody bytes.Buffer
	form := multipart.NewWriter(&formBody)
	for key, value := range map[string]string{
		"link":             "https://example.com",
		"link_name":        "Example",
		"self_information": "hello",
		"email":            "owner@example.com",
	} {
		if err := form.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	logo, err := form.CreateFormFile("logo", "logo.png")
	if err != nil {
		t.Fatal(err)
	}
	pngData, err := base64.StdEncoding.DecodeString(
		"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9Z3mQAAAAASUVORK5CYII=",
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := logo.Write(pngData); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove("static/friendlink/logoExample.jpg") })
	for _, route := range server.Routes() {
		if route.Method != http.MethodPost || route.Path != "/novblog/site/friendlink/apply" {
			continue
		}
		r := httptest.NewRequest(route.Method, route.Path, &formBody)
		r.Header.Set("Content-Type", form.FormDataContentType())
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		route.Handler(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("friend link upload status=%d body=%s", w.Code, w.Body)
		}
	}
}

func TestSiteTextFeedbackHTTP(t *testing.T) {
	server := rest.MustNewServer(rest.RestConf{
		Host: "127.0.0.1",
		Port: 8006,
	})
	defer server.Stop()
	cd := ctxdata.NewCtxData()
	RegisterHandlers(server, &svc.ServiceContext{
		JwtAuth: func(next http.HandlerFunc) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				ctx := cd.StoreUserIDInContext(r.Context(), "123456")
				next(w, r.WithContext(ctx))
			}
		},
		CtaData:   cd,
		SiteModel: siteClientStub{t: t},
		ServiceTokenInterceptor: interceptor.NewServiceTokenInterceptor(
			cd,
			interceptor.ServiceTokenConfig{
				SecretToken: "test",
			},
		),
	})
	var handler http.HandlerFunc
	for _, route := range server.Routes() {
		if route.Method == http.MethodPost && route.Path == "/novblog/site/feedback" {
			handler = route.Handler
		}
	}
	if handler == nil {
		t.Fatal("feedback route missing")
	}
	for _, tc := range []struct {
		name     string
		body     string
		parentID int64
		valid    bool
	}{
		{
			name:     "text reply",
			body:     `{"comment":" 纯文字评论 ","parent_id":42}`,
			parentID: 42,
			valid:    true,
		},
		{
			name:  "text without parent",
			body:  `{"comment":"纯文字评论"}`,
			valid: true,
		},
		{
			name: "empty text",
			body: `{"comment":"   "}`,
		},
		{
			name: "negative parent",
			body: `{"comment":"纯文字评论","parent_id":-1}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/novblog/site/feedback", strings.NewReader(tc.body))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			handler(w, r)
			var result struct {
				Feedback types.Feedback
				Resp     types.Response `json:"response"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatalf("invalid response: %v, body=%s", err, w.Body)
			}
			if !tc.valid {
				if w.Code != http.StatusBadRequest || result.Resp.Code == errcode.Success {
					t.Fatalf("invalid feedback accepted: status=%d body=%s", w.Code, w.Body)
				}
				return
			}
			if w.Code != http.StatusOK || result.Resp.Code != errcode.Success || result.Feedback.ParentID != tc.parentID || result.Feedback.RootID != 41 {
				t.Fatalf("text feedback failed: status=%d body=%s", w.Code, w.Body)
			}
			var payload map[string]json.RawMessage
			if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			var feedback map[string]json.RawMessage
			if err := json.Unmarshal(payload["feedback"], &feedback); err != nil {
				t.Fatal(err)
			}
			if _, exists := feedback["rating"]; exists {
				t.Fatalf("rating retained in HTTP response: %s", w.Body)
			}
		})
	}
}
