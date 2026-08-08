// Package confx 提供多格式配置加载与保存能力：
// 通过 ConfigManager 统一入口加载（Load）与保存（Save）配置，
// 支持 TOML、YAML、CONF（properties）、INI、JSON 五种格式。
// 所有格式默认严格校验未声明字段，错误统一使用 errx 结构化错误。
package confx

import (
	"os"
	"reflect"
	"strings"

	"github.com/lcylpzls/errx"
)

// ConfigType 配置格式类型。
type ConfigType int

// 支持的配置格式枚举。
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

// 错误码定义：配置加载与保存过程中的各类失败。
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
)

func init() {
	errx.RegisterCode(CodeReadFailed, "配置文件读取失败")
	errx.RegisterCode(CodeInvalidTOML, "TOML 解析、绑定或序列化失败")
	errx.RegisterCode(CodeInvalidYAML, "YAML 解析、绑定或序列化失败")
	errx.RegisterCode(CodeInvalidConf, "CONF 解析、绑定或序列化失败")
	errx.RegisterCode(CodeInvalidINI, "INI 解析、绑定或序列化失败")
	errx.RegisterCode(CodeInvalidJSON, "JSON 解析、绑定或序列化失败")
	errx.RegisterCode(CodeUnknownKey, "配置包含未声明字段")
	errx.RegisterCode(CodeInvalidTarget, "配置目标必须为非空指针")
	errx.RegisterCode(CodeWriteFailed, "配置文件写入失败")
	errx.RegisterCode(CodeUnsupportedFormat, "不支持的配置格式")
}

// ConfigManager 是配置管理入口，持有指定格式的加载与保存函数。
type ConfigManager struct {
	load func(path string, out any) error
	save func(path string, data any) error
}

// NewConfigManager 创建指定格式的配置管理器。
func NewConfigManager(format ConfigType) (*ConfigManager, error) {
	switch format {
	case Toml:
		return &ConfigManager{load: loadToml, save: saveToml}, nil
	case Yaml:
		return &ConfigManager{load: loadYaml, save: saveYaml}, nil
	case Conf:
		return &ConfigManager{load: loadConf, save: saveConf}, nil
	case Ini:
		return &ConfigManager{load: loadIni, save: saveIni}, nil
	case Json:
		return &ConfigManager{load: loadJson, save: saveJson}, nil
	default:
		return nil, errx.Newf(errx.KindInvalid, CodeUnsupportedFormat, "不支持的配置格式：%d", format)
	}
}

// Load 从 path 加载配置并绑定到 out。
func (m *ConfigManager) Load(path string, out any) error {
	if err := checkTarget(out); err != nil {
		return err
	}
	if m.load == nil {
		return errx.Newf(errx.KindInvalid, CodeUnsupportedFormat, "配置管理器未初始化")
	}
	return m.load(path, out)
}

// Save 将 data 序列化后写入 path。
func (m *ConfigManager) Save(path string, data any) error {
	if err := checkData(data); err != nil {
		return err
	}
	if m.save == nil {
		return errx.Newf(errx.KindInvalid, CodeUnsupportedFormat, "配置管理器未初始化")
	}
	return m.save(path, data)
}

// checkTarget 校验 Load 目标必须是非空指针。
func checkTarget(out any) error {
	rv := reflect.ValueOf(out)
	if !rv.IsValid() || rv.Kind() != reflect.Ptr || rv.IsNil() {
		return errx.New(errx.KindInvalid, CodeInvalidTarget, "配置目标必须为非空指针")
	}
	return nil
}

// checkData 校验 Save 数据不能为空。
func checkData(data any) error {
	rv := reflect.ValueOf(data)
	if !rv.IsValid() || (rv.Kind() == reflect.Ptr && rv.IsNil()) {
		return errx.New(errx.KindInvalid, CodeInvalidTarget, "配置数据不能为空")
	}
	return nil
}

// pointerOf 返回 data 的指针形式；非指针值会先拷贝。
func pointerOf(data any) any {
	rv := reflect.ValueOf(data)
	if rv.Kind() == reflect.Ptr {
		return data
	}
	pv := reflect.New(rv.Type())
	pv.Elem().Set(rv)
	return pv.Interface()
}

// readConfigFile 读取配置文件，失败统一包装为 CodeReadFailed。
func readConfigFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errx.Wrap(err, errx.KindUnavailable, CodeReadFailed, "读取配置文件失败")
	}
	return data, nil
}

// writeConfigFile 写入配置文件，失败统一包装为 CodeWriteFailed。
func writeConfigFile(path string, data []byte) error {
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return errx.Wrap(err, errx.KindUnavailable, CodeWriteFailed, "写入配置文件失败")
	}
	return nil
}

// unknownKeyErr 构造未声明字段错误。
func unknownKeyErr(keys []string) error {
	return errx.Newf(errx.KindInvalid, CodeUnknownKey, "配置包含未声明字段：%s", strings.Join(keys, ", "))
}
