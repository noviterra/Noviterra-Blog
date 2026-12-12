/** 围栏代码块与行内代码 用于把不参与替换的片段切出来 */
const codePattern = /(```[\s\S]*?```|~~~[\s\S]*?~~~|`[^`\n]*`)/g
const citationPattern = /\[(\d{1,2})\]/g

/**
 * 把助手回复里的 [1] [2] 引用序号换成上标 渲染后与气泡下方的“参考文章”对应
 * 只在正文里替换 代码块与行内代码保持原样 越界的序号也不动
 */
export function superscriptCitations(source: string, sourceCount: number): string {
  if (!source || sourceCount <= 0) return source

  return source
    .split(codePattern)
    .map((part, index) =>
      index % 2 === 1
        ? part
        : part.replace(citationPattern, (marker, digits: string) => {
            const order = Number(digits)
            return order >= 1 && order <= sourceCount ? `<sup class="chat-cite">${digits}</sup>` : marker
          }),
    )
    .join('')
}
