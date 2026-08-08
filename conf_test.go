package confx

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/lcylpzls/errx"
)

type richConfConfig struct {
	Str     string     `conf:"str"`
	BoolV   bool       `conf:"bool"`
	IntV    int        `conf:"int"`
	UintV   uint       `conf:"uint"`
	FloatV  float64    `conf:"float"`
	TimeV   time.Time  `conf:"time"`
	PtrV    *int       `conf:"ptr"`
	ListV   []string   `conf:"list"`
	IntList []int      `conf:"ints"`
	Group   *richGroup `conf:"group"`
	NoTag   string
	Skip    string `conf:"-"`
	hidden  string
}

type richGroup struct {
	Val string `conf:"val"`
}

func TestLoadConfRich(t *testing.T) {
	cm := mustManager(t, Conf)
	data := "str = hello\n" +
		"bool = true\n" +
		"int = -42\n" +
		"uint = 42\n" +
		"float = 3.14\n" +
		"time = 2026-08-08T12:00:00Z\n" +
		"ptr = 7\n" +
		"list = a, , c\n" +
		"ints = 1, 2, 3\n" +
		"group.val = ok\n" +
		"NoTag = x\n"
	var cfg richConfConfig
	if err := cm.Load(writeTemp(t, data), &cfg); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	if cfg.Str != "hello" || !cfg.BoolV || cfg.IntV != -42 || cfg.UintV != 42 || cfg.FloatV != 3.14 {
		t.Errorf("标量字段不符：%+v", cfg)
	}
	wantTime := time.Date(2026, 8, 8, 12, 0, 0, 0, time.UTC)
	if !cfg.TimeV.Equal(wantTime) {
		t.Errorf("时间字段不符：%v", cfg.TimeV)
	}
	if cfg.PtrV == nil || *cfg.PtrV != 7 {
		t.Errorf("指针字段不符：%v", cfg.PtrV)
	}
	if !reflect.DeepEqual(cfg.ListV, []string{"a", "c"}) {
		t.Errorf("切片字段不符：%v", cfg.ListV)
	}
	if !reflect.DeepEqual(cfg.IntList, []int{1, 2, 3}) {
		t.Errorf("整型切片字段不符：%v", cfg.IntList)
	}
	if cfg.Group == nil || cfg.Group.Val != "ok" {
		t.Errorf("分组字段不符：%+v", cfg.Group)
	}
	if cfg.NoTag != "x" {
		t.Errorf("无 tag 字段不符：%q", cfg.NoTag)
	}
}

func TestSaveConfRichRoundTrip(t *testing.T) {
	cm := mustManager(t, Conf)
	cfg := richConfConfig{
		Str:     "hello",
		BoolV:   true,
		IntV:    -42,
		UintV:   42,
		FloatV:  3.14,
		TimeV:   time.Date(2026, 8, 8, 12, 0, 0, 0, time.UTC),
		PtrV:    intPtr(7),
		ListV:   []string{"a", "b", "c"},
		IntList: []int{1, 2, 3},
		Group:   &richGroup{Val: "ok"},
		NoTag:   "x",
		hidden:  "内部字段",
	}
	path := filepath.Join(t.TempDir(), "config")
	if err := cm.Save(path, cfg); err != nil {
		t.Fatalf("Save 失败：%v", err)
	}
	var got richConfConfig
	if err := cm.Load(path, &got); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	want := cfg
	want.hidden = ""
	if !reflect.DeepEqual(got, want) {
		t.Errorf("往返结果不符：\n got %+v\nwant %+v", got, want)
	}
	if got.hidden != "" {
		t.Errorf("未导出字段不应序列化：%q", got.hidden)
	}
}

func TestLoadConfNilGroup(t *testing.T) {
	cm := mustManager(t, Conf)
	data := "str = x\n"
	var cfg richConfConfig
	if err := cm.Load(writeTemp(t, data), &cfg); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	if cfg.Str != "x" || cfg.PtrV != nil || cfg.ListV != nil || cfg.IntList != nil || cfg.Group != nil {
		t.Errorf("缺失字段应保持零值：%+v", cfg)
	}
}

func TestLoadConfValueErrors(t *testing.T) {
	cm := mustManager(t, Conf)
	cases := []string{
		"bool = maybe\n",
		"uint = -1\n",
		"float = abc\n",
		"time = not-a-time\n",
		"ints = 1, abc\n",
	}
	for _, data := range cases {
		var cfg richConfConfig
		if err := cm.Load(writeTemp(t, data), &cfg); !errx.Is(err, CodeInvalidConf) {
			t.Errorf("内容 %q 应返回 CodeInvalidConf：%v", data, err)
		}
	}
}

func TestLoadConfTargetNotStruct(t *testing.T) {
	cm := mustManager(t, Conf)
	var n int
	if err := cm.Load(writeTemp(t, ""), &n); !errx.Is(err, CodeInvalidConf) {
		t.Errorf("非结构体目标应返回 CodeInvalidConf：%v", err)
	}
}

func TestLoadConfUnsupportedField(t *testing.T) {
	cm := mustManager(t, Conf)
	var cfg struct {
		Str string         `conf:"str"`
		Map map[string]any `conf:"map"`
	}
	err := cm.Load(writeTemp(t, "str = x\nmap = y\n"), &cfg)
	if !errx.Is(err, CodeInvalidConf) {
		t.Errorf("不支持的类型应返回 CodeInvalidConf：%v", err)
	}
}

func TestSaveConfUnsupportedData(t *testing.T) {
	cm := mustManager(t, Conf)
	err := cm.Save(filepath.Join(t.TempDir(), "config"), map[string]string{"a": "b"})
	if !errx.Is(err, CodeInvalidConf) {
		t.Errorf("非结构体数据应返回 CodeInvalidConf：%v", err)
	}
}

func TestSaveConfUnsupportedField(t *testing.T) {
	cm := mustManager(t, Conf)
	cfg := struct {
		Str string         `conf:"str"`
		Map map[string]any `conf:"map"`
	}{Str: "x", Map: map[string]any{"k": "v"}}
	err := cm.Save(filepath.Join(t.TempDir(), "config"), cfg)
	if !errx.Is(err, CodeInvalidConf) {
		t.Errorf("不支持的类型应返回 CodeInvalidConf：%v", err)
	}
}

func TestSaveConfNilPointerFields(t *testing.T) {
	cm := mustManager(t, Conf)
	cfg := richConfConfig{Str: "x", NoTag: "y"}
	path := filepath.Join(t.TempDir(), "config")
	if err := cm.Save(path, cfg); err != nil {
		t.Fatalf("Save 失败：%v", err)
	}
	var got richConfConfig
	if err := cm.Load(path, &got); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	if got.Str != "x" || got.NoTag != "y" || got.PtrV != nil ||
		got.ListV != nil || got.IntList != nil || got.Group != nil {
		t.Errorf("空字段应保持零值：%+v", got)
	}
}

func TestSaveConfGroupError(t *testing.T) {
	cm := mustManager(t, Conf)
	type badGroup struct {
		Map map[string]any `conf:"map"`
	}
	cfg := struct {
		Group *badGroup `conf:"group"`
	}{Group: &badGroup{Map: map[string]any{"k": "v"}}}
	err := cm.Save(filepath.Join(t.TempDir(), "config"), cfg)
	if !errx.Is(err, CodeInvalidConf) {
		t.Errorf("分组内不支持的类型应返回 CodeInvalidConf：%v", err)
	}
}

func TestFormatConfValueNilPointer(t *testing.T) {
	var p *int
	s, err := formatConfValue(reflect.ValueOf(p))
	if err != nil || s != "" {
		t.Errorf("空指针应返回空串：%q, %v", s, err)
	}
}

func TestFormatConfValueSliceError(t *testing.T) {
	v := reflect.ValueOf([]map[string]any{nil})
	if _, err := formatConfValue(v); err == nil {
		t.Error("不支持的切片元素应返回错误")
	}
}

func TestReflectConfNilPointer(t *testing.T) {
	buf, err := encodeConf((*richGroup)(nil))
	if err != nil || len(buf) != 0 {
		t.Errorf("空指针应输出空内容：%q, %v", buf, err)
	}
}

func TestCollectKeysPointer(t *testing.T) {
	keys := collectKeys(reflect.TypeOf((*richGroup)(nil)), "conf", ".")
	if !keys["val"] {
		t.Error("指针类型应展开为结构体字段")
	}
}

func intPtr(v int) *int {
	return &v
}
