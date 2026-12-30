package main

import (
	"context"
	"errors"
	"io"
	"log"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"tinyasr-desktop/internal/caret"
	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/hotkey"
	"tinyasr-desktop/internal/i18n"
	"tinyasr-desktop/internal/paste"
)

const (
	computer    = "Mac"
	audioInputs = `wav, m4a, mp3, aiff, caf, flac, mp4.
            Other formats (for example ogg) need ffmpeg installed.`
	monospace = "Menlo"

	// При первом запуске панель открывается сразу.
	panelAfterPermissions = false
)

var modeCodes = []string{config.ModeNormal, config.ModePreview}

func modeNames() []string {
	return []string{i18n.T("Обычный", "Standard"), i18n.T("Живой", "Live")}
}

// prepare вызывается до запуска интерфейса. false — запускаться не нужно.
func (a *app) prepare() bool { return true }

// engineFolder — папка ресурсов по пути к бинарнику.
func engineFolder(exe string) string { return filepath.Join(filepath.Dir(exe), "..", "Resources") }

// allow просит разрешения и ждёт, пока пользователь выдаст доступ к клавиатуре.
func (a *app) allow() {
	ctx := context.Background()
	for _, p := range []permissionflow.Permission{permissionflow.Microphone, permissionflow.Accessibility} {
		if permissionflow.Allowed(p) {
			continue
		}
		if _, err := permissionflow.Request(ctx, p); err != nil {
			log.Print(err)
		}
	}
	for !permissionflow.Allowed(permissionflow.Accessibility) {
		a.status(stateWarning, i18n.T("Выдай доступ Accessibility в настройках", "Allow Accessibility access in Settings"))
		time.Sleep(2 * time.Second)
	}
}

func (a *app) setupTray() { a.tray.OnClick(a.togglePanel) }

// insert вставляет распознанный текст в активное поле.
type macTarget struct {
	t         *caret.Target
	unchanged func() bool
}

func (m macTarget) Close() { m.t.Close() }
func (m macTarget) Insert(text string) error {
	return paste.TypeTo(text, m.t.PID, func() bool { return m.unchanged() && m.t.Valid() })
}
func (a *app) captureInsertionTarget() (insertionTarget, error) {
	generation := a.keys.Generation()
	t, e := caret.Capture()
	if e != nil || t == nil {
		return nil, e
	}
	return macTarget{t, func() bool { return a.keys.Generation() == generation }}, nil
}

func playCommand(path string) (*exec.Cmd, error) { return exec.Command("/usr/bin/afplay", path), nil }

// waveLoop вызывает step в каждом кадре, пока он возвращает true.
func waveLoop(step func(delta time.Duration) bool) (start func()) {
	return ui.OnFrame(func(f ui.Frame) bool { return step(f.Delta) }).Start
}

// overlayWidth — ширина окна под капсулу, с текстом или без.
func overlayWidth(live bool) int {
	if live {
		return livePillW + 2*margin
	}
	return pillW + 2*margin
}

// overlayPosition centers the recording indicator just above the bottom of the
// current display's work area. Prefer the dictation caret, else the pointer;
// never read field contents or scan windows.
func overlayPosition(width int) (x, y int) {
	var p mygo.Point
	if r, ok := caret.Find(); ok {
		p = mygo.Point{X: int(r.X), Y: int(r.Y + r.H/2)}
	} else {
		p = mygo.Screen.CursorScreenPoint()
	}
	area := mygo.Screen.DisplayNearestPoint(p).WorkArea
	return bottomCenter(area.X, area.Y, area.Width, area.Height, width, overlayH, 18)
}

func (a *app) newPanelWindow() *mygo.Window {
	return mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:       a.tray,
		Placement:  mygo.PlacementBottom,
		Gap:        4,
		Width:      panelW,
		Height:     panelH,
		FitContent: true,
		Focusable:  true,
		Shadow:     true,
		Popover:    true,
		Content:    ui.View(a.panelView),
	})
}

// fitPanel: поп-овер сам принимает размер содержимого.
func (a *app) fitPanel(ui.Element) {}

// menuClosed: поп-овер сам следит за фокусом.
func (a *app) menuClosed() {}

// panelTheme: на macOS тема системная.
func panelTheme(*ui.Context) {}

// background — фон, если система не рисует стекло.
func (p *panel) background() s.Attr { return s.Background(s.Palette.Surface) }

// recordHint — что нажимать.
func (p *panel) recordHint() string {
	return i18n.T("Зажми ", "Hold ") + p.keysLabel() + i18n.T(" и говори", " and speak")
}

// keysLabel — сочетание одной строкой.
func (p *panel) keysLabel() string { return hotkey.Label(p.keys.Get()) }

// shellLink и shellState нужны только GNOME.
type shellLink struct{}

func (a *app) shellState(trayState) {}

// platformCommands — команды, которые есть только в этой системе.
var platformCommands map[string]func(args []string, stdout io.Writer) error

const platformHelp = ""

func (a *app) cancelCapture() { a.keys.CancelCapture() }

// platformSettings — строки панели, которые есть только в этой системе.
func (a *app) platformSettings() {}

// shortcut — кнопка с клавишами; по клику назначается новое сочетание.
func (a *app) shortcut() {
	p := a.panel
	click := func() {
		p.capturing.Set(true)
		a.keys.Capture()
	}
	ui.ButtonBase().Label(i18n.T("Изменить сочетание (2–3 клавиши, свободное)", "Change shortcut (2–3 unused keys)")).Style(keyRow).OnClick(click).Children(func() {
		ui.Show(p.capturing.Get, func() {
			ui.Box().Style(keycap).Children(func() { ui.Text(i18n.T("Нажми…", "Press keys…")).Style(hint) })
		})
		ui.Show(func() bool { return !p.capturing.Get() }, func() {
			ui.For(p.keys, func(code uint16) uint16 { return code }, func(code uint16) {
				k := hotkey.Info(code)
				ui.Box().Style(keycap).Children(func() {
					if k.Side != "" {
						ui.Text(k.SideName()).Style(side)
					}
					ui.Text(k.Symbol).Style(s.FontSize(13))
				})
			})
		})
	})
}

// convert превращает path в WAV: сначала системным конвертером, потом ffmpeg.
func convert(path, out string) error {
	msg, err := exec.Command("/usr/bin/afconvert", "-f", "WAVE", "-d", "LEF32@16000", "-c", "1", "--mix", path, out).CombinedOutput()
	if err == nil {
		return nil
	}
	return errors.New("cannot decode local audio: " + strings.TrimSpace(string(msg)))
}

// liveTyper печатает прямо во время записи: клавиша записи набору не мешает.
type liveTyper func(string)

func (t liveTyper) draft(text string) { t(text) }
func (liveTyper) start()              {}
func (liveTyper) finish(string) error { return nil }
func (liveTyper) pause()              {}
func (liveTyper) stop()               {}

// newWordTyper держит в поле текущий черновик: стирает разошедшийся хвост и допечатывает.
func (a *app) newWordTyper(stop *atomic.Bool) wordTyper {
	var typed []rune
	return liveTyper(func(draft string) {
		next := []rune(draft)
		// После щелчка курсор мог уехать, и стирание задело бы чужой текст.
		if stop.Load() || len(next) == 0 {
			return
		}
		same := 0
		for same < len(typed) && same < len(next) && typed[same] == next[same] {
			same++
		}
		if err := paste.Erase(len(typed) - same); err != nil {
			a.fail(err)
			return
		}
		if err := paste.Type(string(next[same:])); err != nil {
			a.fail(err)
			return
		}
		typed = next
	})
}

func (a *app) canBegin() bool { return a.keys.IsHeld() }
