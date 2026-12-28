import { computed, onScopeDispose, reactive, ref, shallowRef, watch } from 'vue'
import { useUserStore } from '@/stores/user'
import type { PaginatedResponse } from '@/types'
import { columnLayout, pageSizes, type ViewColumn } from '@/utils/tableView'

type Page = { page: number; size: number }
type Filters = Record<string, string | boolean | number | undefined>

// filters 只输出接口所需的标量。只在查询时提交，翻页、重试和写操作后的刷新沿用上次查询。
export function useListTable<C extends ViewColumn, F extends Filters, R extends PaginatedResponse<unknown>>(options: {
  id: string
  columns: C[]
  filters: () => F
  request: (params: F & Page) => Promise<R>
  onLoaded?: (result: R) => void
  extraWidth?: number
}) {
  const layout = columnLayout(options.columns)
  const userId = useUserStore().user?.id
  const key = userId ? `adminx:table:v1:${userId}:${options.id}` : ''
  const temporary = ref(!key)
  const view = ref(layout.normalize())
  if (key) {
    try {
      view.value = layout.normalize(JSON.parse(localStorage.getItem(key) ?? 'null'))
    } catch { /* 损坏的偏好不影响列表，下一次调整时覆盖 */ }
  }
  watch(view, value => {
    if (!key) return
    try {
      localStorage.setItem(key, JSON.stringify(value))
      temporary.value = false
    } catch { temporary.value = true }
  }, { deep: true })

  const rows = shallowRef<R['results']>([])
  const loading = ref(false)
  const failed = ref(false)
  const total = ref(0)
  const current = ref(1)
  const applied = shallowRef({ ...options.filters() })
  const pending = computed(() => JSON.stringify(options.filters()) !== JSON.stringify(applied.value))
  let sequence = 0
  onScopeDispose(() => { sequence++ })

  async function loadData() {
    const seq = ++sequence
    loading.value = true
    failed.value = false
    const size = view.value.pageSize
    const query = (page: number) => options.request({ ...applied.value, page, size })
    try {
      let result = await query(current.value)
      if (seq !== sequence) return
      // 记录可被其他管理员批量删除；按真实总数纠正页码，不猜测只少了一条。
      const last = Math.max(1, Math.ceil(result.count / size))
      if (current.value > last) {
        current.value = last
        if (result.count) result = await query(last)
        if (seq !== sequence) return
      }
      rows.value = result.results ?? []
      total.value = result.count
      options.onLoaded?.(result)
    } catch {
      if (seq !== sequence) return
      // 拦截器负责具体错误；不能让上一页的可操作行留在新页码下。
      rows.value = []
      failed.value = true
    } finally {
      if (seq === sequence) loading.value = false
    }
  }

  function handleSearch() {
    applied.value = { ...options.filters() }
    current.value = 1
    return loadData()
  }

  function changePage(page: { current?: number; pageSize?: number }) {
    const size = page.pageSize ?? view.value.pageSize
    current.value = size === view.value.pageSize ? page.current ?? 1 : 1
    view.value.pageSize = size
    return loadData()
  }

  const visible = computed(() => layout.visible(view.value))
  const tableProps = computed(() => ({
    columns: visible.value,
    size: view.value.density,
    scroll: { x: visible.value.reduce((width, col) => width + (col.width ?? 180), options.extraWidth ?? 0) },
    loading: loading.value,
    pagination: failed.value ? false as const : {
      current: current.value, pageSize: view.value.pageSize, total: total.value,
      showSizeChanger: true, pageSizeOptions: pageSizes.map(String), showLessItems: true,
    },
    onChange: changePage,
  }))

  const controls = reactive({
    view, total, pending, temporary, failed, loading,
    ordered: computed(() => layout.ordered(view.value)),
    refresh: loadData,
    move(index: number, delta: number) {
      const order = view.value.order
      const next = index + delta
      if (!order[index] || !order[next]) return
      order.splice(next, 0, ...order.splice(index, 1))
    },
    toggle(key: string) {
      const hidden = view.value.hidden
      view.value.hidden = hidden.includes(key) ? hidden.filter(k => k !== key) : [...hidden, key]
    },
    reset() {
      const oldSize = view.value.pageSize
      view.value = layout.normalize()
      if (oldSize !== view.value.pageSize) return changePage({ current: 1 })
    },
  })
  return { tableProps, controls, rows, loadData, handleSearch, current }
}

export type ListControls = ReturnType<typeof useListTable>['controls']
