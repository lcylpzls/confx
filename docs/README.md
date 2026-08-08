# confx 文档

| 文档 | 内容 |
| --- | --- |
| [../README.md](../README.md) | 快速开始与设计约定 |
| [api-v0.3.0.md](api-v0.3.0.md) | v0.3.0 API 基线 |
| [api-v0.2.0.md](api-v0.2.0.md) | v0.2.0 API 基线 |
| [api-v0.1.0.md](api-v0.1.0.md) | v0.1.0 API 基线（历史） |
| [../CHANGELOG.md](../CHANGELOG.md) | 版本变更记录 |

## 设计原则

- **统一入口**：`ConfigManager` 持有按格式注入的 `load` / `save` 函数，
  对外只暴露 `Load` / `Save`，格式级实现全部小写不导出；
- **热重载可选**：`WithHotReload` 以选项注入，轮询 mtime/大小，
  成功原子替换、失败保留旧配置，`ctx` 取消即停止；
- **复用解析器**：不自研 TOML/YAML/INI 解析，CONF 复用 properties 解析，
  核心只写合并与绑定逻辑；
- **严格优先**：未声明字段直接报错，宁可启动失败也不静默吞错；
- **统一错误**：所有失败路径返回 errx 结构化错误，可直接对接日志与监控。
