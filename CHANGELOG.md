# Changelog

本项目遵循语义化版本（SemVer）。值得记录的变更统一维护在此文件。

## [v0.1.0] - 2026-08-08

### 新增

- TOML 配置加载：`Load(path, out)` / `Parse(data, out)`，绑定到结构体；
- 严格模式：未声明字段返回 `CONF_UNKNOWN_KEY`，避免拼写错误被静默忽略；
- 与 errx 集成：读取失败 `KindUnavailable`，解析/绑定失败 `KindInvalid`，
  错误码启动期注册（`CONF_READ_FAILED` / `CONF_INVALID_TOML` /
  `CONF_UNKNOWN_KEY` / `CONF_INVALID_TARGET`）；
- 质量：语句覆盖率 100%、FuzzParse、三平台 CI（含 race）、staticcheck 零告警。
