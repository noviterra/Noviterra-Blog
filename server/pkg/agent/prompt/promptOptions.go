package prompt

import (
	"fmt"
	"strings"

	"Noviterra/server/domain/model"
	"Noviterra/server/pkg/agent/ai"
	"Noviterra/server/pkg/agent/rag"
)

// PromptOptions 提示词组装器
type PromptOptions struct {
	HistoryLimit    int // 取最近几条历史消息 用户问一句+助手答一句 算两句
	HistoryMaxRunes int // 单条历史消息正文截取最大的rune
	SourceList      int // 最多放几段参考资料
	SourceMaxRunes  int // 每段的参考资料最大截取的rune
	ContextMaxRunes int // 所有参考资料的正文合计上限
	Catalog         []rag.Source
	PrivateCount    int64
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
	p.appendKnowledgeCatalog(&builder, opts)

	if len(sources) == 0 {
		builder.WriteString(noSourcesPrompt)
		return builder.String()
	}

	builder.WriteString("\n\n【参考资料（本轮命中，可直接用于回答并标注引用序号）】\n")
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
	builder.WriteString("1. 先从参考资料中提取与问题直接相关的核心事实，并在对应句末标注 [序号]；不要无差别复述无关资料；\n")
	builder.WriteString("2. 站内资料用于增强回答，通用知识用于补充完整；二者必须融合成同一份自然、连贯的回答，不要分成“知识库”和“通用经验”两版或两段；\n")
	builder.WriteString("3. 站点事实、项目事实和资料明确写出的内容以资料为准；通用知识不能无依据地否定资料，也不要把通用知识伪装成资料引用；\n")
	builder.WriteString("4. 参考资料无法覆盖的部分可以用通用知识自然补全；通用知识也无法确认时，直接说“我不知道”或“我不认识”，不要编造；\n")
	builder.WriteString("5. 对公开资料可以使用自然表述，但不必机械套用固定句式；私密知识不得透露标题、文件名、路径、上传者或内部编号；\n")
	builder.WriteString("6. 【站内知识库概览】仅用于识别本站可回答和可推荐的内容，不等于参考资料，不得给目录条目虚构 [序号] 引用。")

	return builder.String()
}

func (p *Prompt) appendKnowledgeCatalog(builder *strings.Builder, opts PromptOptions) {
	if len(opts.Catalog) == 0 && opts.PrivateCount <= 0 {
		return
	}
	builder.WriteString("\n\n【站内知识库概览（仅用于判断站内可回答范围和文章推荐，不得虚构）】\n")
	if len(opts.Catalog) > 0 {
		builder.WriteString("当前可检索的公开文章：\n")
		for index, source := range opts.Catalog {
			title := strings.TrimSpace(source.Title)
			if title == "" {
				title = "未命名文章"
			}
			snippet := strings.Join(strings.Fields(source.Content), " ")
			snippet = p.TruncateRunes(snippet, 120)
			fmt.Fprintf(builder, "%d. 《%s》", index+1, title)
			if snippet != "" {
				fmt.Fprintf(builder, "：%s", snippet)
			}
			builder.WriteString("\n")
		}
	}
	if opts.PrivateCount > 0 {
		fmt.Fprintf(builder, "另有 %d 个手动录入的私密知识来源，可在命中时作为知识内容参考，但不得披露其标题或来源信息。\n",
			opts.PrivateCount)
	}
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
