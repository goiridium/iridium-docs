# Mobile Apps
Go runs on iOS and Android, so your Iridium app can run inside a native mobile app, with no server behind it. The app starts Iridium on a port only the phone can reach, and shows it in a web view. Your panels, forms and tables stay exactly as they are.

Iridium doesn't have a mobile integration yet, so this page walks you through wiring one up yourself. It covers iOS. Android works the same way with `gomobile`, but isn't covered here.

::: warning Every app on the phone can reach your port
Your app serves plain HTTP on `127.0.0.1`, and any other app on the device can send requests to that port while your app is running. Keep your panel behind [authentication](../authentication/index.md), or check a secret on each request (for example a random token your app hands to its web view as a cookie).
:::

## How it works
1. [`gomobile`](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile) compiles your Go package, Iridium and the Go runtime into a framework your iOS app links against. iOS doesn't let an app start other programs, so your app isn't a separate binary: it runs inside the app's own process.
2. When the app launches, Swift calls a function you export from Go. It starts Iridium on a free port on `127.0.0.1` and returns the URL.
3. A `WKWebView` opens that URL. From then on it talks to Iridium like any browser would, so sessions, CSRF, htmx, forms and [SSE](../panels/index.md#sse) all work.

Unlike [WebAssembly](./webassembly.md), this is a real Go server with a real disk, so cgo and SQLite work, and your data stays on the phone between launches.

## What you need
* A Mac with Xcode, and an iOS simulator or an iPhone.
* `gomobile`:

```sh
go install golang.org/x/mobile/cmd/gomobile@latest
go install golang.org/x/mobile/cmd/gobind@latest
gomobile init
```

## 1. Export a start function
`gomobile` can't bind a `main` package, so put your app's startup in a package of its own. It exports one function, `Start`, that takes the app's data folder (Go can't find it on its own) and returns the URL to open:

```go [mobile/mobile.go]
// Package mobile runs the panel inside an iOS app.
package mobile

import (
	"crypto/rand"
	"encoding/base64"
	"net"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
)

var (
	once    sync.Once
	mu      sync.Mutex
	handler http.Handler
	ln      net.Listener
	url     string
	err     error
)

// Start serves the panel on 127.0.0.1 and returns its URL. Later calls
// return the same URL.
func Start(dataDir string) (string, error) {
	once.Do(func() { url, err = start(dataDir) })
	return url, err
}

func start(dataDir string) (string, error) {
	cfg := config.New()
	cfg.AppEnv = config.EnvProduction // the default, spelled out: production settings on the device
	cfg.AppName = "My App"
	cfg.AppKey = randomKey(64)
	cfg.AppEncryptionKey = randomKey(32)
	// The app's own folder is the only place it can write.
	cfg.RootFileStoragePath = filepath.Join(dataDir, "storage")
	cfg.RootFileTempStoragePath = filepath.Join(dataDir, "tmp")
	// The web view talks to Iridium over plain HTTP, so Secure cookies
	// would never come back.
	secure := false
	cfg.CookieSecure = &secure
	// The page loses its live updates each time the app goes to the
	// background, so skip the "Connection lost" toast on the way back.
	cfg.HideConnectionNotifications = true

	app, err := iridium.NewApp(cfg)
	if err != nil {
		return "", err
	}
	mux := http.NewServeMux()
	app.RegisterPanels(panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(example.GetDefaultDashboard()).
		Middleware(middleware.Recovery, middleware.SecurityHeaders, middleware.CSRF).
		PanelMiddleware(middleware.Spa)).
		Initialize(mux)

	// Served by http.Serve rather than app.Serve, so give every request the app.
	handler = app.Middleware(mux)
	// Port 0 picks any free port.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	ln = l
	go http.Serve(l, handler)
	return "http://" + l.Addr().String() + "/admin", nil
}

// Resume is for the app to call each time it comes back to the foreground.
// iOS can take back a suspended app's listening socket, which leaves nothing
// answering on the port. When that happened, Resume listens on the same
// address again, so the web view's URL and cookies still work, and reports
// true so the app can reload the page.
func Resume() bool {
	mu.Lock()
	defer mu.Unlock()
	if ln == nil {
		return false
	}
	addr := ln.Addr().String()
	client := http.Client{Timeout: 500 * time.Millisecond}
	if resp, err := client.Head("http://" + addr + "/"); err == nil {
		resp.Body.Close()
		return false // still answering
	}
	_ = ln.Close()
	for range 50 {
		if l, err := net.Listen("tcp", addr); err == nil {
			ln = l
			go http.Serve(l, handler)
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

func randomKey(size int) string {
	b := make([]byte, size)
	_, _ = rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}
```

`Start` opens the listener before it returns, so the web view's first request waits for Iridium instead of failing.

Don't leave out `Resume`. Without it, an app that sat in the background for a while can come back to a connection error that only restarting the app fixes.

The keys above are new on every launch, which signs your users out each time the app restarts. To keep sessions, generate them once and keep them in the [Keychain](https://developer.apple.com/documentation/security/keychain-services), then pass them into `Start`.

If you use SQLite, open it in `dataDir` too:

```go
db, err := gorm.Open(sqlite.Open(filepath.Join(dataDir, "app.db")), &gorm.Config{})
```

## 2. Build the framework
`gomobile` needs `golang.org/x/mobile` in your module. Add it once:

```sh
go get golang.org/x/mobile/bind
```

Then bind your package for iPhones and the simulator:

```sh
gomobile bind -target=ios,iossimulator -iosversion=17.0 -o ios/MyApp.xcframework ./mobile
```

This compiles your whole app three times (iPhone, plus the simulator on Apple silicon and Intel), so the first build takes a while. Run it again whenever your Go code changes.

## 3. Create the iOS app
In Xcode, create a new iOS app with the SwiftUI interface, then drag `MyApp.xcframework` into the project and add it to your app target. The framework is static, so choose **Do Not Embed**.

Replace the app's Swift file with this. It calls `Start` with the app's Application Support folder, then shows the URL it returns in a `WKWebView`. Each time the app comes back to the foreground, it calls `Resume`, and reloads the page when Iridium had to listen again. `gomobile` names your Go functions after their package, so `Start` in package `mobile` is `MobileStart` in Swift:

```swift [MyApp.swift]
import SwiftUI
import WebKit
import MyApp

@main
struct MyAppApp: App {
    var body: some Scene {
        WindowGroup { ContentView() }
    }
}

struct ContentView: View {
    @Environment(\.scenePhase) private var scenePhase
    @State private var url: URL?
    @State private var failure: String?

    var body: some View {
        Group {
            if let url {
                WebView(url: url).ignoresSafeArea(edges: .bottom)
            } else if let failure {
                Text(failure).padding()
            } else {
                ProgressView()
            }
        }
        .task { start() }
        .onChange(of: scenePhase) { _, phase in
            if phase == .active { resume() }
        }
    }

    // Resume can wait a moment for the port, so it runs off the main thread.
    private func resume() {
        guard url != nil else { return }
        DispatchQueue.global(qos: .userInitiated).async {
            if MobileResume() {
                DispatchQueue.main.async { WebView.current?.reload() }
            }
        }
    }

    private func start() {
        let dir = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
        try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        var err: NSError?
        let address = MobileStart(dir.path, &err)
        if let err {
            failure = err.localizedDescription
        } else {
            url = URL(string: address)
        }
    }
}

struct WebView: UIViewRepresentable {
    let url: URL
    // The app's one web view, for resume() to reload.
    static weak var current: WKWebView?

    func makeUIView(context: Context) -> WKWebView {
        let view = WKWebView()
        view.allowsBackForwardNavigationGestures = true
        view.load(URLRequest(url: url))
        WebView.current = view
        return view
    }

    func updateUIView(_ view: WKWebView, context: Context) {}
}
```

iOS blocks plain HTTP by default. Allow it for local addresses only, in your target's **Info** tab or its `Info.plist`:

```xml [Info.plist]
<key>NSAppTransportSecurity</key>
<dict>
	<key>NSAllowsLocalNetworking</key>
	<true/>
</dict>
```

## 4. Run it
Pick a simulator and press Run. Your panel opens full screen.

To run on your own iPhone, sign in with your Apple ID under Xcode's **Settings › Accounts**, choose your team under your target's **Signing & Capabilities**, and connect your phone (or pair it over Wi-Fi). With a free Apple ID, the app stops opening after 7 days until you install it again. To share it with others, use TestFlight, which needs a paid developer account.

## Things to know
* **Your app pauses in the background.** When the user leaves your app, iOS suspends it, and Iridium with it. Open SSE streams and background goroutines (a ticker, a job queue) stop until the app comes back, then reconnect and catch up. [`HideConnectionNotifications`](../getting-started/global_config.md#hide-connection-notifications), set in the example above, keeps that from flashing a connection toast each time. That's fine for an app people use on screen, but your app can't act as a server for anything else. iOS can also take back the listening socket while your app is suspended, which is what `Resume` is for.
* **Mobile layouts.** Your panel is the same responsive layout your users get in a phone's browser, so check your tables and forms at phone width.
* **App size.** Everything you import ends up in your app, along with the Go runtime, so keep an eye on what you pull in.
* **Snappier inputs.** Every request stays on the phone, so it can be worth lowering the [debounce](../getting-started/global_config.md#input-debounce) on fields like inputs.
