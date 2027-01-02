# Desktop Apps
Your Iridium app can run on the user's own computer: offline, with its data beside it and no server to look after. The app starts Iridium on a port of the computer's own and shows it in a native window. Your panels, forms and tables stay exactly as they are.

## Use the plugin
[Iridium Desktop](https://github.com/goiridium/iridium-desktop) does the wiring for macOS, Windows and Linux, in windows made with [Wails v3](https://v3.wails.io). It's a convenience: Iridium doesn't need it, and you can [do it yourself](#do-it-yourself).

```sh
go get github.com/goiridium/iridium-desktop
go get -tool github.com/goiridium/iridium-desktop/cmd/iridium-desktop
```

Your `main` package then looks like this:

```go
func main() {
	d, err := desktop.New(desktop.Options{
		ID:        "com.example.backoffice",
		Name:      "Back office",
		StartPath: "/admin",
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := run(d); err != nil {
		d.Fatal(err)
	}
}

func run(d *desktop.Desktop) error {
	db, err := gorm.Open(sqlite.Open(d.Path("app.db")), &gorm.Config{})
	if err != nil {
		return err
	}
	cfg := config.New()
	if err := d.Configure(cfg); err != nil {
		return err
	}
	app, err := iridium.NewApp(cfg)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	app.RegisterPanels(adminPanel(mux, db))
	return d.Run(app, mux)
}
```

* `desktop.New` comes first. A second launch ends there, after bringing the running app to the front.
* `ID` names the user's data folder, so keep it the same across releases.
* `d.Path` is a file in that folder, which is in `~/Library/Application Support` on macOS, `%AppData%` on Windows and `~/.config` on Linux. `d.Configure` keeps uploads there too, with keys made on the first launch.
* `d.Fatal` shows the error in a dialog, since nobody sees a desktop app's terminal.

You need Go 1.27, and Iridium `v0.4.1-alpha.3` or newer. Then, depending on the system:

* **macOS:** Xcode's command line tools. The app runs on macOS 13 and newer.
* **Windows:** a C compiler, but only if a package of your app uses cgo, as `gorm.io/driver/sqlite` does. Windows 11 has the WebView2 runtime that the app runs on.
* **Linux:** the GTK 4 and WebKitGTK 6.0 development packages.

The plugin is in alpha, and has been tested on macOS. It builds for Windows and Linux, but hasn't been run there yet.

### Sign-in
Only the app's own windows can reach it, so an app for one person can do without a login page: leave `AuthMiddleware` off your panels. If your pages need to know who the user is, `cfg.Guard = desktop.LocalUser(u)` makes `u` the user of every request.

Each account on the computer has data of its own. When people share one account, sign them in [as on the web](../authentication/index.md).

### What you can add

| To | Use |
|----|-----|
| Show a page in the main window, or in a new one | `d.ShowPath(path)`, `d.OpenWindow(path)` |
| Let another site's sign-in pages open in the app | `Sites: []string{"https://login.example.com"}` |
| Tell the user something, inside the app or out | `Notifications: true`, then `d.Notify(notification, path)` |
| Open links such as `backoffice://order/3`, and files | `Open`, a function that returns the page to show |
| Keep running without a window, for a tray icon | `KeepRunning: true` |
| Give the title bar the page's own colour, on macOS | `BlendTitleBar: true` |
| Keep a log file | `d.LogToFile()` |
| Change the menu, the windows or anything else in Wails | `Menu`, `Window`, `Wails` and `Ready` |

The names without a `d` are fields of `desktop.Options`, and `go doc github.com/goiridium/iridium-desktop/desktop.Options` lists the rest. Links that [open in a new tab](../actions/index.md#links) open a window, and the app asks before it closes on a form with [`WarnOnUnsavedChanges`](../forms/index.md).

### Build a release
```sh
go build -tags production -trimpath -ldflags "-s -w" -o bin/backoffice .
```

On Windows, add `-H windowsgui` to the `-ldflags`, or a terminal opens with your app. On a Mac, make the program an app you can open from the Finder:

```sh
go tool iridium-desktop bundle -id com.example.backoffice -name "Back office" \
    -icon icon.png bin/backoffice
```

It's signed with the certificate in your keychain, if you have one. To open on other Macs without a warning, it needs a "Developer ID Application" certificate, and Apple has to notarise it.

`go tool iridium-desktop make:agents` adds a guide to your project for the rest: a tray icon, updates, notarising and installers. It's written for coding agents, and its recipes are just as good for you.

## Do it yourself
Without the plugin, any shell that can show a URL will do. With Wails:

1. Open a listener on a free port of `127.0.0.1`, and serve your app on it with [`ServeListener`](./index.md#serving-on-your-own-listener), in a goroutine. Don't serve it through Wails itself: on macOS, its `wails://` pages keep no cookies, so nobody could sign in or save a form.
2. Open a window with your app's URL.

Then take care of these:

* **Access.** Any program on the computer can reach your port, and so can a website in the user's browser. Refuse requests that don't carry a secret only your window has, and those whose `Host` isn't your own address.
* **Other sites in your window.** Any page a window shows can call Wails at `/wails/runtime`: to quit your app, open links or use your services. Block that path in Wails' `Assets.Middleware`. On Windows such a page also gets the camera and the clipboard without a question, unless you set the window's `Permissions`.
* **Files.** A packaged app can't write beside itself. Keep your database, [`RootFileStoragePath`](../getting-started/global_config.md#file-storage-paths) and `RootFileTempStoragePath` in the user's own folder ([`os.UserConfigDir`](https://pkg.go.dev/os#UserConfigDir)).
* **Keys.** Generate [`AppKey`](../getting-started/global_config.md#app-key) and `AppEncryptionKey` once for each user and keep them. Anyone can read a key that's built into your program, and new ones sign your users out.
* **Cookies.** Set [`CookieSecure`](../getting-started/global_config.md#cookie-options) to `false`: the window talks to Iridium over plain HTTP.
* **Downloads, links and dialogs.** On macOS, a Wails window doesn't save files, open new tabs or show `confirm()`. A link to another site replaces your app, and on Windows so does a file dropped on the page.
* **Unsaved changes.** Nothing asks before a window closes or the app quits.
* **Several windows.** Each page keeps a connection open for live updates, and a web view opens only six to one address. With six windows open, the app stops answering.
* **One copy at a time.** Two copies of your app would share one database. Wails has a `SingleInstance` option.

The plugin's [source](https://github.com/goiridium/iridium-desktop) is a working example of each.

## Good to know
* **A shorter debounce feels better.** Requests never leave the computer, so you can lower the [debounce](../getting-started/global_config.md#input-debounce) on your inputs.
* **Debug in your browser.** With `cfg.AppEnv = config.EnvDevelopment`, the plugin logs a link that opens the app in your browser, for its developer tools. The app's windows have the web inspector too.
* **Your users skip releases.** Migrate the database on every launch, from any earlier version.
