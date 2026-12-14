package core

import (
	"bytes"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lcylpzls/errx"
	"github.com/magiconair/properties"
)

// loadConf 加载 properties 配置文件并绑定到 out。
func loadConf(path string, out any, allowUnknownKeys bool) error {
	data, err := readConfigFile(path)
	if err != nil {
		return err
	}
	return parseConf(data, out, allowUnknownKeys)
}

// parseConf 解析 properties 字节并绑定到 out，可选择是否校验未声明字段。
func parseConf(data []byte, out any, allowUnknownKeys bool) error {
	p, err := properties.Load(data, properties.UTF8)
	if err != nil {
		return errx.WrapCode(err, CodeInvalidConf, "CONF 解析失败")
	}
	p.DisableExpansion = true
	if !allowUnknownKeys {
		expected := collectKeys(reflect.TypeOf(out).Elem(), "conf", ".")
		var unknown []string
		for _, key := range p.Keys() {
			if !expected[key] {
				unknown = append(unknown, key)
			}
		}
		if len(unknown) > 0 {
			sort.Strings(unknown)
			return unknownKeyErr(unknown)
		}
	}
	if err := bindConf(p, out); err != nil {
		return errx.WrapCode(err, CodeInvalidConf, "CONF 绑定失败")
	}
	return nil
}

// saveConf 将 data 序列化为 properties 并写入 path。
func saveConf(path string, data any) error {
	buf, err := encodeConf(data)
	if err != nil {
		return errx.WrapCode(err, CodeInvalidConf, "CONF 序列化失败")
	}
	return writeConfigFile(path, buf)
}

// bindConf 将 properties 键值绑定到结构体。
func bindConf(p *properties.Properties, out any) error {
	return bindConfRec(reflect.ValueOf(out), p, "")
}

func bindConfRec(v reflect.Value, p *properties.Properties, prefix string) error {
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return errx.NewCodef(CodeInvalidTarget, "配置目标必须是结构体，实际为 %s", v.Kind())
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" || strings.SplitN(f.Tag.Get("conf"), ",", 2)[0] == "-" {
			continue
		}
		path := fieldName(f, "conf")
		if prefix != "" {
			path = prefix + "." + path
		}
		fv := v.Field(i)
		ft := f.Type
		if ft.Kind() == reflect.Ptr {
			ft = ft.Elem()
		}
		if isGroup(ft) {
			if fv.Kind() == reflect.Ptr && fv.IsNil() && !hasConfPrefix(p, path) {
				continue
			}
			if err := bindConfRec(fv, p, path); err != nil {
				return err
			}
			continue
		}
		raw, ok := p.Get(path)
		if !ok {
			continue
		}
		if err := setConfValue(fv, raw); err != nil {
			return errx.Wrap(err, errx.KindInvalid, CodeInvalidConf, "字段 "+path)
		}
	}
	return nil
}

// hasConfPrefix 判断 properties 中是否存在指定分组前缀的键。
func hasConfPrefix(p *properties.Properties, prefix string) bool {
	for _, key := range p.Keys() {
		if strings.HasPrefix(key, prefix+".") {
			return true
		}
	}
	return false
}

// setConfValue 将字符串值设置到字段。
func setConfValue(v reflect.Value, raw string) error {
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		return setConfValue(v.Elem(), raw)
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString(raw)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return err
		}
		v.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, v.Type().Bits())
		if err != nil {
			return err
		}
		v.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(raw, 10, v.Type().Bits())
		if err != nil {
			return err
		}
		v.SetUint(n)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(raw, v.Type().Bits())
		if err != nil {
			return err
		}
		v.SetFloat(f)
	case reflect.Slice:
		return setConfSlice(v, raw)
	default:
		if v.Type() == reflect.TypeOf(time.Time{}) {
			tm, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				return err
			}
			v.Set(reflect.ValueOf(tm))
			return nil
		}
		return errx.NewCodef(CodeInvalidConf, "不支持的类型 %s", v.Type())
	}
	return nil
}

// setConfSlice 将逗号分隔的字符串设置到切片字段。
func setConfSlice(v reflect.Value, raw string) error {
	parts := strings.Split(raw, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		if item := strings.TrimSpace(part); item != "" {
			items = append(items, item)
		}
	}
	slice := reflect.MakeSlice(v.Type(), len(items), len(items))
	for idx, item := range items {
		if err := setConfValue(slice.Index(idx), item); err != nil {
			return err
		}
	}
	v.Set(slice)
	return nil
}

// encodeConf 将结构体序列化为 properties 字节。
func encodeConf(data any) ([]byte, error) {
	p := properties.NewProperties()
	p.DisableExpansion = true
	if err := reflectConf(p, reflect.ValueOf(data), ""); err != nil {
		return nil, err
	}
	p.Sort()
	var buf bytes.Buffer
	_, _ = p.Write(&buf, properties.UTF8)
	return buf.Bytes(), nil
}

// reflectConf 将结构体字段写入 properties。
func reflectConf(p *properties.Properties, v reflect.Value, prefix string) error {
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return errx.NewCodef(CodeInvalidConf, "配置数据必须是结构体，实际为 %s", v.Kind())
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" || strings.SplitN(f.Tag.Get("conf"), ",", 2)[0] == "-" {
			continue
		}
		path := fieldName(f, "conf")
		if prefix != "" {
			path = prefix + "." + path
		}
		fv := v.Field(i)
		ft := f.Type
		if ft.Kind() == reflect.Ptr {
			if fv.IsNil() {
				continue
			}
			ft = ft.Elem()
		}
		if isGroup(ft) {
			if err := reflectConf(p, fv, path); err != nil {
				return err
			}
			continue
		}
		if fv.Kind() == reflect.Slice && fv.Len() == 0 {
			continue
		}
		value, err := formatConfValue(fv)
		if err != nil {
			return err
		}
		_, _, _ = p.Set(path, value)
	}
	return nil
}

// formatConfValue 将字段值格式化为 properties 字符串。
func formatConfValue(v reflect.Value) (string, error) {
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return "", nil
		}
		return formatConfValue(v.Elem())
	}
	switch v.Kind() {
	case reflect.String:
		return v.String(), nil
	case reflect.Bool:
		return strconv.FormatBool(v.Bool()), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10), nil
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'g', -1, v.Type().Bits()), nil
	case reflect.Slice:
		parts := make([]string, 0, v.Len())
		for i := 0; i < v.Len(); i++ {
			item, err := formatConfValue(v.Index(i))
			if err != nil {
				return "", err
			}
			parts = append(parts, item)
		}
		return strings.Join(parts, ","), nil
	default:
		if v.Type() == reflect.TypeOf(time.Time{}) {
			return v.Interface().(time.Time).Format(time.RFC3339), nil
		}
		return "", errx.NewCodef(CodeInvalidConf, "不支持的类型 %s", v.Type())
	}
}
