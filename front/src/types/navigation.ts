export interface NavigationItem {
  label: string
  to: string | { name: string; params: { category: string } }
  description?: string
}

export interface NavigationGroup {
  id: 'explore' | 'about'
  label: string
  items: readonly NavigationItem[]
}
