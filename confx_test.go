package confx

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lcylpzls/errx"
)

type testConfig struct {
	Server struct {
		Host string `toml:"host"`
		Port int    `toml:"port"`
	} `toml:"server"`
	Debug bool `toml:"debug"`
}

const validTOML = `
debug = true

[server]
host = "127.0.0.1"
port = 8080
`

func TestParseSuccess(t *testing.T) {
	var cfg testConfig
	if err := Parse([]byte(validTOML), &cfg); err != nil {
		t.Fatalf("Parse 失败：%v", err)
	}
	if cfg.Server.Host != "127.0.0.1" || cfg.Server.Port != 8080 || !cfg.Debug {
		t.Errorf("绑定结果不符：%+v", cfg)
	}
}

func TestLoadSuccess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(validTOML), 0o600); err != nil {
		t.Fatalf("写临时配置文件失败：%v", err)
	}
	var cfg testConfig
	if err := Load(path, &cfg); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("Load 绑定结果不符：%+v", cfg)
	}
}

func TestLoadMissingFile(t *testing.T) {
	var cfg testConfig
	err := Load(filepath.Join(t.TempDir(), "not-exist.toml"), &cfg)
	if err == nil {
		t.Fatal("缺失文件应返回错误")
	}
	if !errx.Is(err, CodeReadFailed) {
		t.Errorf("错误码不符：%v", err)
	}
	if errx.KindOf(err) != errx.KindUnavailable {
		t.Errorf("分类不符：%v", errx.KindOf(err))
	}
}

func TestLoadDirectory(t *testing.T) {
	var cfg testConfig
	if err := Load(t.TempDir(), &cfg); err == nil {
		t.Error("读取目录应返回错误")
	}
}

func TestParseInvalidSyntax(t *testing.T) {
	var cfg testConfig
	err := Parse([]byte("server = ["), &cfg)
	if err == nil {
		t.Fatal("非法 TOML 应返回错误")
	}
	if !errx.Is(err, CodeInvalidTOML) || errx.KindOf(err) != errx.KindInvalid {
		t.Errorf("错误码/分类不符：%v", err)
	}
}

func TestParseTypeMismatch(t *testing.T) {
	var cfg testConfig
	if err := Parse([]byte("[server]\nport = \"abc\"\n"), &cfg); err == nil {
		t.Error("类型不匹配应返回错误")
	}
}

func TestParseUnknownKey(t *testing.T) {
	cases := []string{
		"[server]\nhost = \"h\"\nport = 1\nunknown = 1\n",
		"[server]\nhost = \"h\"\nport = 1\n[extra]\nx = 1\n",
	}
	for _, data := range cases {
		var cfg testConfig
		err := Parse([]byte(data), &cfg)
		if err == nil {
			t.Fatalf("未声明字段应返回错误：%s", data)
		}
		if !errx.Is(err, CodeUnknownKey) {
			t.Errorf("错误码不符：%v", err)
		}
		if !strings.Contains(err.Error(), "server.") && !strings.Contains(err.Error(), "extra") {
			t.Errorf("错误应包含未声明字段路径：%v", err)
		}
	}
}

func TestParseInvalidTarget(t *testing.T) {
	var cfg testConfig
	cases := []any{
		nil,
		cfg,
		(*testConfig)(nil),
	}
	for _, out := range cases {
		if err := Parse([]byte(validTOML), out); !errx.Is(err, CodeInvalidTarget) {
			t.Errorf("非法目标应返回 CodeInvalidTarget：%v", err)
		}
	}
}

func TestCodesRegistered(t *testing.T) {
	for code, desc := range map[errx.Code]string{
		CodeReadFailed:    "配置文件读取失败",
		CodeInvalidTOML:   "TOML 解析或类型绑定失败",
		CodeUnknownKey:    "配置包含未声明字段",
		CodeInvalidTarget: "配置目标必须为非空指针",
	} {
		if got := errx.Describe(code); got != desc {
			t.Errorf("错误码 %s 说明不符：got %q, want %q", code, got, desc)
		}
	}
}

func TestErrorsCompat(t *testing.T) {
	var cfg testConfig
	err := Parse([]byte("[server]\nunknown = 1\n"), &cfg)
	if err == nil {
		t.Fatal("应返回错误")
	}
	var e *errx.Error
	if !errors.As(err, &e) {
		t.Error("errors.As 应命中 *errx.Error")
	}
}
