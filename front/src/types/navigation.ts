export interface NavigationItem {
  label: string
  to: string | { name: string; params: { category: string } }
  description?: string
}

/** 顶层直达入口 group 与路由 meta.group 对应 用于当前项高亮 */
export interface NavigationLink {
  kind: 'link'
  label: string
  to: NavigationItem['to']
  group: string
}

/** 仍保留下拉面板的分组 */
export interface NavigationGroup {
  kind: 'group'
  id: string
  label: string
  items: readonly NavigationItem[]
}

export type NavigationEntry = NavigationLink | NavigationGroup
