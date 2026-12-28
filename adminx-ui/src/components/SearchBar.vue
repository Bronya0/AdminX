<template>
  <div class="search-bar">
    <div class="search-bar-fields">
      <slot />
    </div>

    <a-space v-if="$slots.actions" class="search-bar-actions" :size="8" wrap>
      <slot name="actions" />
    </a-space>
  </div>
</template>

<script setup lang="ts">
// 列表页搜索栏的统一实现：左侧筛选字段等分可用宽度并可伸缩，右侧操作按钮固定宽度。
// 宽度不够时先压缩字段，而不是把按钮挤到第二行（1080p 下也能保持单行）。
//
// 用法：
//   <SearchBar>
//     <SearchField label="键"><a-input v-model:value="..." allow-clear /></SearchField>
//     <template #actions>
//       <a-button type="primary">查询</a-button>
//     </template>
//   </SearchBar>
</script>

<style scoped>
.search-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px 16px;
}

/* 每个筛选项独立折行，避免多字段把整个页面撑出横向滚动条。 */
.search-bar-fields {
  flex: 1 1 520px;
  min-width: 0;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 16px;
}

.search-bar-actions {
  max-width: 100%;
  margin-left: auto;
  justify-content: flex-end;
}
</style>
