package prompt

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/agent/ai"
	"Noviterra/server/pkg/agent/rag"
	"fmt"
	"strings"
)

// PromptOptions 提示词组装器
type PromptOptions struct {
	HistoryLimit    int // 取最近几条历史消息 用户问一句+助手答一句 算两句
	HistoryMaxRunes int // 单条历史消息正文截取最大的rune
	SourceList      int // 最多放几段参考资料
	SourceMaxRunes  int // 每段的参考资料最大截取的rune
	ContextMaxRunes int // 所有参考资料的正文合计上限
}

func (c PromptOptions) withDefaults() PromptOptions {
	if c.HistoryLimit <= 0 {
		c.HistoryLimit = 8
	}
	if c.HistoryMaxRunes <= 0 {
		c.HistoryMaxRunes = 800
	}
	if c.SourceList <= 0 {
		c.SourceList = 4
	}
	if c.SourceMaxRunes <= 0 {
		c.SourceMaxRunes = 800
	}
	if c.ContextMaxRunes <= 0 {
		c.ContextMaxRunes = 4000
	}
	return c
}

type Prompt struct {
}

func NewPrompt(otps PromptOptions) *Prompt {
	return &Prompt{}
}

// BuildMessages 按顺序组装消息
func (p *Prompt) BuildMessages(history []model.ChatMessage,
	sources []rag.Source, question string,
	opts PromptOptions,
) []ai.Message {
	opts = opts.withDefaults()

	messages := make([]ai.Message, 0, opts.HistoryLimit+2)
	messages = append(messages, ai.Message{
		Role:    ai.RoleSystem,
		Content: p.buildSystemPrompt(sources, opts),
	})

	for _, message := range p.tailHistory(history, opts.HistoryLimit) {
		if message.Role != ai.RoleUser && message.Role != ai.RoleAssistant {
			continue
		}
		content := p.TruncateRunes(strings.TrimSpace(message.Content), opts.HistoryMaxRunes)
		if content == "" {
			continue
		}
		messages = p.appendMerged(messages, ai.Message{
			Role:    message.Role,
			Content: content,
		})
	}

	messages = p.appendMerged(messages, ai.Message{
		Role:    ai.RoleUser,
		Content: p.TruncateRunes(strings.TrimSpace(question), 2000),
	})
	return messages
}

// buildSystemPrompt 把站内资料拼进系统消息中
func (p *Prompt) buildSystemPrompt(sources []rag.Source, opts PromptOptions) string {
	var builder strings.Builder
	builder.WriteString(baseSystemPrompt)

	if len(sources) == 0 {
		builder.WriteString(noSourcesPrompt)
		return builder.String()
	}

	builder.WriteString("\n\n【参考资料】\n")
	total := 0
	for i, source := range sources {
		if i >= opts.SourceList {
			break
		}
		content := p.TruncateRunes(source.Content, opts.SourceMaxRunes)
		length := len([]rune(content))
		if total+length > opts.ContextMaxRunes {
			break
		}
		total += length

		title := strings.TrimSpace(source.Title)
		if title == "" {
			title = "未命名文章"
		}
		fmt.Fprintf(&builder, "[%d] 标题：%s（文章ID：%d）\n%s\n\n", i+1, title, source.ArticleID, content)
	}
	builder.WriteString("【回答要求】\n")
	builder.WriteString("1. 将上述资料作为回答基础，并用可靠通用经验审计、纠错和补全内容，最终只输出一份连贯统一的回答；禁止把站内资料与通用经验分成两版、两段或两套结论；\n")
	builder.WriteString("2. 有公开资料支撑时，应自然表述为“根据站内资料《标题》的支持，……”或“依据站内资料《标题》的内容，……”；私密资料统一表述为“根据现有知识库的资料支持，……”，不得透露标题、文档名称、路径、上传者或其他来源信息；\n")
	builder.WriteString("3. 不得盲目依赖资料。资料可能存在错误、过时或缺少上下文，应结合可靠通用经验判断；但不要生硬地说“资料有问题”“我换个方式回答”，应把核验后的结论自然融入同一回答；\n")
	builder.WriteString("4. 如果资料只覆盖问题的一部分，其余内容直接用通用经验补全，不要说明资料缺失、知识库未覆盖或内容不完整；\n")
	builder.WriteString("5. 资料之间冲突时，不得按序号大小判断对错；应结合内容、适用范围和可靠通用知识判断，无法确认的站点事实不得编造；\n")
	builder.WriteString("6. 只有实际引用资料时标注 [序号]；不要罗列资料原文，也不要把通用经验伪装成资料来源。")

	return builder.String()
}

// tailHistory 取最近几条历史消息
func (p *Prompt) tailHistory(history []model.ChatMessage, limit int) []model.ChatMessage {
	if len(history) <= limit {
		return history
	}
	return history[len(history)-limit:]
}

// appendMerged 把相邻的同角色消息合并
func (p *Prompt) appendMerged(messages []ai.Message, message ai.Message) []ai.Message {
	if len(messages) > 0 {
		last := &messages[len(messages)-1]
		if last.Role == message.Role && message.Role != ai.RoleSystem {
			last.Content = last.Content + "\n\n" + message.Content
			return messages
		}
	}
	return append(messages, message)
}

// TruncateRunes 按字符截短文本
func (p *Prompt) TruncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes]) + "..."
}
