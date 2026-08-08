# confx

TOML 配置加载库，定位为大型项目的基础依赖之一。
1 期仅支持 TOML 一种格式，严格校验未声明字段，错误统一使用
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

var cfg Config
if err := confx.Load("config.toml", &cfg); err != nil {
    // 错误码 CONF_READ_FAILED / CONF_INVALID_TOML / CONF_UNKNOWN_KEY
    return err
}
```

## 设计约定

- **仅 TOML**：1 期只支持 TOML 格式，不自研解析器，复用 BurntSushi/toml；
- **严格模式**：配置中出现结构体未声明的字段会返回 `CONF_UNKNOWN_KEY`，
  防止拼写错误被静默忽略；
- **错误统一**：读取失败 `KindUnavailable`，解析/绑定/未声明字段 `KindInvalid`，
  可用 `errx.Is` / `errors.As` 判断；
- **质量门槛**：语句覆盖率 100%、fuzz、三平台 CI、staticcheck 零告警。

## 文档

- [docs/README.md](docs/README.md) — 文档索引

## License

MIT © [lcylpzls](https://github.com/lcylpzls)
