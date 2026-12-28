import test from 'node:test'
import assert from 'node:assert/strict'
import { activeTarget, loadMenuKeys, matchMenus, menuTargets } from '../src/utils/menuNavigation.ts'
import { menusToSidebarItems } from '../src/utils/menuTree.ts'

const tree = [{ key: '/tools', title: '工具中心', children: [
  { key: '/reports', title: '统计目录', children: [
    { key: '/daily', title: '日报统计' },
    { key: 'stats', title: '统计', menu_type: 'iframe', url: 'https://example.invalid/dash?id=2' },
  ] },
  { key: 'outside', title: '统计外链', url: 'https://example.invalid/outside' },
] }]
const targets = menuTargets(tree)
const keys = items => items.map(({ item }) => item.key)

test('三级导航按真实父子展开，不把中间目录当成页面', () => {
  assert.deepEqual(keys(targets), ['/daily', 'stats', 'outside'])
  assert.deepEqual(activeTarget(targets, '/daily')?.parents.map(p => p.key), ['/tools', '/reports'])
  assert.equal(activeTarget(targets, '/iframe', 'https://example.invalid/dash?id=2')?.item.key, 'stats')
  assert.equal(activeTarget(targets, '/iframe', 'https://example.invalid/outside'), undefined)
})

test('按父级和名称或路径联合查找，完全匹配优先，不检索外链参数', () => {
  assert.deepEqual(keys(matchMenus(targets, '统计')), ['stats', 'outside', '/daily'])
  assert.deepEqual(keys(matchMenus(targets, '工具  DaIlY ')), ['/daily'])
  assert.deepEqual(matchMenus(targets, 'id=2'), [])
})

test('过滤掉所有子页面后不把空目录作为搜索或收藏目标，带按钮的页面仍可用', () => {
  const row = { name: '目录', is_active: true, is_visible: true, menu_type: 'menu' }
  const available = menusToSidebarItems([
    { ...row, path: '/group', children: [{ ...row, path: '/hidden', is_visible: false }] },
    { ...row, path: '/page', children: [{ ...row, menu_type: 'button' }] },
  ], () => true)
  assert.deepEqual(keys(menuTargets(available)), ['/page'])
})

test('收藏只恢复本账号仍有权限的可见页面；忽略重复、按钮和损坏记录', () => {
  const row = { name: '页面', is_active: true, is_visible: true, menu_type: 'menu' }
  const available = menusToSidebarItems([
    { ...row, path: '/daily' }, { ...row, path: '/admin', permission_code: 'admin' },
    { ...row, path: '/hidden', is_visible: false }, { ...row, path: '/disabled', is_active: false },
    { ...row, path: '/write', menu_type: 'button' },
  ], () => false)
  assert.deepEqual(available.map(item => item.key), ['/daily'])
  const saved = ['/daily', '/admin', '/hidden', '/write', '/daily', 123, null]
  assert.deepEqual(loadMenuKeys(saved, menuTargets(available)), ['/daily'])
  assert.deepEqual(loadMenuKeys({}, targets), [])
})
