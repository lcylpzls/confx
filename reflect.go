package confx

import (
	"reflect"
	"strings"
	"time"
)

// fieldName 返回字段在指定 tag 下声明的键名。
func fieldName(f reflect.StructField, tag string) string {
	name := strings.SplitN(f.Tag.Get(tag), ",", 2)[0]
	if name == "" {
		return f.Name
	}
	return name
}

// isGroup 判断类型是否作为子分组处理（结构体小节，time.Time 除外）。
func isGroup(t reflect.Type) bool {
	if t.Kind() != reflect.Struct {
		return false
	}
	return t != reflect.TypeOf(time.Time{})
}

// collectKeys 收集结构体按 tag 与分隔符展开后的全部声明字段路径。
func collectKeys(typ reflect.Type, tag, sep string) map[string]bool {
	keys := map[string]bool{}
	collectKeysRec(typ, tag, sep, "", keys)
	return keys
}

func collectKeysRec(typ reflect.Type, tag, sep, prefix string, keys map[string]bool) {
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.PkgPath != "" || strings.SplitN(f.Tag.Get(tag), ",", 2)[0] == "-" {
			continue
		}
		path := fieldName(f, tag)
		if prefix != "" {
			path = prefix + sep + path
		}
		ft := f.Type
		if ft.Kind() == reflect.Ptr {
			ft = ft.Elem()
		}
		if ft.Kind() == reflect.Slice {
			ft = ft.Elem()
		}
		if isGroup(ft) {
			keys[path] = true
			collectKeysRec(ft, tag, sep, path, keys)
			continue
		}
		keys[path] = true
	}
}
