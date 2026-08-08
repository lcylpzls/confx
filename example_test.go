package confx_test

import (
	"fmt"

	"github.com/lcylpzls/confx"
)

func ExampleParse() {
	var cfg struct {
		Server struct {
			Host string `toml:"host"`
			Port int    `toml:"port"`
		} `toml:"server"`
	}
	data := []byte("[server]\nhost = \"127.0.0.1\"\nport = 8080\n")
	if err := confx.Parse(data, &cfg); err != nil {
		fmt.Println("解析失败：", err)
		return
	}
	fmt.Printf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	// Output:
	// 127.0.0.1:8080
}
