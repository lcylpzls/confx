# Changelog

本项目遵循语义化版本（SemVer）。值得记录的变更统一维护在此文件。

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
