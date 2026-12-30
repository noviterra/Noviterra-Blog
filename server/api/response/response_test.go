package response_test

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"Noviterra/server/api/response"
	"Noviterra/server/rpc/agent/types/agentrpc"

	"github.com/gin-gonic/gin"
)

// 通过实际 JSON 校验字段名，避免 DTO 的标签变化被同一类型的反序列化掩盖。
func TestResponseContracts(t *testing.T) {
	for _, tc := range []struct {
		name   string
		send   gin.HandlerFunc
		status int
		want   string
	}{
		{
			name:   "业务失败使用 HTTP 200",
			send:   func(c *gin.Context) { response.Fail(c, "无权限", 403, 42) },
			status: 200,
			want:   `{"status":403,"errcode":42,"message":"无权限"}`,
		},
		{
			name:   "登录失败使用 resp",
			send:   func(c *gin.Context) { response.FailLogin(c, "登录失败", 401, 42) },
			status: 200,
			want:   `{"resp":{"status":401,"errcode":42,"message":"登录失败"},"token":{"accessToken":"","refreshToken":""}}`,
		},
		{
			name:   "文件上传失败使用 code",
			send:   func(c *gin.Context) { response.FailUploadImage(c, "图片无效", 400, 42) },
			status: 400,
			want:   `{"response":{"status":400,"code":42,"message":"图片无效"},"file_name":""}`,
		},
		{
			name:   "友链管理列表为空数组",
			send:   func(c *gin.Context) { response.FailFriendLinkAdminList(c, "无权限", 403, 42) },
			status: 200,
			want:   `{"response":{"status":403,"errcode":42,"message":"无权限"},"friend_links":[]}`,
		},
		{
			name:   "发布失败返回顶层状态",
			send:   func(c *gin.Context) { response.FailPublishArticle(c, "参数无效", 400, 42) },
			status: 400,
			want:   `{"status":400,"errcode":42,"message":"参数无效"}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			tc.send(c)

			var got, want any
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatal(err)
			}

			if w.Code != tc.status || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %d %s, want %d %s", w.Code, w.Body.String(), tc.status, tc.want)
			}
		})
	}
}

func TestStreamDoesNotAppendJSON(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	stream := response.NewStream(c)

	if err := stream.Send(&agentrpc.ChatStreamEvent{Type: "delta", Delta: "你好", Resp: &agentrpc.Response{Status: 200}}); err != nil {
		t.Fatal(err)
	}
	stream.Error(502, "对话中断")

	body := w.Body.String()
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/event-stream") ||
		!strings.Contains(body, `"delta":"你好"`) || !strings.Contains(body, `"type":"error"`) ||
		strings.Count(body, "\n\n") != 2 {
		t.Fatalf("unexpected SSE stream %q", body)
	}

	response.BadRequest(c)
	if !c.IsAborted() || w.Body.String() != body || w.Code != 200 {
		t.Fatalf("unexpected second response %d %s", w.Code, w.Body.String())
	}
}
