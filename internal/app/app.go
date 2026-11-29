package app

import (
	"embed"
	"time"

	"github.com/geelph/xsnow/internal/desktop"
	"github.com/geelph/xsnow/internal/service"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// singleInstanceID identifies this desktop application across processes.
const singleInstanceID = "cn.xsnow.toolset"

func init() {
	// Registered so the binding generator emits a strongly typed JS/TS API for the event.
	application.RegisterEvent[string]("time")
}

// Run assembles the application and blocks until it exits.
//
// The embedded frontend is passed in because `go:embed` cannot reference paths outside
// the package directory, so the asset variable has to live in the root main package.
func Run(assets embed.FS) error {
	// The second-instance callback can fire before this variable is assigned,
	// so it is declared up front and captured by reference.
	var mainWindow *application.WebviewWindow

	app := application.New(application.Options{
		Name:        "xsnow",
		Description: "xsnow",
		Services: []application.Service{
			application.NewService(&service.GreetService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: singleInstanceID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if mainWindow == nil {
					return
				}
				mainWindow.Show()
				mainWindow.Focus()
			},
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	windowOptions := application.WebviewWindowOptions{
		Title: "xsnow",
		// The custom titlebar (frontend/src/components/common/window-titlebar.vue) draws the
		// window controls, so the native frame is removed.
		Frameless: true,
		// SoybeanAdmin's admin layout needs a wide viewport for the sider + tabs.
		Width:     1440,
		Height:    900,
		MinWidth:  1000,
		MinHeight: 600,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(24, 24, 28),
		URL:              "/",
	}

	// Reopen where the window was left the previous run.
	restored := desktop.LoadGeometry()
	desktop.ApplyGeometry(app, restored, &windowOptions)

	mainWindow = app.Window.NewWithOptions(windowOptions)
	desktop.TrackGeometry(mainWindow, restored)

	go emitClock(app)

	return app.Run()
}

func emitClock(app *application.App) {
	for {
		app.Event.Emit("time", time.Now().Format(time.RFC1123))
		time.Sleep(time.Second)
	}
}
