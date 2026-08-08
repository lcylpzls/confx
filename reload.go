package confx

import (
	"context"
	"os"
	"reflect"
	"time"
)

// Option 配置管理器选项。
type Option func(*ConfigManager)

// WithHotReload 开启配置热重载：
// ctx 取消时停止监听并释放轮询 goroutine（程序退出前应调用 cancel 释放资源），
// interval 为轮询间隔，onChange 在每次重载后回调
// （err 为 nil 表示成功，非 nil 表示本次重载失败且保留旧配置）。
func WithHotReload(ctx context.Context, interval time.Duration, onChange func(err error)) Option {
	return func(m *ConfigManager) {
		m.reload = &reloader{ctx: ctx, interval: interval, onChange: onChange}
	}
}

// reloader 保存热重载配置。
type reloader struct {
	ctx      context.Context
	interval time.Duration
	onChange func(err error)
}

// watchTarget 是当前热重载监听目标。
type watchTarget struct {
	path    string
	out     any
	modTime time.Time
	size    int64
	stop    chan struct{}
}

// startWatchLocked 在 Load 成功后启动热重载监听，调用方需持有 m.mu。
func (m *ConfigManager) startWatchLocked(path string, out any) {
	if m.reload == nil {
		return
	}
	m.stopWatchLocked()
	w := &watchTarget{path: path, out: out, stop: make(chan struct{})}
	if info, err := os.Stat(path); err == nil {
		w.modTime = info.ModTime()
		w.size = info.Size()
	}
	m.watch = w
	go m.reload.run(m, w)
}

// stopWatchLocked 停止当前监听，调用方需持有 m.mu。
func (m *ConfigManager) stopWatchLocked() {
	if m.watch != nil {
		close(m.watch.stop)
		m.watch = nil
	}
}

// removeWatch 在 ctx 取消后清理已停止的监听目标。
func (m *ConfigManager) removeWatch(w *watchTarget) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.watch == w {
		m.watch = nil
	}
}

// refreshWatchLocked 在 Save 成功后刷新基线，避免自我触发重载，调用方需持有 m.mu。
func (m *ConfigManager) refreshWatchLocked(path string) {
	if m.watch == nil || m.watch.path != path {
		return
	}
	if info, err := os.Stat(path); err == nil {
		m.watch.modTime = info.ModTime()
		m.watch.size = info.Size()
	}
}

// run 轮询监听文件变化，直到 ctx 取消或监听被替换。
func (r *reloader) run(m *ConfigManager, w *watchTarget) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-r.ctx.Done():
			m.removeWatch(w)
			return
		case <-w.stop:
			return
		case <-ticker.C:
			r.check(m, w)
		}
	}
}

// check 检查一次文件变化并执行重载。
func (r *reloader) check(m *ConfigManager, w *watchTarget) {
	m.mu.Lock()
	info, err := os.Stat(w.path)
	if err != nil {
		m.mu.Unlock()
		r.notify(err)
		return
	}
	changed := !info.ModTime().Equal(w.modTime) || info.Size() != w.size
	if changed {
		w.modTime = info.ModTime()
		w.size = info.Size()
	}
	m.mu.Unlock()
	if !changed {
		return
	}
	swapped, err := m.reloadInto(w)
	if !swapped {
		return
	}
	r.notify(err)
}

// notify 调用重载回调；回调为空时跳过。
func (r *reloader) notify(err error) {
	if r.onChange != nil {
		r.onChange(err)
	}
}

// reloadInto 将文件加载到临时目标，监听仍有效时整体替换目标值。
func (m *ConfigManager) reloadInto(w *watchTarget) (bool, error) {
	rv := reflect.ValueOf(w.out)
	tmp := reflect.New(rv.Type().Elem())
	if err := m.load(w.path, tmp.Interface()); err != nil {
		return true, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.watch != w {
		return false, nil
	}
	rv.Elem().Set(tmp.Elem())
	return true, nil
}
