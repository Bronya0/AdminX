<template>
  <div class="page-container">
    <!-- 搜索栏 -->
    <a-card class="search-card">
      <SearchBar>
        <SearchField label="用户名">
          <a-input
            v-model:value="searchForm.username"
            placeholder="登录用户名"
            allow-clear
            @pressEnter="handleSearch"
          />
        </SearchField>
        <SearchField label="IP">
          <a-input
            v-model:value="searchForm.ip"
            placeholder="IP 地址"
            allow-clear
            @pressEnter="handleSearch"
          />
        </SearchField>
        <SearchField label="登录结果">
          <a-select v-model:value="searchForm.success" placeholder="全部" allow-clear>
            <a-select-option :value="true">成功</a-select-option>
            <a-select-option :value="false">失败</a-select-option>
          </a-select>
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
        :locale="{ emptyText: '暂无登录日志' }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'success'">
            <a-tag :color="record.success ? 'success' : 'error'">
              {{ record.success ? '成功' : '失败' }}
            </a-tag>
          </template>
          <template v-else-if="column.key === 'details'">
            <a-button type="link" size="small" @click="selected = record">详情</a-button>
          </template>
        </template>
      </a-table>
      <a-drawer title="登录详情" :open="!!selected" width="min(480px, 100vw)" @close="selected = null">
        <a-descriptions v-if="selected" :column="1" bordered size="small">
          <a-descriptions-item label="用户名">{{ selected.username }}</a-descriptions-item>
          <a-descriptions-item label="登录时间">{{ formatDateTime(selected.created_at) }}</a-descriptions-item>
          <a-descriptions-item label="IP 地址">{{ selected.ip || '—' }}</a-descriptions-item>
          <a-descriptions-item label="结果">{{ selected.success ? '成功' : '失败' }}</a-descriptions-item>
          <a-descriptions-item label="消息">{{ selected.message || '—' }}</a-descriptions-item>
          <a-descriptions-item label="客户端">{{ selected.user_agent || '—' }}</a-descriptions-item>
        </a-descriptions>
      </a-drawer>
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { SearchOutlined, ReloadOutlined } from '@ant-design/icons-vue'
import { loginLogApi } from '@/api/auth'
import { formatDateTime } from '@/utils/format'
import SearchBar from '@/components/SearchBar.vue'
import SearchField from '@/components/SearchField.vue'
import TableToolbar from '@/components/TableToolbar.vue'
import { useListTable } from '@/composables/useListTable'
import type { LoginLog } from '@/types'

const columns = [
  { title: '用户名', dataIndex: 'username', key: 'username', width: 120 },
  { title: '结果', dataIndex: 'success', key: 'success', width: 80 },
  { title: 'IP 地址', dataIndex: 'ip', key: 'ip', width: 140 },
  { title: '消息', dataIndex: 'message', key: 'message', width: 200 },
  { title: '客户端', dataIndex: 'user_agent', key: 'user_agent', ellipsis: true },
  { title: '登录时间', dataIndex: 'created_at', key: 'created_at', width: 180, customRender: ({ text }: any) => formatDateTime(text) },
  { title: '操作', key: 'details', fixed: 'right' as const, width: 76 },
]

const selected = ref<LoginLog | null>(null)
const searchForm = ref<{ username: string; ip: string; success?: boolean }>({ username: '', ip: '' })
const { controls, tableProps, rows: tableData, loadData, handleSearch } = useListTable({
  id: 'login-logs', columns, request: loginLogApi.getLoginLogs,
  filters: () => ({
    username: searchForm.value.username || undefined,
    ip: searchForm.value.ip || undefined,
    success: searchForm.value.success,
  }),
})

const resetSearch = () => {
  searchForm.value = { username: '', ip: '' }
  handleSearch()
}

onMounted(loadData)
</script>

<style scoped>
.search-card {
  margin-bottom: 16px;
}
</style>
