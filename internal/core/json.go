package core

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/lcylpzls/errx"
)

// loadJson 加载 JSON 配置文件并绑定到 out。
func loadJson(path string, out any, allowUnknownKeys bool) error {
	data, err := readConfigFile(path)
	if err != nil {
		return err
	}
	return parseJson(data, out, allowUnknownKeys)
}

// parseJson 解析 JSON 字节并绑定到 out，可选择是否校验未声明字段。
func parseJson(data []byte, out any, allowUnknownKeys bool) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	if !allowUnknownKeys {
		dec.DisallowUnknownFields()
	}
	if err := dec.Decode(out); err != nil {
		if strings.Contains(err.Error(), "unknown field") {
			return errx.WrapCode(err, CodeUnknownKey, "配置包含未声明字段")
		}
		return errx.WrapCode(err, CodeInvalidJSON, "JSON 解析失败")
	}
	return nil
}

// saveJson 将 data 序列化为 JSON 并写入 path。
func saveJson(path string, data any) error {
	buf, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return errx.WrapCode(err, CodeInvalidJSON, "JSON 序列化失败")
	}
	return writeConfigFile(path, buf)
}
