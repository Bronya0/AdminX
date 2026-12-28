import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'
import Components from 'unplugin-vue-components/vite'
import { AntDesignVueResolver } from 'unplugin-vue-components/resolvers'

const appBase = '/adminx/'
// 只在 Vite 进程读取，目标地址不写进浏览器构建包。开发、预览均保留完整前缀。
const target = process.env.ADMINX_DEV_BACKEND || 'http://127.0.0.1:8000'
const proxy = {
  [`${appBase}api/`]: { target, changeOrigin: true },
  [`${appBase}ws/`]: { target, changeOrigin: true, ws: true },
}

// https://vite.dev/config/
export default defineConfig({
  base: appBase,
  plugins: [
    vue(),
    vueDevTools(),
    // 仅处理 Ant Design Vue 标签；业务组件保留显式导入，样式由 4.x 运行时注入。
    Components({ dirs: [], dts: false, resolvers: [AntDesignVueResolver({ importStyle: false })] }),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    },
  },
  server: { port: 5173, proxy },
  preview: { port: 4173, proxy },
})
