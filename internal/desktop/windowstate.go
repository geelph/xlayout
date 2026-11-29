package desktop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	dirName   = "xsnow"
	fileName  = "window.json"
	debounce  = 400 * time.Millisecond
	minWidth  = 800
	minHeight = 500
)

// Geometry is the persisted window rectangle. `Maximised` is kept apart from the
// rectangle because a maximised window reports the monitor size, not the size to restore.
type Geometry struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
}

func (g Geometry) usable() bool {
	return g.Width >= minWidth && g.Height >= minHeight
}

func filePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, dirName, fileName)
}

// LoadGeometry reads the geometry saved by the previous run, or nil when it is missing or unusable.
func LoadGeometry() *Geometry {
	path := filePath()
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var geometry Geometry
	if err := json.Unmarshal(data, &geometry); err != nil || !geometry.usable() {
		return nil
	}
	return &geometry
}

// ApplyGeometry restores the saved geometry into the initial window options.
func ApplyGeometry(app *application.App, geometry *Geometry, options *application.WebviewWindowOptions) {
	if geometry == nil {
		return
	}
	options.Width = geometry.Width
	options.Height = geometry.Height
	if geometry.Maximised {
		// Letting the system place the window first keeps the maximised rect correct.
		options.StartState = application.WindowStateMaximised
		return
	}
	options.X, options.Y = visiblePosition(app, geometry.X, geometry.Y)
	options.InitialPosition = application.WindowXY
}

// TrackGeometry remembers geometry changes for the next start. The maximised flag comes from the
// window events because the window is restored again while it is being closed.
func TrackGeometry(window *application.WebviewWindow, restored *Geometry) {
	memory := &tracker{window: window}
	if restored != nil {
		memory.normal = *restored
		memory.normal.Maximised = false
		memory.maximised = restored.Maximised
	} else {
		x, y := window.Position()
		width, height := window.Size()
		memory.normal = Geometry{X: x, Y: y, Width: width, Height: height}
	}

	queue := func(*application.WindowEvent) { memory.queue() }
	state := func(maximised bool) func(*application.WindowEvent) {
		return func(*application.WindowEvent) {
			memory.mu.Lock()
			memory.maximised = maximised
			memory.mu.Unlock()
			memory.queue()
		}
	}

	window.OnWindowEvent(events.Common.WindowDidMove, queue)
	window.OnWindowEvent(events.Common.WindowDidResize, queue)
	window.OnWindowEvent(events.Common.WindowMaximise, state(true))
	window.OnWindowEvent(events.Common.WindowUnMaximise, state(false))
	window.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) { memory.save() })
}

// visiblePosition keeps a restored window reachable: when the saved top-left corner
// is no longer covered by any monitor work area, it is moved onto the primary one.
func visiblePosition(app *application.App, x, y int) (int, int) {
	screens := app.Screen.GetAll()
	if len(screens) == 0 {
		return x, y
	}
	for _, screen := range screens {
		if inWorkArea(screen.WorkArea, x, y) {
			return x, y
		}
	}
	if primary := app.Screen.GetPrimary(); primary != nil {
		return primary.WorkArea.X + 40, primary.WorkArea.Y + 40
	}
	return x, y
}

func inWorkArea(area application.Rect, x, y int) bool {
	return x >= area.X && x <= area.X+area.Width-80 && y >= area.Y && y <= area.Y+area.Height-40
}

type tracker struct {
	window *application.WebviewWindow

	mu        sync.Mutex
	normal    Geometry
	maximised bool
	timer     *time.Timer
}

func (t *tracker) queue() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timer != nil {
		t.timer.Stop()
	}
	t.timer = time.AfterFunc(debounce, t.save)
}

func (t *tracker) save() {
	t.mu.Lock()
	maximised := t.maximised
	t.mu.Unlock()

	if !maximised {
		x, y := t.window.Position()
		width, height := t.window.Size()
		if width >= minWidth && height >= minHeight {
			t.mu.Lock()
			t.normal = Geometry{X: x, Y: y, Width: width, Height: height}
			t.mu.Unlock()
		}
	}

	t.mu.Lock()
	geometry := t.normal
	geometry.Maximised = maximised
	path := filePath()
	t.mu.Unlock()

	if !geometry.usable() || path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	data, err := json.MarshalIndent(geometry, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0o600)
}
