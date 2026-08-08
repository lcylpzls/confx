// Package confx 提供 TOML 配置加载能力：
// 从文件或字节解析 TOML 并绑定到结构体，严格校验未声明字段。
// 1 期仅支持 TOML 格式；错误统一使用 errx 结构化错误。
package confx

import (
	"os"
	"reflect"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/lcylpzls/errx"
)

// 错误码定义：TOML 配置加载过程中的各类失败。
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

func init() {
	errx.RegisterCode(CodeReadFailed, "配置文件读取失败")
	errx.RegisterCode(CodeInvalidTOML, "TOML 解析或类型绑定失败")
	errx.RegisterCode(CodeUnknownKey, "配置包含未声明字段")
	errx.RegisterCode(CodeInvalidTarget, "配置目标必须为非空指针")
}

// Load 从 TOML 文件加载配置并绑定到 out。
// 文件不存在或读取失败返回 CodeReadFailed（KindUnavailable）；
// TOML 解析失败、类型不匹配或存在未声明字段时返回 KindInvalid。
func Load(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return errx.Wrap(err, errx.KindUnavailable, CodeReadFailed, "读取配置文件失败")
	}
	return Parse(data, out)
}

// Parse 解析 TOML 字节并绑定到 out 结构体。
// 未声明字段（Undecoded）默认视为错误，避免配置拼写错误被静默忽略。
func Parse(data []byte, out any) error {
	rv := reflect.ValueOf(out)
	if !rv.IsValid() || rv.Kind() != reflect.Ptr || rv.IsNil() {
		return errx.New(errx.KindInvalid, CodeInvalidTarget, "配置目标必须为非空指针")
	}
	md, err := toml.Decode(string(data), out)
	if err != nil {
		return errx.Wrap(err, errx.KindInvalid, CodeInvalidTOML, "TOML 解析失败")
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, 0, len(undecoded))
		for _, k := range undecoded {
			keys = append(keys, strings.Join(k, "."))
		}
		return errx.Newf(errx.KindInvalid, CodeUnknownKey, "配置包含未声明字段：%s", strings.Join(keys, ", "))
	}
	return nil
}
