package core

import (
	"bytes"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/lcylpzls/errx"
)

// loadToml 加载 TOML 配置文件并绑定到 out。
func loadToml(path string, out any, allowUnknownKeys bool) error {
	data, err := readConfigFile(path)
	if err != nil {
		return err
	}
	return parseToml(data, out, allowUnknownKeys)
}

// parseToml 解析 TOML 字节并绑定到 out，可选择是否校验未声明字段。
func parseToml(data []byte, out any, allowUnknownKeys bool) error {
	md, err := toml.Decode(string(data), out)
	if err != nil {
		return errx.WrapCode(err, CodeInvalidTOML, "TOML 解析失败")
	}
	if allowUnknownKeys {
		return nil
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, 0, len(undecoded))
		for _, k := range undecoded {
			keys = append(keys, strings.Join(k, "."))
		}
		return unknownKeyErr(keys)
	}
	return nil
}

// saveToml 将 data 序列化为 TOML 并写入 path。
func saveToml(path string, data any) error {
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(data); err != nil {
		return errx.WrapCode(err, CodeInvalidTOML, "TOML 序列化失败")
	}
	return writeConfigFile(path, buf.Bytes())
}
