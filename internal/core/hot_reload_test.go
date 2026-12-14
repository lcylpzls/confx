package core

import (
	"context"
	"errors"
	testx "github.com/lcylpzls/testx"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lcylpzls/errx"
)

const (
	hotReloadV1 = "debug = true\n\n[server]\nhost = \"127.0.0.1\"\nport = 8080\n"
	hotReloadV2 = "debug = true\n\n[server]\nhost = \"127.0.0.1\"\nport = 9090\n# v2\n"
	hotReloadV3 = "debug = true\n\n[server]\nhost = \"127.0.0.1\"\nport = 9091\n# v3\n"
)

// collectNotify 构造非阻塞的错误回调与接收通道。
func collectNotify() (chan error, func(err error)) {
	ch := make(chan error, 16)
	return ch, func(err error) {
		select {
		case ch <- err:
		default:
		}
	}
}

func writeHotReloadFile(t *testing.T, path, content string) {
	t.Helper()
	// 先写临时文件再原子替换，避免热重载轮询读取到写入中间态。
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
		t.Fatalf("写临时配置文件失败：%v", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Fatalf("替换配置文件失败：%v", err)
	}
}

func TestHotReloadReloads(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch, onChange := collectNotify()
	cm, err := NewConfigManager(Toml, WithHotReload(ctx, 10*time.Millisecond, onChange))
	testx.RequireNoError(t, err)

	path := filepath.Join(t.TempDir(), "config.toml")
	writeHotReloadFile(t, path, hotReloadV1)
	var cfg testConfig
	if err := cm.Load(path, &cfg); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	writeHotReloadFile(t, path, hotReloadV2)
	select {
	case err := <-ch:
		testx.RequireNoError(t, err)

	case <-time.After(5 * time.Second):
		t.Fatal("等待重载超时")
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("配置未更新：%+v", cfg)
	}
}

func TestHotReloadAllowUnknownKeys(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch, onChange := collectNotify()
	cm, err := NewConfigManager(
		Toml,
		WithAllowUnknownKeys(),
		WithHotReload(ctx, 10*time.Millisecond, onChange),
	)
	testx.RequireNoError(t, err)

	path := filepath.Join(t.TempDir(), "config.toml")
	writeHotReloadFile(t, path, hotReloadV1+"unknown = 1\n")
	var cfg testConfig
	if err := cm.Load(path, &cfg); err != nil {
		t.Fatalf("宽容模式 Load 失败：%v", err)
	}
	writeHotReloadFile(t, path, hotReloadV2+"unknown = 2\n")
	select {
	case err := <-ch:
		testx.RequireNoError(t, err)

	case <-time.After(5 * time.Second):
		t.Fatal("等待宽容模式重载超时")
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("宽容模式重载未更新配置：%+v", cfg)
	}
}

func TestHotReloadErrorKeepsOldConfig(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch, onChange := collectNotify()
	cm, err := NewConfigManager(Toml, WithHotReload(ctx, 10*time.Millisecond, onChange))
	testx.RequireNoError(t, err)

	path := filepath.Join(t.TempDir(), "config.toml")
	writeHotReloadFile(t, path, hotReloadV1)
	var cfg testConfig
	if err := cm.Load(path, &cfg); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	writeHotReloadFile(t, path, "[server\nport = bad\n")
	select {
	case err := <-ch:
		testx.RequireError(t, err)

	case <-time.After(5 * time.Second):
		t.Fatal("等待失败回调超时")
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("失败重载不应修改配置：%+v", cfg)
	}
	writeHotReloadFile(t, path, hotReloadV2)
	select {
	case err := <-ch:
		testx.RequireNoError(t, err)

	case <-time.After(5 * time.Second):
		t.Fatal("等待修复后重载超时")
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("修复后配置未更新：%+v", cfg)
	}
}

func TestHotReloadFileRemoved(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch, onChange := collectNotify()
	cm, err := NewConfigManager(Toml, WithHotReload(ctx, 10*time.Millisecond, onChange))
	testx.RequireNoError(t, err)

	path := filepath.Join(t.TempDir(), "config.toml")
	writeHotReloadFile(t, path, hotReloadV1)
	var cfg testConfig
	if err := cm.Load(path, &cfg); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("删除配置文件失败：%v", err)
	}
	select {
	case err := <-ch:
		testx.RequireError(t, err)

	case <-time.After(5 * time.Second):
		t.Fatal("等待删除回调超时")
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("文件删除不应修改配置：%+v", cfg)
	}
}

func TestHotReloadSaveNoSelfTrigger(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var calls atomic.Int32
	cm, err := NewConfigManager(Toml, WithHotReload(ctx, 20*time.Millisecond, func(err error) {
		calls.Add(1)
	}))
	testx.RequireNoError(t, err)

	path := filepath.Join(t.TempDir(), "config.toml")
	writeHotReloadFile(t, path, hotReloadV1)
	var cfg testConfig
	if err := cm.Load(path, &cfg); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	if err := cm.Save(path, wantConfig()); err != nil {
		t.Fatalf("Save 失败：%v", err)
	}
	time.Sleep(300 * time.Millisecond)
	if calls.Load() != 0 {
		t.Errorf("Save 不应触发重载：%d", calls.Load())
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("配置不应被修改：%+v", cfg)
	}
}

func TestHotReloadReplacesWatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch, onChange := collectNotify()
	cm, err := NewConfigManager(Toml, WithHotReload(ctx, 10*time.Millisecond, onChange))
	testx.RequireNoError(t, err)

	dir := t.TempDir()
	pathA := filepath.Join(dir, "a.toml")
	pathB := filepath.Join(dir, "b.toml")
	writeHotReloadFile(t, pathA, hotReloadV1)
	writeHotReloadFile(t, pathB, hotReloadV1)
	var cfg testConfig
	if err := cm.Load(pathA, &cfg); err != nil {
		t.Fatalf("Load A 失败：%v", err)
	}
	if err := cm.Load(pathB, &cfg); err != nil {
		t.Fatalf("Load B 失败：%v", err)
	}
	writeHotReloadFile(t, pathA, hotReloadV2)
	time.Sleep(120 * time.Millisecond)
	select {
	case err := <-ch:
		t.Fatalf("旧监听不应回调：%v", err)
	default:
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("旧监听不应覆盖配置：%+v", cfg)
	}
	writeHotReloadFile(t, pathB, hotReloadV2)
	select {
	case err := <-ch:
		testx.RequireNoError(t, err)

	case <-time.After(5 * time.Second):
		t.Fatal("等待新监听重载超时")
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("新监听配置未更新：%+v", cfg)
	}
}

func TestHotReloadChangeDuringPending(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch, onChange := collectNotify()
	cm, err := NewConfigManager(Toml, WithHotReload(ctx, 50*time.Millisecond, onChange))
	testx.RequireNoError(t, err)

	path := filepath.Join(t.TempDir(), "config.toml")
	writeHotReloadFile(t, path, hotReloadV1)
	var cfg testConfig
	if err := cm.Load(path, &cfg); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	writeHotReloadFile(t, path, hotReloadV2)
	writeHotReloadFile(t, path, hotReloadV3)
	select {
	case err := <-ch:
		testx.RequireNoError(t, err)

	case <-time.After(5 * time.Second):
		t.Fatal("等待最终版本重载超时")
	}
	if cfg.Server.Port != 9091 {
		t.Errorf("应重载到最终版本：%+v", cfg)
	}
}

func TestHotReloadCancelStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ch, onChange := collectNotify()
	cm, err := NewConfigManager(Toml, WithHotReload(ctx, 10*time.Millisecond, onChange))
	testx.RequireNoError(t, err)

	path := filepath.Join(t.TempDir(), "config.toml")
	writeHotReloadFile(t, path, hotReloadV1)
	var cfg testConfig
	if err := cm.Load(path, &cfg); err != nil {
		t.Fatalf("Load 失败：%v", err)
	}
	cancel()
	deadline := time.Now().Add(3 * time.Second)
	for {
		cm.mu.Lock()
		stopped := cm.watch == nil
		cm.mu.Unlock()
		if stopped {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("监听未在取消后停止")
		}
		time.Sleep(5 * time.Millisecond)
	}
	writeHotReloadFile(t, path, hotReloadV2)
	time.Sleep(120 * time.Millisecond)
	select {
	case err := <-ch:
		t.Fatalf("取消后不应回调：%v", err)
	default:
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("取消后配置不应被修改：%+v", cfg)
	}
}

func TestNewConfigManagerInvalidHotReload(t *testing.T) {
	ctx := context.Background()
	var nilCtx context.Context // 用于验证 nil ctx 的非法选项校验
	opts := []Option{
		WithHotReload(nilCtx, time.Second, nil),
		WithHotReload(ctx, 0, nil),
	}
	for _, opt := range opts {
		cm, err := NewConfigManager(Toml, opt)
		if cm != nil || !errx.Is(err, CodeInvalidOption) || errx.KindOf(err) != errx.KindInvalid {
			t.Errorf("非法选项应返回 CodeInvalidOption：%v", err)
		}
	}
}

func TestNewConfigManagerNilOption(t *testing.T) {
	cm, err := NewConfigManager(Toml, nil)
	if err != nil || cm == nil {
		t.Errorf("nil 选项应被忽略：%v", err)
	}
}

func TestReloadNotifyNilCallback(t *testing.T) {
	r := &reloader{onChange: nil}
	r.notify(errors.New("重载失败")) // 不应 panic
}

func TestReloadIntoStoppedWatch(t *testing.T) {
	cm, err := NewConfigManager(Toml)
	testx.RequireNoError(t, err)

	path := writeTemp(t, hotReloadV1)
	var cfg testConfig
	w := &watchTarget{path: path, out: &cfg}
	cm.watch = nil
	swapped, err := cm.reloadInto(w)
	if swapped || err != nil {
		t.Errorf("已停止的监听不应写入：swapped=%v err=%v", swapped, err)
	}
}

func TestReloadCheckStopped(t *testing.T) {
	cm, err := NewConfigManager(Toml)
	testx.RequireNoError(t, err)

	notified := false
	cm.reload = &reloader{interval: time.Millisecond, onChange: func(err error) {
		notified = true
	}}
	path := writeTemp(t, hotReloadV1)
	info, err := os.Stat(path)
	testx.RequireNoError(t, err)

	var cfg testConfig
	w := &watchTarget{
		path:           path,
		out:            &cfg,
		pending:        true,
		pendingModTime: info.ModTime(),
		pendingSize:    info.Size(),
	}
	cm.watch = nil
	cm.reload.check(cm, w)
	testx.False(t, notified)

}

func TestReloadCheckPendingChanged(t *testing.T) {
	cm, err := NewConfigManager(Toml)
	testx.RequireNoError(t, err)

	notified := false
	cm.reload = &reloader{onChange: func(err error) {
		notified = true
	}}
	path := writeTemp(t, hotReloadV1)
	info, err := os.Stat(path)
	testx.RequireNoError(t, err)

	var cfg testConfig
	w := &watchTarget{
		path:           path,
		out:            &cfg,
		pending:        true,
		pendingModTime: info.ModTime().Add(-time.Hour),
		pendingSize:    info.Size() + 1,
	}
	cm.watch = w
	cm.reload.check(cm, w)
	testx.False(t, notified)

	if !w.pending {
		t.Error("应保持待确认状态")
	}
}

func TestRefreshWatchClearsPending(t *testing.T) {
	cm, err := NewConfigManager(Toml)
	testx.RequireNoError(t, err)

	path := writeTemp(t, hotReloadV1)
	info, err := os.Stat(path)
	testx.RequireNoError(t, err)

	var cfg testConfig
	w := &watchTarget{path: path, out: &cfg, pending: true}
	cm.watch = w
	cm.refreshWatchLocked(path)
	if w.pending {
		t.Error("刷新基线后应清除待确认状态")
	}
	if !w.modTime.Equal(info.ModTime()) || w.size != info.Size() {
		t.Error("基线应更新为当前文件状态")
	}
}
