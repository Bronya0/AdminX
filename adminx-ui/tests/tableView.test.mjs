// Node 24+: node --test tests/tableView.test.mjs
import test from 'node:test'
import assert from 'node:assert/strict'
import { columnLayout } from '../src/utils/tableView.ts'

const columns = [
  { key: 'operator', title: '操作人' },
  { key: 'action', title: '动作' },
  { key: 'model', title: '模型' },
  { key: 'added', title: '新增列' },
  { key: 'details', title: '操作', fixed: 'right' },
]
const layout = columnLayout(columns)

test('升级后保留有效顺序并显示新增列，不允许本机偏好移除标识或操作', () => {
  const view = layout.normalize({
    order: ['model', 'removed', 'operator', 'model', 'action', 'details'],
    hidden: ['operator', 'details', 'removed', 'model', 'model'],
    density: 'small', pageSize: 50,
  })
  assert.deepEqual(view, {
    order: ['model', 'action', 'added'], hidden: ['model'], density: 'small', pageSize: 50,
  })
  assert.deepEqual(layout.visible(view), [columns[0], columns[1], columns[3], columns[4]])
})

test('审计动作列可以隐藏，即使所有可选列隐藏仍可打开详情', () => {
  const view = layout.normalize({ hidden: columns.map(col => col.key) })
  assert.deepEqual(layout.visible(view), [columns[0], columns[4]])
})

test('损坏或越界的偏好回到默认值，不修改原列定义', () => {
  const defaults = layout.normalize()
  assert.equal(defaults.pageSize, 10)
  assert.equal(defaults.density, 'large')
  for (const data of [null, 42, { hidden: {}, order: [null, 123], pageSize: 500, density: 'unknown' }]) {
    assert.deepEqual(layout.normalize(data), defaults)
  }
  assert.deepEqual(layout.visible(defaults), columns)
})
