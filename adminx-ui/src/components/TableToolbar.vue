<template>
  <div class="table-toolbar">
    <div class="table-toolbar-left">
      <slot />
      <template v-if="controls">
        <a-typography-text v-if="controls.failed" type="danger" role="alert">列表加载失败</a-typography-text>
        <a-typography-text v-else type="secondary" aria-live="polite">共 {{ controls.total }} 条</a-typography-text>
        <a-tag v-if="controls.pending" color="gold">筛选条件未应用</a-tag>
      </template>
    </div>

    <div v-if="$slots.right || controls" class="table-toolbar-right">
      <slot name="right" />
      <template v-if="controls">
        <a-button :loading="controls.loading" @click="controls.refresh">
          <template #icon><ReloadOutlined /></template>
          {{ controls.failed ? '重试' : '刷新' }}
        </a-button>
        <TableViewSettings :controls="controls" />
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ReloadOutlined } from '@ant-design/icons-vue'
import TableViewSettings from './TableViewSettings.vue'
import type { ListControls } from '@/composables/useListTable'

defineProps<{ controls?: ListControls }>()

// 表格上方的操作条：左侧放操作按钮与筛选控件，右侧放状态标签或次要操作。
// 各列表页共用的唯一实现 —— 间距、换行、左右分组只在这里定义一次。
//
// 用法：
//   <TableToolbar>
//     <a-button type="primary">新建</a-button>
//     <template #right><a-tag>状态</a-tag></template>
//   </TableToolbar>
</script>

<style scoped>
.table-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px 16px;
  margin-bottom: 16px;
}

/* 左右两组各自成行内弹性组：窄窗口下组内换行，而不是把整组挤到下一行 */
.table-toolbar-left,
.table-toolbar-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  min-width: 0;
}
.table-toolbar-right { margin-left: auto; }
</style>
