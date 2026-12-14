package core

import (
	"bytes"
	"reflect"
	"sort"

	"github.com/lcylpzls/errx"
	"gopkg.in/ini.v1"
)

// loadIni 加载 INI 配置文件并绑定到 out。
func loadIni(path string, out any, allowUnknownKeys bool) error {
	data, err := readConfigFile(path)
	if err != nil {
		return err
	}
	return parseIni(data, out, allowUnknownKeys)
}

// parseIni 解析 INI 字节并绑定到 out，可选择是否校验未声明字段。
func parseIni(data []byte, out any, allowUnknownKeys bool) error {
	cfg, err := ini.Load(data)
	if err != nil {
		return errx.WrapCode(err, CodeInvalidINI, "INI 解析失败")
	}
	if err := cfg.StrictMapTo(out); err != nil {
		return errx.WrapCode(err, CodeInvalidINI, "INI 绑定失败")
	}
	if allowUnknownKeys {
		return nil
	}
	if unknown := iniUnknownKeys(cfg, reflect.TypeOf(out).Elem()); len(unknown) > 0 {
		return unknownKeyErr(unknown)
	}
	return nil
}

// saveIni 将 data 序列化为 INI 并写入 path。
func saveIni(path string, data any) error {
	cfg := ini.Empty()
	if err := cfg.ReflectFrom(pointerOf(data)); err != nil {
		return errx.WrapCode(err, CodeInvalidINI, "INI 序列化失败")
	}
	var buf bytes.Buffer
	_, _ = cfg.WriteTo(&buf)
	return writeConfigFile(path, buf.Bytes())
}

// iniUnknownKeys 返回 INI 文件中未在结构体中声明的字段路径。
func iniUnknownKeys(cfg *ini.File, typ reflect.Type) []string {
	expected := collectKeys(typ, "ini", ".")
	var unknown []string
	for _, sec := range cfg.Sections() {
		name := sec.Name()
		if name == ini.DefaultSection {
			name = ""
		}
		if name != "" && !expected[name] {
			unknown = append(unknown, name)
		}
		for _, key := range sec.Keys() {
			path := key.Name()
			if name != "" {
				path = name + "." + path
			}
			if !expected[path] {
				unknown = append(unknown, path)
			}
		}
	}
	sort.Strings(unknown)
	return unknown
}
