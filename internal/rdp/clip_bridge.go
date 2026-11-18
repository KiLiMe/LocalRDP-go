package rdp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/lxn/win"
	"localrdp/internal/win32"
)

type dropFiles struct {
	PFiles uint32
	Pt     win.POINT
	FNC    int32
	FWide  int32
}

const (
	clipRoleHost    = 1
	clipRoleChild   = 2
	clipPollTimer   = 1
	clipParentTimer = 2
)

type clipState struct {
	hwnd            win.HWND
	role            int
	parent          uint32
	config          clipConfig
	inPath, outPath string
	lastIncoming    string
	lastClipboard   uint32
}

type clipEndpoint struct {
	hwnd   win.HWND
	config clipConfig
	done   <-chan struct{}
}

var (
	clipWindows      sync.Map // HWND -> *clipState; each state belongs to its window thread.
	procClipSequence = syscall.NewLazyDLL("user32.dll").NewProc("GetClipboardSequenceNumber")
)

func clipboardSequence() uint32 {
	v, _, _ := procClipSequence.Call()
	return uint32(v)
}

func (c *clipState) publish() {
	seq := clipboardSequence()
	if seq == c.lastClipboard {
		return
	}
	if !win.IsClipboardFormatAvailable(uint32(win.CF_HDROP)) {
		c.lastClipboard = seq
		return
	}
	paths := readClipboardFiles()
	if len(paths) == 0 {
		return
	}
	id, err := clipID()
	if err != nil {
		logWarn("生成剪贴板报文标识失败: " + err.Error())
		return
	}
	packet := clipPacket{Run: c.config.Run, Source: c.role, ID: id, Paths: paths}
	if err := writeClipJSON(c.outPath, packet); err != nil {
		logWarn("写剪贴板报文失败: " + err.Error())
		return
	}
	c.lastClipboard = seq
	logf("clipboard -> %s (%d 个文件)", c.outPath, len(paths))
}

func readClipboardFiles() []string {
	if !win.OpenClipboard(0) {
		return nil
	}
	defer win.CloseClipboard()
	h := win.GetClipboardData(uint32(win.CF_HDROP))
	if h == 0 {
		return nil
	}
	n := win.DragQueryFile(win.HDROP(h), 0xFFFFFFFF, nil, 0)
	var out []string
	for i := uint(0); i < n; i++ {
		need := win.DragQueryFile(win.HDROP(h), i, nil, 0)
		buf := make([]uint16, need+1)
		win.DragQueryFile(win.HDROP(h), i, &buf[0], uint(len(buf)))
		out = append(out, syscall.UTF16ToString(buf))
	}
	return out
}

// setClipboardFiles 写入 CF_HDROP（DROPFILES 头 + 双 NUL 结尾的宽字符串列表）。
func setClipboardFiles(hwnd win.HWND, paths []string) (uint32, bool) {
	var payload []uint16
	for _, p := range paths {
		payload = append(payload, syscall.StringToUTF16(p)...)
	}
	payload = append(payload, 0)
	total := int(unsafe.Sizeof(dropFiles{})) + len(payload)*2
	h := win.GlobalAlloc(win.GMEM_MOVEABLE|win.GMEM_ZEROINIT, uintptr(total))
	if h == 0 {
		return 0, false
	}
	p := win.GlobalLock(h)
	if p == nil {
		win.GlobalFree(h)
		return 0, false
	}
	df := (*dropFiles)(p)
	df.PFiles = uint32(unsafe.Sizeof(dropFiles{}))
	df.FWide = 1
	dst := unsafe.Slice((*uint16)(unsafe.Pointer(uintptr(p)+uintptr(df.PFiles))), len(payload))
	copy(dst, payload)
	win.GlobalUnlock(h)

	if !win.OpenClipboard(hwnd) {
		win.GlobalFree(h)
		return 0, false
	}
	defer win.CloseClipboard()
	win.EmptyClipboard()
	if win.SetClipboardData(uint32(win.CF_HDROP), win.HANDLE(h)) == 0 {
		win.GlobalFree(h)
		return 0, false
	}
	return clipboardSequence(), true
}

func (c *clipState) applyIncoming() {
	packet, err := readClipPacket(c.inPath, c.config.Run, c.role)
	if err != nil || packet.ID == c.lastIncoming {
		return
	}
	seq, ok := setClipboardFiles(c.hwnd, packet.Paths)
	if !ok {
		return
	}
	c.lastIncoming = packet.ID
	// Identify the actual clipboard generation we wrote, rather than swallowing
	// the next notification, which might already describe a user's newer copy.
	c.lastClipboard = seq
	logf("clipboard <- %s (%d 个文件)", c.inPath, len(packet.Paths))
}

func clipWndProc(hwnd win.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	value, ok := clipWindows.Load(hwnd)
	if !ok {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	c := value.(*clipState)
	switch msg {
	case win.WM_CLIPBOARDUPDATE:
		c.publish()
		return 0
	case win.WM_TIMER:
		switch wParam {
		case clipPollTimer:
			c.publish() // Retry a clipboard read/write that was temporarily busy.
			c.applyIncoming()
		case clipParentTimer:
			if c.parent != 0 && !processAlive(c.parent) {
				win.DestroyWindow(hwnd)
			}
		}
		return 0
	case win.WM_CLOSE:
		win.DestroyWindow(hwnd)
		return 0
	case win.WM_DESTROY:
		win.PostQuitMessage(0)
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

var clipWndProcCb = syscall.NewCallback(clipWndProc)

type clipStartResult struct {
	hwnd win.HWND
	err  error
}

func clipBridgeMain(role int, parent uint32, config clipConfig, ready chan<- clipStartResult) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	report := func(hwnd win.HWND, err error) {
		if ready != nil {
			ready <- clipStartResult{hwnd, err}
		} else if err != nil {
			logWarn(err.Error())
		}
	}
	if config.Run == "" || config.Dir == "" {
		report(0, fmt.Errorf("缺少文件剪贴板桥配置"))
		return
	}
	c := &clipState{role: role, parent: parent, config: config}
	c.outPath, c.inPath = config.paths(role)
	// Startup is a watermark: old messages must never replace the clipboard
	// merely because a helper restarted or a session reconnected.
	if packet, err := readClipPacket(c.inPath, config.Run, role); err == nil {
		c.lastIncoming = packet.ID
	}
	c.lastClipboard = clipboardSequence()
	inst := win.GetModuleHandle(nil)
	wc := win.WNDCLASSEX{CbSize: uint32(unsafe.Sizeof(win.WNDCLASSEX{})), LpfnWndProc: clipWndProcCb,
		HInstance: inst, LpszClassName: win32.UTF16Ptr("LocalRDP.ClipBridge")}
	win.RegisterClassEx(&wc)
	hwnd := win.CreateWindowEx(0, wc.LpszClassName, nil, 0, 0, 0, 0, 0, win.HWND_MESSAGE, 0, inst, nil)
	if hwnd == 0 {
		report(0, fmt.Errorf("剪贴板桥创建消息窗失败"))
		return
	}
	c.hwnd = hwnd
	clipWindows.Store(hwnd, c)
	defer clipWindows.Delete(hwnd)
	defer win.DestroyWindow(hwnd)
	if !win.AddClipboardFormatListener(hwnd) {
		report(0, fmt.Errorf("剪贴板桥注册监听失败"))
		return
	}
	defer removeClipboardFormatListener(uintptr(hwnd))
	if win.SetTimer(hwnd, clipPollTimer, 400, 0) == 0 {
		report(0, fmt.Errorf("剪贴板桥创建轮询定时器失败"))
		return
	}
	defer win.KillTimer(hwnd, clipPollTimer)
	if role == clipRoleChild {
		defer cleanupClipFiles(config)
		if win.SetTimer(hwnd, clipParentTimer, 1000, 0) == 0 {
			report(0, fmt.Errorf("剪贴板桥创建父进程定时器失败"))
			return
		}
		defer win.KillTimer(hwnd, clipParentTimer)
		if err := writeClipJSON(config.readyPath(), clipReady{Run: config.Run, PID: currentProcessID(), Session: currentSessionID()}); err != nil {
			report(0, fmt.Errorf("剪贴板桥写就绪标记失败: %w", err))
			return
		}
	}
	report(hwnd, nil)
	logf("剪贴板桥已就绪 role=%d run=%s", role, config.Run)
	var msg win.MSG
	for {
		r := win.GetMessage(&msg, 0, 0, 0)
		if r == 0 || r == -1 {
			break
		}
		win.TranslateMessage(&msg)
		win.DispatchMessage(&msg)
	}
}

// startClipHost creates the endpoint owned by one session host.
func startClipHost() *clipEndpoint {
	run, err := clipID()
	if err != nil {
		logWarn(err.Error())
		return nil
	}
	config := clipConfig{Run: run, Dir: filepath.Join(localAppData(), "LocalRDP", "clipboard", run)}
	if err := os.MkdirAll(config.Dir, 0700); err != nil {
		logWarn(err.Error())
		return nil
	}
	ready := make(chan clipStartResult, 1)
	done := make(chan struct{})
	go func() { defer close(done); clipBridgeMain(clipRoleHost, 0, config, ready) }()
	result := <-ready
	if result.err != nil {
		<-done
		cleanupClipFiles(config)
		logWarn(result.err.Error())
		return nil
	}
	return &clipEndpoint{hwnd: result.hwnd, config: config, done: done}
}

// running is read by the owner thread; only done crosses the thread boundary.
func (e *clipEndpoint) running() bool {
	if e == nil {
		return false
	}
	select {
	case <-e.done:
		return false
	default:
		return true
	}
}

func (e *clipEndpoint) stop() {
	if e == nil {
		return
	}
	if e.running() {
		win.PostMessage(e.hwnd, win.WM_CLOSE, 0, 0)
	}
	select {
	case <-e.done:
		// A live child removes the exchange files when its parent exits. If no
		// child started, the host owns the cleanup, including launch failures.
		data, _ := os.ReadFile(e.config.readyPath())
		var child clipReady
		if json.Unmarshal(data, &child) != nil || !processAlive(child.PID) {
			cleanupClipFiles(e.config)
		}
	case <-time.After(time.Second):
		logWarn("等待父会话文件桥退出超时")
	}
}
