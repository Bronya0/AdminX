<template>
  <div class="page-container">
    <!-- 搜索栏 -->
    <a-card class="search-card">
      <SearchBar>
        <SearchField label="操作类型">
          <a-select v-model:value="searchForm.action" placeholder="全部" allow-clear>
            <a-select-option value="create">创建</a-select-option>
            <a-select-option value="update">更新</a-select-option>
            <a-select-option value="delete">删除</a-select-option>
            <a-select-option value="execute">执行</a-select-option>
          </a-select>
        </SearchField>
        <SearchField label="模型">
          <a-input
            v-model:value="searchForm.model"
            placeholder="模型名称"
            allow-clear
            @pressEnter="handleSearch"
          />
        </SearchField>
        <SearchField label="起止">
          <a-range-picker
            v-model:value="dateRange"
            :placeholder="['开始日期', '结束日期']"
            @change="handleSearch"
          />
        </SearchField>

        <template #actions>
          <a-button type="primary" @click="handleSearch">
            <SearchOutlined /> 搜索
          </a-button>
          <a-button @click="resetSearch">
            <ReloadOutlined /> 重置
          </a-button>
        </template>
      </SearchBar>
    </a-card>

    <!-- 表格 -->
    <a-card class="table-card">
      <TableToolbar :controls="controls" />
      <a-table
        v-bind="tableProps"
        :data-source="tableData"
        row-key="id"
        :locale="{ emptyText: '暂无审计日志' }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'action'">
            <a-tag :color="actionColor(record.action)">{{ actionLabel(record.action) }}</a-tag>
          </template>
          <template v-else-if="column.key === 'details'">
            <a-button type="link" size="small" @click="showDetail(record)">详情</a-button>
          </template>
        </template>
      </a-table>
      <a-drawer title="操作详情" :open="!!selected" width="min(760px, 100vw)" @close="selected = null">
        <template v-if="selected">
          <a-descriptions :column="1" size="small">
            <a-descriptions-item label="操作人">{{ selected.operator }} · {{ selected.operator_ip || '未记录 IP' }}</a-descriptions-item>
            <a-descriptions-item label="操作时间">{{ formatDateTime(selected.created_at) }}</a-descriptions-item>
            <a-descriptions-item label="操作对象">{{ actionLabel(selected.action) }} · {{ selected.model_name }} · {{ selected.object_repr || selected.object_id }}</a-descriptions-item>
            <a-descriptions-item label="摘要">{{ selected.diff_summary || '—' }}</a-descriptions-item>
          </a-descriptions>
          <a-divider />
          <a-checkbox v-model:checked="onlyChanges">仅显示变更字段（{{ changed.length }}）</a-checkbox>
          <table v-if="fields.length" class="diff-table">
            <thead><tr><th>字段</th><th>操作前</th><th>操作后</th></tr></thead>
            <tbody>
              <tr v-for="field in fields" :key="field.key">
                <th scope="row">{{ field.key }}</th>
                <td>{{ field.before }}</td><td>{{ field.after }}</td>
              </tr>
            </tbody>
          </table>
          <a-empty v-else :description="allFields.length ? '没有字段发生变化' : '未记录字段详情'" />
        </template>
      </a-drawer>
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import type { Dayjs } from 'dayjs'
import TableToolbar from '@/components/TableToolbar.vue'
import { useListTable } from '@/composables/useListTable'
import { SearchOutlined, ReloadOutlined } from '@ant-design/icons-vue'
import { auditApi } from '@/api/audit'
import { formatDateTime } from '@/utils/format'
import SearchBar from '@/components/SearchBar.vue'
import SearchField from '@/components/SearchField.vue'
import type { AuditLog } from '@/types'

const columns = [
  { title: '操作人', dataIndex: 'operator', key: 'operator', width: 120 },
  { title: '操作类型', dataIndex: 'action', key: 'action', width: 100 },
  { title: '模型', dataIndex: 'model_name', key: 'model_name', width: 150 },
  { title: '对象', dataIndex: 'object_repr', key: 'object_repr', width: 200 },
  { title: '变更摘要', dataIndex: 'diff_summary', key: 'diff_summary', ellipsis: true },
  { title: '操作时间', dataIndex: 'created_at', key: 'created_at', width: 180, customRender: ({ text }: any) => formatDateTime(text) },
  { title: '操作', key: 'details', fixed: 'right' as const, width: 76 },
]

const selected = ref<AuditLog | null>(null)
const onlyChanges = ref(true)
function showDetail(record: AuditLog) {
  selected.value = record
  onlyChanges.value = record.action === 'update'
}

// 区分缺失、空串、null 和 false。仅以文本展示接口返回的审计内容。
const allFields = computed(() => {
  const before = selected.value?.old_values ?? {}
  const after = selected.value?.new_values ?? {}
  const keys = new Set([...Object.keys(before), ...Object.keys(after)])
  const value = (data: Record<string, unknown>, key: string) =>
    Object.prototype.hasOwnProperty.call(data, key) ? JSON.stringify(data[key], null, 2) : '—'
  return [...keys].map(key => ({ key, before: value(before, key), after: value(after, key) }))
})
const changed = computed(() => allFields.value.filter(field => field.before !== field.after))
const fields = computed(() => onlyChanges.value ? changed.value : allFields.value)

const actionLabel = (action: string) =>
  ({ create: '创建', update: '更新', delete: '删除', execute: '执行' })[action] || action

const actionColor = (action: string) =>
  ({ create: 'green', update: 'blue', delete: 'red', execute: 'orange' })[action] || 'default'

const searchForm = ref({ action: undefined as string | undefined, model: '' })
const dateRange = ref<[Dayjs, Dayjs] | null>(null)
const { controls, tableProps, rows: tableData, loadData, handleSearch } = useListTable({
  id: 'audit-logs', columns, request: auditApi.getAuditLogs,
  filters: () => ({
    action: searchForm.value.action,
    model: searchForm.value.model || undefined,
    // 按本地日期确定起止，再转为后端需要的 RFC3339 时间。
    start: dateRange.value?.[0]?.startOf('day').toISOString(),
    end: dateRange.value?.[1]?.endOf('day').toISOString(),
  }),
})

const resetSearch = () => {
  searchForm.value = { action: undefined, model: '' }
  dateRange.value = null
  handleSearch()
}

onMounted(loadData)
</script>

<style scoped>
.search-card {
  margin-bottom: 16px;
}
.diff-table {
  width: 100%;
  table-layout: fixed;
  margin-top: 12px;
  border-collapse: collapse;
  text-align: left;
}
.diff-table th, .diff-table td {
  padding: 10px 8px;
  vertical-align: top;
  border-bottom: 1px solid currentColor;
  border-color: color-mix(in srgb, currentColor 15%, transparent);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.diff-table th:first-child { width: 25%; }
</style>
