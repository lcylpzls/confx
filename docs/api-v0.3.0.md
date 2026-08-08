<!-- v0.3.0 API 基线；生成方式：go doc -all . -->

package confx // import "github.com/lcylpzls/confx"

Package confx 提供多格式配置加载与保存能力： 通过 ConfigManager 统一入口加载（Load）与保存（Save）配置， 支持
TOML、YAML、CONF（properties）、INI、JSON 五种格式。 所有格式默认严格校验未声明字段，错误统一使用 errx 结构化错误。

CONSTANTS

const (
	// CodeReadFailed 配置文件读取失败。
	CodeReadFailed errx.Code = "CONF_READ_FAILED"
	// CodeInvalidTOML TOML 解析、绑定或序列化失败。
	CodeInvalidTOML errx.Code = "CONF_INVALID_TOML"
	// CodeInvalidYAML YAML 解析、绑定或序列化失败。
	CodeInvalidYAML errx.Code = "CONF_INVALID_YAML"
	// CodeInvalidConf CONF 解析、绑定或序列化失败。
	CodeInvalidConf errx.Code = "CONF_INVALID_CONF"
	// CodeInvalidINI INI 解析、绑定或序列化失败。
	CodeInvalidINI errx.Code = "CONF_INVALID_INI"
	// CodeInvalidJSON JSON 解析、绑定或序列化失败。
	CodeInvalidJSON errx.Code = "CONF_INVALID_JSON"
	// CodeUnknownKey 配置包含结构体未声明的字段。
	CodeUnknownKey errx.Code = "CONF_UNKNOWN_KEY"
	// CodeInvalidTarget 目标或数据参数非法。
	CodeInvalidTarget errx.Code = "CONF_INVALID_TARGET"
	// CodeWriteFailed 配置文件写入失败。
	CodeWriteFailed errx.Code = "CONF_WRITE_FAILED"
	// CodeUnsupportedFormat 不支持的配置格式。
	CodeUnsupportedFormat errx.Code = "CONF_UNSUPPORTED_FORMAT"
	// CodeInvalidOption 选项参数非法。
	CodeInvalidOption errx.Code = "CONF_INVALID_OPTION"
)
    错误码定义：配置加载与保存过程中的各类失败。


TYPES

type ConfigManager struct {
	// Has unexported fields.
}
    ConfigManager 是配置管理入口，持有指定格式的加载与保存函数。

func NewConfigManager(format ConfigType, opts ...Option) (*ConfigManager, error)
    NewConfigManager 创建指定格式的配置管理器。

func (m *ConfigManager) Load(path string, out any) error
    Load 从 path 加载配置并绑定到 out。

func (m *ConfigManager) Save(path string, data any) error
    Save 将 data 序列化后写入 path。

type ConfigType int
    ConfigType 配置格式类型。

const (
	// Toml TOML 格式。
	Toml ConfigType = iota
	// Yaml YAML 格式。
	Yaml
	// Conf properties 格式（key=value，支持点号嵌套键）。
	Conf
	// Ini INI 格式（小节 + 键值）。
	Ini
	// Json JSON 格式。
	Json
)
    支持的配置格式枚举。

type Option func(*ConfigManager)
    Option 配置管理器选项。

func WithHotReload(ctx context.Context, interval time.Duration, onChange func(err error)) Option
    WithHotReload 开启配置热重载： ctx 取消时停止监听，interval 为轮询间隔，onChange 在每次重载后回调 （err 为
    nil 表示成功，非 nil 表示本次重载失败且保留旧配置）。

