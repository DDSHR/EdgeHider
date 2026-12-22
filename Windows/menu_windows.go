package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

type settings struct {
	Apps     map[string]side
	Width    int32
	Peek     int32
	Delay    int64
	Disabled bool
}

var cfg = settings{Apps: map[string]side{}, Width: 6, Delay: 500}
var configPath string

func load() {
	dir, e := os.UserConfigDir()
	if e != nil {
		return
	}
	configPath = filepath.Join(dir, "EdgeHider", "settings.json")
	b, e := os.ReadFile(configPath)
	var c settings
	if e == nil && json.Unmarshal(b, &c) == nil && c.Apps != nil && c.Peek >= 0 && c.Peek <= 30 && c.Width >= 1 && c.Width <= 30 && c.Delay >= 100 && c.Delay <= 5000 {
		cfg = c
		paused = c.Disabled
	}
}
func save() {
	b, _ := json.MarshalIndent(cfg, "", "  ")
	tmp := configPath + ".tmp"
	if configPath == "" || os.MkdirAll(filepath.Dir(configPath), 0700) != nil || os.WriteFile(tmp, b, 0600) != nil || os.Rename(tmp, configPath) != nil {
		alert("无法保存设置，本次修改仅在退出前有效。")
	}
}
func alert(s string) {
	win("MessageBoxW", 0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("EdgeHider"))), 0x30)
}

var apps map[string]bool
var enumerate = syscall.NewCallback(func(h, _ uintptr) uintptr {
	if normal(h) {
		if path := executable(pid(h)); path != "" {
			apps[path] = true
		}
	}
	return 1
})

func menu(hwnd uintptr) {
	if inMenu {
		return
	}
	inMenu = true
	defer func() { inMenu = false; leave = dwell{}; hover = dwell{} }()
	root := win("CreatePopupMenu")
	defer win("DestroyMenu", root)
	actions := []func(){nil}
	add := func(m uintptr, label string, checked bool, fn func()) {
		flags := uintptr(0)
		if checked {
			flags = 8
		}
		if fn == nil {
			flags |= 1
		}
		actions = append(actions, fn)
		win("AppendMenuW", m, flags, uintptr(len(actions)-1), uintptr(unsafe.Pointer(wide(strings.ReplaceAll(label, "&", "&&")))))
	}
	sub := func(label string) uintptr {
		m := win("CreatePopupMenu")
		win("AppendMenuW", root, 16, m, uintptr(unsafe.Pointer(wide(label))))
		return m
	}
	add(root, "启用边缘隐藏", !paused, func() {
		paused = !paused
		cfg.Disabled = paused
		if paused {
			restoreAll()
		}
		save()
	})
	add(root, fmt.Sprintf("恢复全部窗口（%d）", len(hidden)), false, restoreAll)
	for h, r := range hidden {
		add(root, "唤回 "+filepath.Base(r.path), false, func() { restore(h, r) })
	}
	apps = map[string]bool{}
	for path := range cfg.Apps {
		apps[path] = true
	}
	win("EnumWindows", enumerate, 0)
	names := []string{}
	for path := range apps {
		names = append(names, path)
	}
	sort.Strings(names)
	list := sub("选择应用")
	if len(names) == 0 {
		add(list, "请先打开普通窗口", false, nil)
	}
	for _, path := range names {
		_, on := cfg.Apps[path]
		add(list, filepath.Base(path), on, func() {
			if on {
				delete(cfg.Apps, path)
				for h, r := range hidden {
					if r.path == path {
						restore(h, r)
					}
				}
			} else {
				cfg.Apps[path] = automatic
			}
			save()
		})
	}
	for _, path := range names {
		selected, ok := cfg.Apps[path]
		if !ok {
			continue
		}
		m := sub("方向 · " + strings.ReplaceAll(filepath.Base(path), "&", "&&"))
		for i, label := range directions {
			add(m, label, selected == side(i), func() {
				cfg.Apps[path] = side(i)
				for h, r := range hidden {
					if r.path == path {
						restore(h, r)
					}
				}
				save()
			})
		}
	}
	widths := sub("唤回热区")
	for _, n := range []int32{3, 6, 10, 15, 20} {
		add(widths, fmt.Sprintf("%d px", n), n == cfg.Width, func() { cfg.Width = n; save() })
	}
	peeks := sub("露出边条")
	for _, n := range []int32{0, 1, 5, 10, 15, 20, 30} {
		label := fmt.Sprintf("%d px", n)
		if n == 0 {
			label = "完全隐藏"
		}
		add(peeks, label, n == cfg.Peek, func() { restoreAll(); cfg.Peek = n; save() })
	}
	delays := sub("隐藏延时")
	for _, n := range []int64{200, 500, 800, 1200, 2000} {
		add(delays, fmt.Sprintf("%d 毫秒", n), n == cfg.Delay, func() { cfg.Delay = n; save() })
	}
	add(root, "退出并恢复窗口", false, func() { win("DestroyWindow", hwnd) })
	var p point
	win("GetCursorPos", uintptr(unsafe.Pointer(&p)))
	win("SetForegroundWindow", hwnd)
	cmd := win("TrackPopupMenu", root, 0x102, uintptr(p.X), uintptr(p.Y), 0, hwnd, 0)
	win("PostMessageW", hwnd, 0, 0, 0)
	if cmd > 0 && cmd < uintptr(len(actions)) {
		actions[cmd]()
	}
}
