<template>
  <a-button class="finder-trigger" type="text" aria-label="搜索菜单" aria-haspopup="dialog"
    aria-keyshortcuts="Control+k Meta+k" @click="show">
    <SearchOutlined />
    <span class="finder-label">搜索菜单</span><kbd>{{ shortcut }}</kbd>
  </a-button>
  <a-modal v-model:open="open" title="快速导航" :width="560" :footer="null" :destroy-on-close="true"
    :style="{ top: '10vh' }">
    <a-input ref="input" v-model:value="query" allow-clear size="large" placeholder="搜索菜单名称、上级目录或路径"
      aria-label="查找页面" role="combobox" aria-autocomplete="list" aria-controls="menu-matches" :aria-expanded="open"
      :aria-activedescendant="rows.length ? `menu-match-${index}` : undefined" @keydown="navigate">
      <template #prefix><SearchOutlined /></template>
    </a-input>
    <div ref="results" class="finder-results" id="menu-matches" role="listbox" aria-label="可访问页面">
      <template v-for="(row, i) in rows" :key="row.item.key">
        <div v-if="row.group !== rows[i - 1]?.group" class="group-title">
          <span>{{ row.group }}</span>
          <a-button v-if="row.group === '最近访问'" size="small" type="link" @click="clearRecent">清空最近访问</a-button>
        </div>
        <div class="result-row" :class="{ active: i === index }">
          <button :id="`menu-match-${i}`" class="target" type="button" role="option" :aria-selected="i === index"
            @focus="index = i" @click="select(row.item.key)">
            <component :is="resolveIcon(row.item.icon)" class="target-icon" />
            <span class="target-title">
              <span>{{ row.item.title }}</span>
              <small v-if="row.parents.length">{{ row.parents.map(p => p.title).join(' / ') }}</small>
            </span>
            <small v-if="row.item.key === currentKey">当前</small>
            <small v-else-if="row.item.url">{{ row.item.menu_type === 'iframe' ? '内嵌' : '新窗口' }}</small>
          </button>
          <a-button type="text" :aria-label="`${row.pinned ? '取消收藏' : '收藏'}${row.item.title}`"
            :aria-pressed="row.pinned" @click="togglePin(row.item.key)">
            <template #icon><StarFilled v-if="row.pinned" class="star" /><StarOutlined v-else /></template>
          </a-button>
        </div>
      </template>
      <a-empty v-if="!rows.length" description="没有匹配的菜单" />
    </div>
    <div class="finder-hint" aria-live="polite">
      <span>{{ rows.length }} 个页面{{ temporary ? ' · 偏好仅本次生效' : '' }}</span>
      <span>↑ ↓ 选择　Enter 打开　Esc 关闭</span>
    </div>
  </a-modal>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { SearchOutlined, StarFilled, StarOutlined } from '@ant-design/icons-vue'
import { resolveIcon } from '@/utils/iconResolver'
import { loadMenuKeys, matchMenus, recentLimit, type MenuTarget } from '@/utils/menuNavigation'

// 父布局按 userId 重新挂载。只存菜单标识，不存页面内容、查询词或外部地址。
const props = defineProps<{ targets: MenuTarget[]; currentKey?: string; userId?: string }>()
const emit = defineEmits<{ select: [key: string] }>()
const storageKey = props.userId ? `adminx:nav:v1:${props.userId}` : ''
const temporary = ref(!storageKey)
const pins = ref<string[]>([])
const recent = ref<string[]>([])
if (storageKey) {
  try {
    const saved = JSON.parse(localStorage.getItem(storageKey) ?? 'null')
    pins.value = loadMenuKeys(saved?.pins, props.targets)
    recent.value = loadMenuKeys(saved?.recent, props.targets).slice(0, recentLimit)
  } catch { /* 忽略损坏的偏好 */ }
}
function save() {
  if (!storageKey) return
  try {
    localStorage.setItem(storageKey, JSON.stringify({ pins: pins.value, recent: recent.value }))
    temporary.value = false
  } catch { temporary.value = true }
}
watch(() => props.currentKey, key => {
  if (!key || recent.value[0] === key) return
  recent.value = [key, ...recent.value.filter(k => k !== key)].slice(0, recentLimit)
  save()
}, { immediate: true })
function togglePin(key: string) {
  pins.value = pins.value.includes(key) ? pins.value.filter(k => k !== key) : [key, ...pins.value]
  save()
  focusAfterReorder()
}
function clearRecent() {
  recent.value = []
  save()
  focusAfterReorder()
}

// 分组变化会移动或移除刚按下的按钮；焦点不能掉到 body，否则 Esc 和方向键都失效。
function focusAfterReorder() {
  nextTick(() => input.value?.focus())
}

const open = ref(false)
const query = ref('')
const index = ref(0)
const results = ref<HTMLElement>()
const input = ref<{ focus: () => void }>()
const shortcut = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘ K' : 'Ctrl K'
const rows = computed(() => {
  const matching = matchMenus(props.targets, query.value)
  const pinned = new Set(pins.value)
  const row = (target: MenuTarget, group: string) => ({ ...target, group, pinned: pinned.has(target.item.key) })
  if (query.value.trim()) return matching.map(target => row(target, '搜索结果'))
  // 用当前菜单反查收藏和历史，撤销权限后旧记录不能成为跳转入口。
  const left = new Map(matching.map(t => [t.item.key, t]))
  const take = (keys: string[], group: string) => keys.flatMap(key => {
    const target = left.get(key)
    left.delete(key)
    return target ? [row(target, group)] : []
  })
  return [
    ...take(pins.value, '我的收藏'),
    ...take(recent.value, '最近访问'),
    ...[...left.values()].map(t => row(t, '更多页面')),
  ]
})
watch(rows, () => {
  index.value = 0
  if (results.value) results.value.scrollTop = 0
})
function show() {
  query.value = ''
  index.value = 0
  open.value = true
}
watch(input, control => control?.focus(), { flush: 'post' })
function select(key: string) {
  open.value = false
  emit('select', key)
}
function navigate(event: KeyboardEvent) {
  if (event.isComposing || !rows.value.length) return
  if (event.key === 'Enter') {
    event.preventDefault()
    const row = rows.value[index.value]
    if (row) select(row.item.key)
    return
  }
  if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return
  event.preventDefault()
  const n = rows.value.length
  index.value = (index.value + (event.key === 'ArrowUp' ? -1 : 1) + n) % n
  nextTick(() => results.value?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' }))
}
function onShortcut(event: KeyboardEvent) {
  if (event.defaultPrevented || event.isComposing || event.repeat || event.altKey || event.shiftKey) return
  if (!(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== 'k') return
  // 编辑和确认弹窗保持原有焦点，不覆盖尚未保存的操作。
  if (!open.value && [...document.querySelectorAll('[role="dialog"]')].some(el => el.getClientRects().length)) return
  event.preventDefault()
  if (open.value) open.value = false
  else show()
}
onMounted(() => window.addEventListener('keydown', onShortcut))
onUnmounted(() => window.removeEventListener('keydown', onShortcut))
</script>

<style scoped>
.finder-trigger { display: inline-flex; align-items: center; gap: 8px; height: 36px; padding: 0 10px; }
.finder-trigger .finder-label { margin: 0; }
.finder-trigger kbd { font: 12px system-ui; opacity: .72; border: 1px solid currentColor; border-radius: 4px; padding: 0 4px; }
.finder-results { margin: 12px -6px; padding: 0 6px; max-height: min(50dvh, 440px); overflow-y: auto; overscroll-behavior: contain; }
.group-title, .finder-hint, .result-row, .target { display: flex; align-items: center; }
.group-title, .finder-hint { color: var(--ant-color-text-secondary); font-size: 12px; justify-content: space-between; }
.group-title { min-height: 32px; padding: 0 8px; }
.result-row { padding-right: 6px; border-radius: 7px; }
.result-row:hover, .result-row.active { background: var(--ant-color-primary-bg); }
.target { gap: 12px; padding: 10px 12px; text-align: left; background: none; border: 0; color: inherit; cursor: pointer; flex: 1; min-width: 0; }
.target-icon { font-size: 17px; color: var(--ant-color-primary); }
.target-title { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.target small { display: block; font-size: 12px; color: var(--ant-color-text-secondary); }
.star { color: #d89614; }
@media (max-width: 960px) {
  .finder-label, .finder-trigger kbd, .finder-hint span + span { display: none; }
  .finder-trigger { font-size: 18px; }
}
</style>
