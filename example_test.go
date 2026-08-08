package confx_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/lcylpzls/confx"
)

func ExampleConfigManager_Load() {
	cm, err := confx.NewConfigManager(confx.Toml)
	if err != nil {
		fmt.Println("初始化失败：", err)
		return
	}
	var cfg struct {
		Server struct {
			Host string `toml:"host"`
			Port int    `toml:"port"`
		} `toml:"server"`
	}
	path := filepath.Join(os.TempDir(), "confx-example.toml")
	data := []byte("[server]\nhost = \"127.0.0.1\"\nport = 8080\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		fmt.Println("写临时文件失败：", err)
		return
	}
	defer os.Remove(path)
	if err := cm.Load(path, &cfg); err != nil {
		fmt.Println("加载失败：", err)
		return
	}
	fmt.Printf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	// Output:
	// 127.0.0.1:8080
}
