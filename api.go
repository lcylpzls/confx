package confx

import (
	"context"
	"time"

	"github.com/lcylpzls/confx/internal/core"
)

type (
	Option        = core.Option
	ConfigType    = core.ConfigType
	ConfigManager = core.ConfigManager
)

const (
	Toml = core.Toml
	Yaml = core.Yaml
	Conf = core.Conf
	Ini  = core.Ini
	Json = core.Json
)

const (
	CodeReadFailed        = core.CodeReadFailed
	CodeInvalidTOML       = core.CodeInvalidTOML
	CodeInvalidYAML       = core.CodeInvalidYAML
	CodeInvalidConf       = core.CodeInvalidConf
	CodeInvalidINI        = core.CodeInvalidINI
	CodeInvalidJSON       = core.CodeInvalidJSON
	CodeUnknownKey        = core.CodeUnknownKey
	CodeInvalidTarget     = core.CodeInvalidTarget
	CodeWriteFailed       = core.CodeWriteFailed
	CodeUnsupportedFormat = core.CodeUnsupportedFormat
	CodeInvalidOption     = core.CodeInvalidOption
)

func NewConfigManager(format ConfigType, opts ...Option) (*ConfigManager, error) {
	return core.NewConfigManager(format, opts...)
}

// WithAllowUnknownKeys 忽略目标结构体未声明的配置键，并对全部支持格式生效。
// 未启用时默认严格拒绝未知键；语法错误和已知字段绑定错误仍会失败。
func WithAllowUnknownKeys() Option {
	return core.WithAllowUnknownKeys()
}

func WithHotReload(ctx context.Context, interval time.Duration, onChange func(err error)) Option {
	return core.WithHotReload(ctx, interval, onChange)
}
