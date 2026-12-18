/** 公告正文会保存 Markdown 换行与 `-` 列表 跑马灯只展示去掉格式记号后的单行摘要 */
export function plainNoticeText(source: string): string {
  return source
    .replace(/\r\n?/g, '\n')
    .replace(/^[ \t]*-\s+/gm, '')
    .replace(/[ \t]*\n+[ \t]*/g, ' ')
    .replace(/[ \t]+/g, ' ')
    .trim()
}
