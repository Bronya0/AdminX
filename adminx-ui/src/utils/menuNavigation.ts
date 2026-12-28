import type { SidebarItem } from '@/types'

export interface MenuTarget {
  item: SidebarItem
  parents: SidebarItem[]
}

// 来源只允许使用已按用户权限和可见性过滤后的导航树，目录本身不是跳转目标。
export function menuTargets(items: SidebarItem[], parents: SidebarItem[] = []): MenuTarget[] {
  return items.flatMap(item => {
    if (item.children?.length) return menuTargets(item.children, [...parents, item])
    return item.key && item.menu_type !== 'button' ? [{ item, parents }] : []
  })
}

export function activeTarget(targets: MenuTarget[], path: string, iframeUrl: unknown) {
  return targets.find(({ item }) => path === '/iframe'
    ? item.menu_type === 'iframe' && !!item.url && item.url === iframeUrl
    : !item.url && item.key === path)
}

export const recentLimit = 6

export function loadMenuKeys(raw: unknown, targets: MenuTarget[]): string[] {
  if (!Array.isArray(raw)) return []
  const allowed = new Set(targets.map(({ item }) => item.key))
  return [...new Set(raw.filter(key => typeof key === 'string' && allowed.has(key)))]
}

export function matchMenus(targets: MenuTarget[], query: string) {
  const text = query.trim().toLowerCase()
  if (!text) return targets
  const terms = text.split(/\s+/)
  return targets.flatMap(target => {
    const { item, parents } = target
    const title = item.title.toLowerCase()
    // 外部菜单使用 code 而非 URL，避免检索或展示地址中的查询参数。
    const context = [title, item.key, ...parents.map(p => p.title)].join(' ').toLowerCase()
    if (!terms.every(term => context.includes(term))) return []
    const rank = title === text ? 0 : title.startsWith(text) ? 1 : title.includes(text) ? 2 : 3
    return [{ target, rank }]
  }).sort((a, b) => a.rank - b.rank).map(({ target }) => target)
}
