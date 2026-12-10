package prompt

import (
	"strings"
	"testing"

	"Noviterra/server/app/model"
	"Noviterra/server/pkg/agent/rag"
)

func TestBuildMessagesUsesSystemPromptSourcesAndHistory(t *testing.T) {
	p := NewPrompt(PromptOptions{})
	messages := p.BuildMessages(
		[]model.ChatMessage{
			{Role: "user", Content: "之前的问题"},
			{Role: "assistant", Content: "之前的回答"},
		},
		[]rag.Source{
			{ArticleID: 9, Title: "Go 并发", Content: "使用 channel 传递数据。"},
		},
		"这篇文章讲了什么？",
		PromptOptions{},
	)

	if len(messages) != 4 {
		t.Fatalf("messages=%d, want 4", len(messages))
	}
	if messages[0].Role != "system" ||
		!strings.Contains(messages[0].Content, "Noviterra 博客") ||
		!strings.Contains(messages[0].Content, "使用 channel 传递数据") {
		t.Fatalf("system prompt is incomplete: %q", messages[0].Content)
	}
	if messages[len(messages)-1].Role != "user" ||
		messages[len(messages)-1].Content != "这篇文章讲了什么？" {
		t.Fatalf("last message is not the user question: %+v", messages[len(messages)-1])
	}
	if strings.Contains(messages[0].Content, "这篇文章讲了什么？") {
		t.Fatal("user question leaked into system prompt")
	}
}
