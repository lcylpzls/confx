package confx_test

import (
	"context"
	"testing"
	"time"

	"github.com/lcylpzls/confx"
)

// TestPublicAPI 黑盒冒烟测试：覆盖根包全部转发函数、类型别名与常量。
func TestPublicAPI(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cm, err := confx.NewConfigManager(confx.Toml,
		confx.WithAllowUnknownKeys(),
		confx.WithHotReload(ctx, time.Second, func(error) {}),
	)
	if err != nil || cm == nil {
		t.Fatalf("NewConfigManager 失败：%v", err)
	}

	type cfg struct {
		Name string `toml:"name"`
	}
	out := &cfg{}
	err = cm.Load("nonexistent.toml", out)
	if err == nil {
		t.Fatal("加载不存在文件应失败")
	}

	_ = confx.Yaml
	_ = confx.Conf
	_ = confx.Ini
	_ = confx.Json
	_ = confx.CodeReadFailed
	_ = confx.CodeInvalidTOML
	_ = confx.CodeInvalidYAML
	_ = confx.CodeInvalidConf
	_ = confx.CodeInvalidINI
	_ = confx.CodeInvalidJSON
	_ = confx.CodeUnknownKey
	_ = confx.CodeInvalidTarget
	_ = confx.CodeWriteFailed
	_ = confx.CodeUnsupportedFormat
	_ = confx.CodeInvalidOption
}
