package core

import (
	"bytes"
	"errors"
	"io"
	"strings"

	"github.com/lcylpzls/errx"
	"gopkg.in/yaml.v3"
)

// loadYaml 加载 YAML 配置文件并绑定到 out。
func loadYaml(path string, out any, allowUnknownKeys bool) error {
	data, err := readConfigFile(path)
	if err != nil {
		return err
	}
	return parseYaml(data, out, allowUnknownKeys)
}

// parseYaml 解析 YAML 字节并绑定到 out，可选择是否校验未声明字段。
func parseYaml(data []byte, out any, allowUnknownKeys bool) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(!allowUnknownKeys)
	if err := dec.Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		var yerr *yaml.TypeError
		if errors.As(err, &yerr) && strings.Contains(err.Error(), "not found in type") {
			return errx.WrapCode(err, CodeUnknownKey, "配置包含未声明字段")
		}
		return errx.WrapCode(err, CodeInvalidYAML, "YAML 解析失败")
	}
	return nil
}

// saveYaml 将 data 序列化为 YAML 并写入 path。
func saveYaml(path string, data any) error {
	buf, err := yamlMarshalSafe(data)
	if err != nil {
		return errx.WrapCode(err, CodeInvalidYAML, "YAML 序列化失败")
	}
	return writeConfigFile(path, buf)
}

// yamlMarshalSafe 包装 yaml.Marshal，将不支持类型的 panic 转为错误。
func yamlMarshalSafe(data any) (buf []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errx.NewCodef(CodeInvalidYAML, "不支持的 YAML 值：%v", r)
		}
	}()
	return yaml.Marshal(data)
}
