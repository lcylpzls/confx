package confx

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/lcylpzls/errx"
)

// loadJson 加载 JSON 配置文件并绑定到 out。
func loadJson(path string, out any) error {
	data, err := readConfigFile(path)
	if err != nil {
		return err
	}
	return parseJson(data, out)
}

// parseJson 解析 JSON 字节并绑定到 out，严格校验未声明字段。
func parseJson(data []byte, out any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		if strings.Contains(err.Error(), "unknown field") {
			return errx.Wrap(err, errx.KindInvalid, CodeUnknownKey, "配置包含未声明字段")
		}
		return errx.Wrap(err, errx.KindInvalid, CodeInvalidJSON, "JSON 解析失败")
	}
	return nil
}

// saveJson 将 data 序列化为 JSON 并写入 path。
func saveJson(path string, data any) error {
	buf, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return errx.Wrap(err, errx.KindInvalid, CodeInvalidJSON, "JSON 序列化失败")
	}
	return writeConfigFile(path, buf)
}
