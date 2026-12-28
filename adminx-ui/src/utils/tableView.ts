export interface ViewColumn {
  key: string
  title: string
  width?: number
  fixed?: 'right' | 'left'
}

export const pageSizes = [10, 20, 50, 100, 200]
export const densities = [
  { label: '宽松', value: 'large' },
  { label: '标准', value: 'middle' },
  { label: '紧凑', value: 'small' },
] as const

export interface TableView {
  order: string[]
  hidden: string[]
  density: typeof densities[number]['value']
  pageSize: number
}

// 首列标识记录，固定列承载操作。只允许其余列参与排序、隐藏，不能按 key 猜测用途
// （审计日志的 action 是业务字段）。保留原列定义，绝不从本地存储恢复渲染器或标题。
export function columnLayout<C extends ViewColumn>(columns: C[]) {
  const first = columns.filter((col, i) => i === 0 || col.fixed === 'left')
  const last = columns.filter((col, i) => i > 0 && col.fixed === 'right')
  const movable = columns.filter((col, i) => i > 0 && !col.fixed)
  const byKey = new Map(movable.map(col => [col.key, col]))

  function normalize(raw?: unknown): TableView {
    const saved = (raw && typeof raw === 'object' ? raw : {}) as Partial<TableView>
    const valid = (keys: unknown): string[] => Array.isArray(keys)
      ? keys.filter(key => typeof key === 'string' && byKey.has(key)) : []
    return {
      order: [...new Set([...valid(saved.order), ...byKey.keys()])],
      hidden: [...new Set(valid(saved.hidden))],
      density: densities.find(d => d.value === saved.density)?.value ?? 'large',
      pageSize: pageSizes.find(size => size === saved.pageSize) ?? pageSizes[0]!,
    }
  }

  function ordered(view: TableView) {
    return view.order.map(key => byKey.get(key)!)
  }

  function visible(view: TableView) {
    return [...first, ...ordered(view).filter(col => !view.hidden.includes(col.key)), ...last]
  }

  return { normalize, ordered, visible }
}
