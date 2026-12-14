# Changelog

本项目遵循语义化版本（SemVer）。值得记录的变更统一维护在此文件。

## [v1.2.0] - 2026-12-14

### 新增

- 新增 `WithAllowUnknownKeys()`：显式忽略目标结构体未声明的配置键，
  对 TOML、YAML、CONF、INI、JSON 和热重载统一生效；
- 默认严格模式保持不变，语法错误、已知字段类型错误和绑定错误继续失败，
  `Load` 失败时仍不修改目标值。

### 文档

- README 与文档索引补充严格/宽松模式的取舍和使用方式。

### 质量

- 修复 Rocky Linux 9 容器测试缺少 `sh` 导致的 CI/Release 环境失败。

## [v1.1.1] - 2026-08-11

### 文档

- docs 与当前代码同步：移除历史 API 快照与过期索引；
- 清理多余文档脏数据。

### 质量

- 纯文档与版本元数据变更，无需重新运行 CI；Release 工作流照常执行。

## [v1.1.0] - 2026-08-11

### 重构

- 实现主体下沉 `internal/core`，根包仅保留公开 API（类型别名 + 转发）；
- 白盒测试迁入 `internal/core`，根包新增黑盒冒烟测试，两处覆盖率均 100%。


## [v1.0.4] - 2026-08-10

### 变更

- 依赖升级：errx v1.5.7、testx v1.4.5、validx v1.2.5 等（go get -u -t all）。

## [v1.0.3] - 2026-08-10

### 变更

- 家族正式基线锁定：依赖统一指向 v1 基线已发布版本（errx v1.5.5 / logx v1.3.2 / testx v1.4.3 / validx v1.2.4 / cryptox v1.0.2 / confx v1.0.2 / webx v1.5.4 等），此后家族依赖不再前进。

### 质量

- 全部库包语句覆盖率保持 100%；race / vet / staticcheck / fuzz / govulncheck 全绿。

## [v1.0.2] - 2026-08-10

### 变更

- 家族依赖最终对齐到 v1 正式版基线（errx v1.5.4 / logx v1.3.1 / testx v1.4.2 / validx v1.2.3 / confx v1.0.1 / cryptox v1.0.1 等），无 API 变更。

### 质量

- 全部库包语句覆盖率保持 100%；race / vet / staticcheck / fuzz / govulncheck 全绿。

## [v1.0.1] - 2026-08-10

### 变更

- 家族依赖统一对齐到最新基线（errx v1.5.4 / logx v1.3.0 / testx v1.4.1 / validx v1.2.2 等），无 API 变更。

### 质量

- 全部库包语句覆盖率保持 100%；race / vet / staticcheck / fuzz / govulncheck 全绿。

## [v1.0.0] - 2026-08-10

### 发布

- 家族正式版 v1.0.0：当前 API 与行为作为 v1 基线；按家族规则，v1.*.* 内允许破坏性修改，不承诺向后兼容。

### 质量

- 覆盖率、race、vet、staticcheck、fuzz、govulncheck 全绿；CI/Release 自动化发布。

## [v0.5.1] - 2026-08-10

### 变更

- 配置解析/绑定/序列化错误统一 errx 化（CodeInvalidTarget / CodeInvalidConf / CodeInvalidYAML），对外错误带结构化 code/kind，消息保持原语义。

### 质量

- 根包语句覆盖率保持 100%；race / vet / staticcheck / fuzz / govulncheck 全绿。

## [v0.5.0] - 2026-08-10

### 变更

- 配置目标/数据校验统一迁移至家族 `validx`：注册 `confx_target` / `confx_data` 全局规则，调用点走 `validx.ValidateFieldRaw`（保留指针语义）；
- errx 错误码保持 confx 语义，行为不变。

### 质量

- 全部库包语句覆盖率保持 100%；race / vet / staticcheck / fuzz / govulncheck 全绿。

## [v0.4.4] - 2026-08-10

### 变更

- go 指令与 CI/Release 工作流统一为 Go 1.26.5；
- README Go 版本徽章同步更新。

## [v0.4.3] - 2026-08-10

### 变更

- 家族统一 Go 1.21：全部 go.mod 与 CI/Release 工作流版本号对齐 1.21。

## [v0.4.2] - 2026-08-10

### 修复

- 依赖升级 `testx v1.2.1` 后 go 指令正式恢复 `go 1.21`
  （此前被 v1.2.0 的 go 1.26.5 门槛顶回），CI Go 1.21 矩阵可用；
- 热重载测试写文件改为临时文件 + 原子替换，消除轮询读到
  写入中间态导致的偶发失败。

## [v0.4.1] - 2026-08-10

### 修复

- go.mod 的 go 指令恢复 `go 1.21`：testx v1.2.1 已同步降级，
  修复 CI Go 1.21 矩阵因依赖门槛失败的问题。

## [v0.4.0] - 2026-08-10

### 变更

- 家族测试底座接入：全部测试改用语义等价的 testx 断言
  （含 Require* 致命断言），消除 mustManager 等手写断言辅助；
- 测试依赖新增 `testx v1.2.0`，errx 同步升级 v1.4.0。

### 质量

- 根包语句覆盖率 100%；race / vet / staticcheck 全绿。

## [v0.3.1] - 2026-08-08

### 变更

- 文档与测试明确“解析失败不修改 out”的行为保证：`Load` 先解析到临时对象，
  成功后整体替换目标值；
- 新增五种格式 ×（语法错误 / 类型不匹配）的失败不改值测试。

## [v0.3.0] - 2026-08-08

### 新增

- 配置热重载（可选）：`NewConfigManager(format, WithHotReload(ctx, interval, onChange))`；
- 轮询检测文件变化（mtime/大小），成功后原子替换目标值，失败保留旧配置；
- 变化稳定确认：文件需连续两次轮询状态一致才触发重载，避免读取到写入中间态；
- `onChange` 回调携带错误（nil 表示成功），`ctx` 取消后停止监听；
- 同一 Manager 仅保留最近一次 `Load` 的监听目标；`Save` 到被监听路径不触发自我重载；
- 新增错误码 `CONF_INVALID_OPTION`（选项参数非法）；
- 质量：语句覆盖率 100%、并发测试通过 race、三平台 CI、staticcheck 零告警。

## [v0.2.0] - 2026-08-08

### 破坏性变更

- 移除顶层 `Load(path, out)` / `Parse(data, out)`，改由 `ConfigManager` 统一入口；
- `ConfigManager` 内部按格式注入小写 `loadXxx` / `saveXxx` 函数对，
  不再暴露格式级方法；

### 新增

- `ConfigType` 枚举（iota）：`Toml` / `Yaml` / `Conf` / `Ini` / `Json`；
- `NewConfigManager(format)` 构造指定格式的管理器，对外仅暴露 `Load` / `Save`；
- 支持 TOML、YAML、CONF（properties 点号嵌套键）、INI、JSON 五种格式；
- 各格式默认严格校验未声明字段（`CONF_UNKNOWN_KEY`）；
- 新增错误码：`CONF_INVALID_YAML` / `CONF_INVALID_CONF` /
  `CONF_INVALID_INI` / `CONF_INVALID_JSON` / `CONF_WRITE_FAILED` /
  `CONF_UNSUPPORTED_FORMAT`；
- 质量：语句覆盖率 100%、FuzzParse（覆盖五种格式）、三平台 CI（含 race）、
  staticcheck 零告警。

## [v0.1.0] - 2026-08-08

### 新增

- TOML 配置加载：`Load(path, out)` / `Parse(data, out)`，绑定到结构体；
- 严格模式：未声明字段返回 `CONF_UNKNOWN_KEY`，避免拼写错误被静默忽略；
- 与 errx 集成：读取失败 `KindUnavailable`，解析/绑定失败 `KindInvalid`，
  错误码启动期注册（`CONF_READ_FAILED` / `CONF_INVALID_TOML` /
  `CONF_UNKNOWN_KEY` / `CONF_INVALID_TARGET`）；
- 质量：语句覆盖率 100%、FuzzParse、三平台 CI（含 race）、staticcheck 零告警。
