<template>
  <a-popover v-model:open="open" trigger="click" placement="bottomRight" :destroy-tooltip-on-hide="true">
    <template #content>
      <section class="view-settings" aria-label="表格设置" @keydown.esc="open = false">
        <div class="settings-row">
          <strong>行距</strong>
          <a-radio-group v-model:value="controls.view.density" size="small" button-style="solid" aria-label="行距">
            <a-radio-button v-for="item in densities" :key="item.value" :value="item.value">{{ item.label }}</a-radio-button>
          </a-radio-group>
        </div>
        <a-divider style="margin: 12px 0" />
        <div class="settings-row">
          <strong>显示列</strong>
          <a-button type="link" size="small" :disabled="!controls.view.hidden.length" @click="controls.view.hidden = []">显示全部</a-button>
        </div>
        <div v-for="(column, index) in controls.ordered" :key="column.key" class="settings-row column-row">
          <a-checkbox :checked="!controls.view.hidden.includes(column.key)" @change="controls.toggle(column.key)">
            {{ column.title }}
          </a-checkbox>
          <div>
            <a-button type="text" size="small" :aria-label="`上移${column.title}`" :disabled="index === 0" @click="controls.move(index, -1)">
              <template #icon><ArrowUpOutlined /></template>
            </a-button>
            <a-button type="text" size="small" :aria-label="`下移${column.title}`" :disabled="index === controls.ordered.length - 1" @click="controls.move(index, 1)">
              <template #icon><ArrowDownOutlined /></template>
            </a-button>
          </div>
        </div>
        <a-divider style="margin: 12px 0" />
        <div class="settings-row">
          <a-typography-text type="secondary" style="font-size: 12px">
            {{ controls.temporary ? '仅本次生效' : '本机按账号保存' }} · {{ controls.view.pageSize }} 条/页
          </a-typography-text>
          <a-button type="link" size="small" @click="controls.reset">恢复默认</a-button>
        </div>
      </section>
    </template>
    <a-button :aria-expanded="open" @keydown.esc="open = false"><SettingOutlined /> 表格设置</a-button>
  </a-popover>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ArrowUpOutlined, ArrowDownOutlined, SettingOutlined } from '@ant-design/icons-vue'
import { densities } from '@/utils/tableView'
import type { ListControls } from '@/composables/useListTable'

defineProps<{ controls: ListControls }>()
const open = ref(false)
</script>

<style scoped>
.view-settings {
  width: min(280px, calc(100vw - 56px));
  max-height: min(65vh, 520px);
  overflow-y: auto;
}
.settings-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
}
.column-row { min-height: 34px; }
.column-row > div { white-space: nowrap; }
</style>
