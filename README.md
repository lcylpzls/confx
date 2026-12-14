# confx

多格式配置加载库，定位为大型项目的基础依赖之一。
支持 TOML、YAML、CONF（properties）、INI、JSON 五种格式，
默认严格校验未声明字段，也可显式启用未知键容忍模式；错误统一使用
[errx](https://github.com/lcylpzls/errx) 结构化错误。

[![Go Version](https://img.shields.io/badge/Go-%3E%3D1.26.5-00ADD8?style=flat&logo=go)](https://go.dev/)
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

## 配置热重载（可选）

初始化时传入 `WithHotReload` 即可开启热重载：轮询检测文件变化，
成功后原子替换目标值并回调 `onChange(nil)`，失败保留旧配置并回调错误；
`ctx` 取消后停止监听。

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

cm, err := confx.NewConfigManager(confx.Toml, confx.WithHotReload(
	ctx,
	time.Second,
	func(err error) {
		if err != nil {
			log.Printf("配置重载失败：%v", err)
			return
		}
		log.Println("配置已重载")
	},
)) 
```

监听资源随 `ctx` 的取消而释放：程序优雅退出时（例如收到
`SIGINT` / `SIGTERM`）调用 `cancel()` 即可停止轮询 goroutine。
标准库的 `signal.NotifyContext` 可以把这个流程自动化：

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

cm, err := confx.NewConfigManager(confx.Toml, confx.WithHotReload(
	ctx,
	time.Second,
	func(err error) { /* 重载结果处理 */ },
))
```

热重载行为约定：

- 仅在 `Load` 成功后开始监听，同一 Manager 只保留最近一次 `Load` 的监听目标；
- `Save` 写入被监听路径不会触发自我重载；
- 文件被删除时回调错误，配置保持旧值；文件恢复后再变化会继续重载；
- 文件变化需连续两次轮询状态一致后才触发重载，避免读到写入中间态
  （如编辑器保存过程中的空文件）；
- 轮询使用 `os.Stat`，不长期持有文件句柄；`ctx` 取消后 goroutine 与 ticker
  都会释放；
- 轮询间隔必须大于 0，`ctx` 不能为 nil，否则返回 `CONF_INVALID_OPTION`。

## 未声明键容忍（可选）

默认模式要求配置中的所有键都能映射到目标结构体，拼写错误会返回
`CONF_UNKNOWN_KEY`。迁移旧系统或需要兼容部署方扩展键时，可显式启用：

```go
cm, err := confx.NewConfigManager(
	confx.Ini,
	confx.WithAllowUnknownKeys(),
)
```

该选项对五种格式和热重载统一生效，只忽略目标结构体未声明的键。
语法错误、已知字段类型不匹配和绑定错误仍会失败，`Load` 失败时也不会
修改目标值。未调用该选项时继续保持严格默认，避免拼写错误被静默忽略。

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
- **热重载可选**：`WithHotReload(ctx, interval, onChange)` 按需开启，
  失败保留旧配置，不新增公开方法；
- **默认严格**：所有格式均校验未声明字段，拼写错误返回 `CONF_UNKNOWN_KEY`；
  调用方可用 `WithAllowUnknownKeys()` 显式容忍扩展键，但语法、类型和绑定
  错误仍会失败；
- **错误统一**：读取失败 `KindUnavailable`，解析/绑定/未声明字段 `KindInvalid`，
  可用 `errx.Is` / `errors.As` 判断；
- **失败不改值**：`Load` 先解析到临时对象，成功后整体替换 `out`；解析失败时
  传入的 `out` 保持原值，程序可先初始化默认配置，失败后继续使用；
- **质量门槛**：语句覆盖率 100%、fuzz、三平台 CI、staticcheck 零告警。

## 文档

- [docs/README.md](docs/README.md) — 文档索引

## License

MIT © [lcylpzls](https://github.com/lcylpzls)
