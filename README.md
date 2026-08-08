# confx

多格式配置加载库，定位为大型项目的基础依赖之一。
支持 TOML、YAML、CONF（properties）、INI、JSON 五种格式，
严格校验未声明字段，错误统一使用
[errx](https://github.com/lcylpzls/errx) 结构化错误。

[![Go Version](https://img.shields.io/badge/Go-%3E%3D1.21-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![CI](https://github.com/lcylpzls/confx/actions/workflows/ci.yml/badge.svg)](https://github.com/lcylpzls/confx/actions/workflows/ci.yml)

## 快速开始

```go
import "github.com/lcylpzls/confx"

type Config struct {
	Server struct {
		Host string `toml:"host"`
		Port int    `toml:"port"`
	} `toml:"server"`
}

cm, err := confx.NewConfigManager(confx.Toml)
if err != nil {
	return err
}

var cfg Config
if err := cm.Load("config.toml", &cfg); err != nil {
	// 错误码 CONF_READ_FAILED / CONF_INVALID_TOML / CONF_UNKNOWN_KEY
	return err
}

if err := cm.Save("config.toml", cfg); err != nil {
	// 错误码 CONF_WRITE_FAILED / CONF_INVALID_TOML
	return err
}
```

## 支持格式

| ConfigType | 格式 | 结构体标签 |
| --- | --- | --- |
| `Toml` | TOML | `toml` |
| `Yaml` | YAML | `yaml` |
| `Conf` | properties（key=value，点号嵌套键） | `conf` |
| `Ini` | INI（小节 + 键值） | `ini` |
| `Json` | JSON | `json` |

## 设计约定

- **统一入口**：`NewConfigManager(ConfigType)` 按格式注入小写 `loadXxx` /
  `saveXxx` 函数对，对外仅暴露 `Load` / `Save` 两个方法；
- **严格模式**：所有格式均校验未声明字段，拼写错误返回 `CONF_UNKNOWN_KEY`，
  防止被静默忽略；
- **错误统一**：读取失败 `KindUnavailable`，解析/绑定/未声明字段 `KindInvalid`，
  可用 `errx.Is` / `errors.As` 判断；
- **质量门槛**：语句覆盖率 100%、fuzz、三平台 CI、staticcheck 零告警。

## 文档

- [docs/README.md](docs/README.md) — 文档索引

## License

MIT © [lcylpzls](https://github.com/lcylpzls)
