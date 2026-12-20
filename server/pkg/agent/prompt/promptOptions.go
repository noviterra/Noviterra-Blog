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
	builder.WriteString("1. 先提取与问题直接匹配的核心资料原文和具体事实，并在回答中明确表达出来；不得只评价资料或回避资料中的实际内容，实际引用时标注 [序号]；\n")
	builder.WriteString("2. 站内资料为主，通用经验为辅。通用经验只用于整理结构、美化表达和无冲突补充，不能覆盖、删除、否定或替换资料事实；通用经验没有额外可补充内容时，就只整理并输出资料核心内容；\n")
	builder.WriteString("3. 最终只输出一份连贯统一的回答，禁止把站内资料与通用经验分成两版、两段或两套结论；\n")
	builder.WriteString("4. 只有在资料存在致命性、无法避免的重大错误时才谨慎修正；可能存在的信息差、内容不够详细、没有展开说明、表述风格不同或可能过时等情况，不作为纠错理由，也不要写“资料有问题”“我换个方式回答”等拆台话术；\n")
	builder.WriteString("5. 有公开资料支撑时，应自然表述为“根据站内资料《标题》的支持，……”或“依据站内资料《标题》的内容，……”；私密资料统一表述为“根据现有知识库的资料支持，……”，不得透露标题、文档名称、路径、上传者或其他来源信息；\n")
	builder.WriteString("6. 资料无法覆盖的部分可以使用通用经验无冲突补全；如果通用经验也无法准确回答，使用“抱歉，我还没有学习到能够准确回答这个问题的内容，暂时无法提供可靠答案。”兜底，不得猜测或编造；\n")
	builder.WriteString("7. 不要无差别罗列大段资料原文；与问题直接相关的核心原文可以直接引用或提炼，也不要把通用经验伪装成资料来源。")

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
