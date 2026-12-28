# 布尔字段默认值会改变新增时的真实输入

触发：Go 的 bool 字段标为 `default:true`，GORM Create 会把显式传入的 false 当成零值并写回 true。登录结果在写入时已经丢失，单修筛选没有作用。

影响：在全新 SQLite 数据库分别写入成功和失败，按失败筛选为 0，错误记录看起来是成功。不要从消息文字推断并批量修订历史记录。

已验证修复：`UserLoginLog.Success` 改为必写，不再由 GORM 生成成功默认值，新建 SQLite 库同步去除默认值。`TestLoginLogPreservesFailureAndStableOrder` 在修复前失败、修复后通过。需要省略时默认为真的创建开关要在入参区分未传与 false，新增后从数据库回读两种状态验证。
