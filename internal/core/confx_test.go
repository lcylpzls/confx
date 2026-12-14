package core

import (
	"errors"
	testx "github.com/lcylpzls/testx"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/lcylpzls/errx"
)

type testConfig struct {
	Server struct {
		Host string `toml:"host" yaml:"host" json:"host" ini:"host" conf:"host"`
		Port int    `toml:"port" yaml:"port" json:"port" ini:"port" conf:"port"`
	} `toml:"server" yaml:"server" json:"server" ini:"server" conf:"server"`
	Debug bool `toml:"debug" yaml:"debug" json:"debug" ini:"debug" conf:"debug"`
}

func allFormats() []ConfigType {
	return []ConfigType{Toml, Yaml, Conf, Ini, Json}
}

func wantConfig() testConfig {
	var cfg testConfig
	cfg.Server.Host = "127.0.0.1"
	cfg.Server.Port = 8080
	cfg.Debug = true
	return cfg
}

func mustManager(t *testing.T, format ConfigType, opts ...Option) *ConfigManager {
	t.Helper()
	cm, err := NewConfigManager(format, opts...)
	testx.RequireNoError(t, err)

	return cm
}

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("写临时配置文件失败：%v", err)
	}
	return path
}

func TestNewConfigManager(t *testing.T) {
	for _, format := range allFormats() {
		if cm := mustManager(t, format); cm == nil {
			t.Errorf("格式 %d 应返回非空管理器", format)
		}
	}
}

func TestNewConfigManagerUnsupported(t *testing.T) {
	_, err := NewConfigManager(ConfigType(99))
	if !errx.Is(err, CodeUnsupportedFormat) || errx.KindOf(err) != errx.KindInvalid {
		t.Errorf("错误码/分类不符：%v", err)
	}
}

func TestZeroValueConfigManager(t *testing.T) {
	var cm ConfigManager
	var cfg testConfig
	if err := cm.Load(filepath.Join(t.TempDir(), "不存在"), &cfg); !errx.Is(err, CodeUnsupportedFormat) {
		t.Errorf("零值 Load 应返回 CodeUnsupportedFormat：%v", err)
	}
	if err := cm.Save(filepath.Join(t.TempDir(), "x"), testConfig{}); !errx.Is(err, CodeUnsupportedFormat) {
		t.Errorf("零值 Save 应返回 CodeUnsupportedFormat：%v", err)
	}
}

func TestLoadInvalidTarget(t *testing.T) {
	targets := []any{nil, testConfig{}, (*testConfig)(nil)}
	for _, format := range allFormats() {
		cm := mustManager(t, format)
		for _, out := range targets {
			if err := cm.Load(filepath.Join(t.TempDir(), "不存在"), out); !errx.Is(err, CodeInvalidTarget) {
				t.Errorf("格式 %d 目标 %v 应返回 CodeInvalidTarget：%v", format, out, err)
			}
		}
	}
}

func TestSaveInvalidData(t *testing.T) {
	data := []any{nil, (*testConfig)(nil)}
	for _, format := range allFormats() {
		cm := mustManager(t, format)
		for _, d := range data {
			if err := cm.Save(filepath.Join(t.TempDir(), "x"), d); !errx.Is(err, CodeInvalidTarget) {
				t.Errorf("格式 %d 数据 %v 应返回 CodeInvalidTarget：%v", format, d, err)
			}
		}
	}
}

func TestPointerOf(t *testing.T) {
	cfg := testConfig{}
	p := pointerOf(cfg)
	if reflect.ValueOf(p).Kind() != reflect.Ptr {
		t.Error("非指针值应转换为指针")
	}
	if got := pointerOf(&cfg); got != any(&cfg) {
		t.Error("指针值应原样返回")
	}
}

func TestCodesRegistered(t *testing.T) {
	for code, desc := range map[errx.Code]string{
		CodeReadFailed:        "配置文件读取失败",
		CodeInvalidTOML:       "TOML 解析、绑定或序列化失败",
		CodeInvalidYAML:       "YAML 解析、绑定或序列化失败",
		CodeInvalidConf:       "CONF 解析、绑定或序列化失败",
		CodeInvalidINI:        "INI 解析、绑定或序列化失败",
		CodeInvalidJSON:       "JSON 解析、绑定或序列化失败",
		CodeUnknownKey:        "配置包含未声明字段",
		CodeInvalidTarget:     "配置目标必须为非空指针",
		CodeWriteFailed:       "配置文件写入失败",
		CodeUnsupportedFormat: "不支持的配置格式",
		CodeInvalidOption:     "选项参数非法",
	} {
		if got := errx.Describe(code); got != desc {
			t.Errorf("错误码 %s 说明不符：got %q, want %q", code, got, desc)
		}
	}
}

func TestErrorsCompat(t *testing.T) {
	cm := mustManager(t, Toml)
	var cfg testConfig
	err := cm.Load(filepath.Join(t.TempDir(), "不存在.toml"), &cfg)
	testx.RequireError(t, err)

	var e *errx.Error
	if !errors.As(err, &e) {
		t.Error("errors.As 应命中 *errx.Error")
	}
}
