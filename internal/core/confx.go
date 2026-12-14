// Package confx 提供多格式配置加载与保存能力：
// 通过 ConfigManager 统一入口加载（Load）与保存（Save）配置，
// 支持 TOML、YAML、CONF（properties）、INI、JSON 五种格式。
// 所有格式默认严格校验未声明字段，也可通过选项显式忽略未声明字段；
// 错误统一使用 errx 结构化错误。
package core

import (
	"os"
	"reflect"
	"strings"
	"sync"

	"github.com/lcylpzls/errx"
	"github.com/lcylpzls/validx"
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
	// CodeInvalidOption 选项参数非法。
	CodeInvalidOption errx.Code = "CONF_INVALID_OPTION"
)

func init() {
	errx.RegisterCode(CodeReadFailed, "配置文件读取失败")
	errx.RegisterCodeKind(CodeReadFailed, errx.KindUnavailable)
	errx.RegisterCode(CodeInvalidTOML, "TOML 解析、绑定或序列化失败")
	errx.RegisterCodeKind(CodeInvalidTOML, errx.KindInvalid)
	errx.RegisterCode(CodeInvalidYAML, "YAML 解析、绑定或序列化失败")
	errx.RegisterCodeKind(CodeInvalidYAML, errx.KindInvalid)
	errx.RegisterCode(CodeInvalidConf, "CONF 解析、绑定或序列化失败")
	errx.RegisterCodeKind(CodeInvalidConf, errx.KindInvalid)
	errx.RegisterCode(CodeInvalidINI, "INI 解析、绑定或序列化失败")
	errx.RegisterCodeKind(CodeInvalidINI, errx.KindInvalid)
	errx.RegisterCode(CodeInvalidJSON, "JSON 解析、绑定或序列化失败")
	errx.RegisterCodeKind(CodeInvalidJSON, errx.KindInvalid)
	errx.RegisterCode(CodeUnknownKey, "配置包含未声明字段")
	errx.RegisterCodeKind(CodeUnknownKey, errx.KindInvalid)
	errx.RegisterCode(CodeInvalidTarget, "配置目标必须为非空指针")
	errx.RegisterCodeKind(CodeInvalidTarget, errx.KindInvalid)
	errx.RegisterCode(CodeWriteFailed, "配置文件写入失败")
	errx.RegisterCodeKind(CodeWriteFailed, errx.KindUnavailable)
	errx.RegisterCode(CodeUnsupportedFormat, "不支持的配置格式")
	errx.RegisterCodeKind(CodeUnsupportedFormat, errx.KindInvalid)
	errx.RegisterCode(CodeInvalidOption, "选项参数非法")
	errx.RegisterCodeKind(CodeInvalidOption, errx.KindInvalid)
}

// ConfigManager 是配置管理入口，持有指定格式的加载与保存函数。
// 默认严格校验未声明字段，可通过 WithAllowUnknownKeys 显式放宽。
type ConfigManager struct {
	load func(path string, out any, allowUnknownKeys bool) error
	save func(path string, data any) error

	allowUnknownKeys bool
	reload           *reloader
	mu               sync.Mutex
	watch            *watchTarget
}

// NewConfigManager 创建指定格式的配置管理器。
func NewConfigManager(format ConfigType, opts ...Option) (*ConfigManager, error) {
	var cm *ConfigManager
	switch format {
	case Toml:
		cm = &ConfigManager{load: loadToml, save: saveToml}
	case Yaml:
		cm = &ConfigManager{load: loadYaml, save: saveYaml}
	case Conf:
		cm = &ConfigManager{load: loadConf, save: saveConf}
	case Ini:
		cm = &ConfigManager{load: loadIni, save: saveIni}
	case Json:
		cm = &ConfigManager{load: loadJson, save: saveJson}
	default:
		return nil, errx.NewCodef(CodeUnsupportedFormat, "不支持的配置格式：%d", format)
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cm)
		}
	}
	if cm.reload != nil && (cm.reload.ctx == nil || cm.reload.interval <= 0) {
		return nil, errx.NewCodef(CodeInvalidOption, "热重载选项非法：ctx 不能为空且轮询间隔必须大于 0")
	}
	return cm, nil
}

// Load 从 path 加载配置并绑定到 out。解析失败时不会修改 out。
func (m *ConfigManager) Load(path string, out any) error {
	if err := checkTarget(out); err != nil {
		return err
	}
	if m.load == nil {
		return errx.NewCodef(CodeUnsupportedFormat, "配置管理器未初始化")
	}
	rv := reflect.ValueOf(out)
	tmp := reflect.New(rv.Type().Elem())
	if err := m.load(path, tmp.Interface(), m.allowUnknownKeys); err != nil {
		return err
	}
	m.mu.Lock()
	rv.Elem().Set(tmp.Elem())
	m.startWatchLocked(path, out)
	m.mu.Unlock()
	return nil
}

// Save 将 data 序列化后写入 path。
func (m *ConfigManager) Save(path string, data any) error {
	if err := checkData(data); err != nil {
		return err
	}
	if m.save == nil {
		return errx.NewCodef(CodeUnsupportedFormat, "配置管理器未初始化")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.save(path, data); err != nil {
		return err
	}
	m.refreshWatchLocked(path)
	return nil
}

// init 注册配置目标/数据校验规则到 validx 全局规则表，错误码保持 confx 语义。
func init() {
	_ = validx.RegisterRule("confx_target", func(value any, param, path string) error {
		rv := reflect.ValueOf(value)
		if !rv.IsValid() || rv.Kind() != reflect.Ptr || rv.IsNil() {
			return errx.NewCode(CodeInvalidTarget, "配置目标必须为非空指针")
		}
		return nil
	})
	_ = validx.RegisterRule("confx_data", func(value any, param, path string) error {
		rv := reflect.ValueOf(value)
		if !rv.IsValid() || (rv.Kind() == reflect.Ptr && rv.IsNil()) {
			return errx.NewCode(CodeInvalidTarget, "配置数据不能为空")
		}
		return nil
	})
}

// checkTarget 校验 Load 目标必须是非空指针（统一走 validx 规则）。
func checkTarget(out any) error {
	return validx.ValidateFieldRaw(out, "confx_target")
}

// checkData 校验 Save 数据不能为空（统一走 validx 规则）。
func checkData(data any) error {
	return validx.ValidateFieldRaw(data, "confx_data")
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
		return nil, errx.WrapCode(err, CodeReadFailed, "读取配置文件失败")
	}
	return data, nil
}

// writeConfigFile 写入配置文件，失败统一包装为 CodeWriteFailed。
func writeConfigFile(path string, data []byte) error {
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return errx.WrapCode(err, CodeWriteFailed, "写入配置文件失败")
	}
	return nil
}

// unknownKeyErr 构造未声明字段错误。
func unknownKeyErr(keys []string) error {
	return errx.NewCodef(CodeUnknownKey, "配置包含未声明字段：%s", strings.Join(keys, ", "))
}
