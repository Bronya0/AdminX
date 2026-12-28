// 仅在镜像构建阶段运行。沿用原文件时间，便于 Nginx 正确处理条件请求。
import { readdir, readFile, stat, utimes, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { gzipSync } from 'node:zlib'

async function compress(dir) {
  let count = 0
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name)
    if (entry.isDirectory()) {
      count += await compress(path)
    } else if (entry.isFile() && /\.(html|js|css|svg|json|webmanifest|wasm|xml|txt)$/i.test(entry.name)) {
      const file = await stat(path)
      if (file.size < 1024) continue
      const compressed = gzipSync(await readFile(path), { level: 9 })
      if (compressed.length >= file.size) continue
      await writeFile(`${path}.gz`, compressed)
      await utimes(`${path}.gz`, file.atime, file.mtime)
      count++
    }
  }
  return count
}

console.log(`Generated ${await compress(process.argv[2] ?? 'dist')} gzip assets`)
