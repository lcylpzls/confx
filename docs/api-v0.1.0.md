<!-- v0.1.0 API 基线；生成方式：go doc -all . -->

package confx // import "github.com/lcylpzls/confx"

Package confx 提供 TOML 配置加载能力： 从文件或字节解析 TOML 并绑定到结构体，严格校验未声明字段。 1 期仅支持 TOML
格式；错误统一使用 errx 结构化错误。

CONSTANTS

const (
	// CodeReadFailed 配置文件读取失败。
	CodeReadFailed errx.Code = "CONF_READ_FAILED"
	// CodeInvalidTOML TOML 语法或类型绑定失败。
	CodeInvalidTOML errx.Code = "CONF_INVALID_TOML"
	// CodeUnknownKey 配置包含结构体未声明的字段。
	CodeUnknownKey errx.Code = "CONF_UNKNOWN_KEY"
	// CodeInvalidTarget 目标参数不是非空指针。
	CodeInvalidTarget errx.Code = "CONF_INVALID_TARGET"
)
    错误码定义：TOML 配置加载过程中的各类失败。


FUNCTIONS

func Load(path string, out any) error
    Load 从 TOML 文件加载配置并绑定到 out。 文件不存在或读取失败返回 CodeReadFailed（KindUnavailable）；
    TOML 解析失败、类型不匹配或存在未声明字段时返回 KindInvalid。

func Parse(data []byte, out any) error
    Parse 解析 TOML 字节并绑定到 out 结构体。 未声明字段（Undecoded）默认视为错误，避免配置拼写错误被静默忽略。

