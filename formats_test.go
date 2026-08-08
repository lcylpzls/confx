package confx

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/lcylpzls/errx"
)

type formatCase struct {
	name        string
	format      ConfigType
	valid       string
	syntax      string
	invalid     string
	unknown     []string
	invalidCode errx.Code
}

var formatCases = []formatCase{
	{
		name:        "toml",
		format:      Toml,
		valid:       "debug = true\n\n[server]\nhost = \"127.0.0.1\"\nport = 8080\n",
		syntax:      "[server\n",
		invalid:     "[server]\nport = \"abc\"\n",
		unknown:     []string{"[server]\nhost = \"h\"\nport = 1\nunknown = 1\n", "[server]\nhost = \"h\"\nport = 1\n[extra]\nx = 1\n"},
		invalidCode: CodeInvalidTOML,
	},
	{
		name:        "yaml",
		format:      Yaml,
		valid:       "debug: true\nserver:\n  host: 127.0.0.1\n  port: 8080\n",
		syntax:      "server: [\n",
		invalid:     "server:\n  port: abc\n",
		unknown:     []string{"server:\n  host: h\n  port: 1\n  unknown: 1\n"},
		invalidCode: CodeInvalidYAML,
	},
	{
		name:        "conf",
		format:      Conf,
		valid:       "debug = true\nserver.host = 127.0.0.1\nserver.port = 8080\n",
		syntax:      "a = ${",
		invalid:     "server.port = abc\n",
		unknown:     []string{"server.host = h\nserver.port = 1\nserver.unknown = 1\n"},
		invalidCode: CodeInvalidConf,
	},
	{
		name:        "ini",
		format:      Ini,
		valid:       "debug = true\n\n[server]\nhost = 127.0.0.1\nport = 8080\n",
		syntax:      "[server\n",
		invalid:     "[server]\nport = abc\n",
		unknown:     []string{"[server]\nhost = h\nport = 1\nunknown = 1\n", "[extra]\nx = 1\n"},
		invalidCode: CodeInvalidINI,
	},
	{
		name:        "json",
		format:      Json,
		valid:       "{\n  \"debug\": true,\n  \"server\": {\n    \"host\": \"127.0.0.1\",\n    \"port\": 8080\n  }\n}\n",
		syntax:      "{",
		invalid:     "{\"server\":{\"port\":\"abc\"}}",
		unknown:     []string{"{\"server\":{\"host\":\"h\",\"port\":1,\"unknown\":1}}"},
		invalidCode: CodeInvalidJSON,
	},
}

func TestLoadSuccess(t *testing.T) {
	for _, tc := range formatCases {
		t.Run(tc.name, func(t *testing.T) {
			cm := mustManager(t, tc.format)
			var cfg testConfig
			if err := cm.Load(writeTemp(t, tc.valid), &cfg); err != nil {
				t.Fatalf("Load 失败：%v", err)
			}
			if cfg != wantConfig() {
				t.Errorf("绑定结果不符：%+v", cfg)
			}
		})
	}
}

func TestLoadSyntaxError(t *testing.T) {
	for _, tc := range formatCases {
		t.Run(tc.name, func(t *testing.T) {
			cm := mustManager(t, tc.format)
			var cfg testConfig
			err := cm.Load(writeTemp(t, tc.syntax), &cfg)
			if err == nil {
				t.Fatal("非法语法应返回错误")
			}
			if !errx.Is(err, tc.invalidCode) || errx.KindOf(err) != errx.KindInvalid {
				t.Errorf("错误码/分类不符：%v", err)
			}
		})
	}
}

func TestLoadTypeMismatch(t *testing.T) {
	for _, tc := range formatCases {
		t.Run(tc.name, func(t *testing.T) {
			cm := mustManager(t, tc.format)
			var cfg testConfig
			err := cm.Load(writeTemp(t, tc.invalid), &cfg)
			if err == nil {
				t.Fatal("类型不匹配应返回错误")
			}
			if !errx.Is(err, tc.invalidCode) || errx.KindOf(err) != errx.KindInvalid {
				t.Errorf("错误码/分类不符：%v", err)
			}
		})
	}
}

func TestLoadFailureKeepsOut(t *testing.T) {
	for _, tc := range formatCases {
		for _, data := range []string{tc.syntax, tc.invalid} {
			t.Run(tc.name, func(t *testing.T) {
				cm := mustManager(t, tc.format)
				out := wantConfig()
				if err := cm.Load(writeTemp(t, data), &out); err == nil {
					t.Fatal("非法内容应返回错误")
				}
				if out != wantConfig() {
					t.Errorf("解析失败不应修改 out：%+v", out)
				}
			})
		}
	}
}

func TestLoadUnknownKey(t *testing.T) {
	for _, tc := range formatCases {
		for _, data := range tc.unknown {
			t.Run(tc.name, func(t *testing.T) {
				cm := mustManager(t, tc.format)
				var cfg testConfig
				err := cm.Load(writeTemp(t, data), &cfg)
				if err == nil {
					t.Fatal("未声明字段应返回错误")
				}
				if !errx.Is(err, CodeUnknownKey) || errx.KindOf(err) != errx.KindInvalid {
					t.Errorf("错误码/分类不符：%v", err)
				}
			})
		}
	}
}

func TestLoadMissingFile(t *testing.T) {
	for _, tc := range formatCases {
		t.Run(tc.name, func(t *testing.T) {
			cm := mustManager(t, tc.format)
			var cfg testConfig
			err := cm.Load(filepath.Join(t.TempDir(), "不存在"), &cfg)
			if err == nil {
				t.Fatal("缺失文件应返回错误")
			}
			if !errx.Is(err, CodeReadFailed) || errx.KindOf(err) != errx.KindUnavailable {
				t.Errorf("错误码/分类不符：%v", err)
			}
		})
	}
}

func TestSaveRoundTrip(t *testing.T) {
	for _, tc := range formatCases {
		t.Run(tc.name, func(t *testing.T) {
			cm := mustManager(t, tc.format)
			path := filepath.Join(t.TempDir(), "config")
			if err := cm.Save(path, wantConfig()); err != nil {
				t.Fatalf("Save 失败：%v", err)
			}
			var cfg testConfig
			if err := cm.Load(path, &cfg); err != nil {
				t.Fatalf("重新 Load 失败：%v", err)
			}
			if !reflect.DeepEqual(cfg, wantConfig()) {
				t.Errorf("往返结果不符：%+v", cfg)
			}
		})
	}
}

func TestSaveWriteError(t *testing.T) {
	for _, tc := range formatCases {
		t.Run(tc.name, func(t *testing.T) {
			cm := mustManager(t, tc.format)
			err := cm.Save(t.TempDir(), wantConfig())
			if err == nil {
				t.Fatal("写入目录应返回错误")
			}
			if !errx.Is(err, CodeWriteFailed) || errx.KindOf(err) != errx.KindUnavailable {
				t.Errorf("错误码/分类不符：%v", err)
			}
		})
	}
}

func TestSaveEncodeError(t *testing.T) {
	for _, tc := range formatCases {
		t.Run(tc.name, func(t *testing.T) {
			cm := mustManager(t, tc.format)
			bad := struct {
				Ch chan int
			}{make(chan int)}
			err := cm.Save(filepath.Join(t.TempDir(), "config"), bad)
			if err == nil {
				t.Fatal("不支持的类型应返回错误")
			}
			if !errx.Is(err, tc.invalidCode) || errx.KindOf(err) != errx.KindInvalid {
				t.Errorf("错误码/分类不符：%v", err)
			}
		})
	}
}

func TestLoadEmptyYaml(t *testing.T) {
	cm := mustManager(t, Yaml)
	var cfg testConfig
	if err := cm.Load(writeTemp(t, ""), &cfg); err != nil {
		t.Fatalf("空 YAML 应视为成功：%v", err)
	}
	if cfg != (testConfig{}) {
		t.Errorf("空 YAML 应保持零值：%+v", cfg)
	}
}

func TestLoadDirectory(t *testing.T) {
	for _, tc := range formatCases {
		t.Run(tc.name, func(t *testing.T) {
			cm := mustManager(t, tc.format)
			var cfg testConfig
			if err := cm.Load(t.TempDir(), &cfg); err == nil {
				t.Error("读取目录应返回错误")
			}
		})
	}
}

func TestLoadFileContentPersisted(t *testing.T) {
	cm := mustManager(t, Toml)
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(formatCases[0].valid), 0o600); err != nil {
		t.Fatalf("写临时配置文件失败：%v", err)
	}
	var cfg testConfig
	if err := cm.Load(path, &cfg); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("绑定结果不符：%+v", cfg)
	}
}
