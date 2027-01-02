# Mobile Apps
Go runs on phones, so your Iridium app can run inside a native mobile app: offline, with no server behind it. The app starts Iridium on a port of the phone's own and shows it in a web view. Your panels, forms and tables stay exactly as they are.

## Use the plugin
[Iridium Mobile](https://github.com/goiridium/iridium-mobile) does the wiring for iOS and Android. The quickest start is its [starter app](https://github.com/goiridium/iridium-mobile#start-a-new-app), a small orders panel with an Xcode and an Android Studio project. You can also [add it to an app you have](https://github.com/goiridium/iridium-mobile#add-it-to-an-existing-app).

For iOS you need a Mac with Xcode, and for Android, Android Studio. The plugin is in alpha, and has been tested in simulators but not yet on real phones.

## Do it yourself
The plugin is a convenience: Iridium doesn't need it. [`gomobile`](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile) compiles your Go code into a framework for iOS, or a library for Android, and the rest is yours to write:

1. Export a Go function that serves your app on a free port of `127.0.0.1` and returns its URL. It can't be in a `main` package.
2. Build it with `gomobile bind`, and add the result to your app's project.
3. Call the function when the app launches, and open the URL in a web view.

Then take care of these:

* **Access.** Any app on the phone can reach your port, so refuse requests that don't carry a secret only your web view has.
* **Files.** An app can only write to its own folder. Pass its path to Go, and keep your database, [`RootFileStoragePath`](../getting-started/global_config.md#file-storage-paths) and `RootFileTempStoragePath` in it.
* **Keys.** Generate [`AppKey`](../getting-started/global_config.md#app-key) and `AppEncryptionKey` once and keep them. New ones sign your users out.
* **Cookies.** Set [`CookieSecure`](../getting-started/global_config.md#cookie-options) to `false`: the web view talks to Iridium over plain HTTP.
* **Coming back from the background.** iOS can take the listening socket of a suspended app. Check it when the app returns, and listen on the same port again.
* **Time zone.** Go can't read the phone's time zone by itself. Pass the phone's time zone in.
* **Plain HTTP.** iOS blocks it until you set `NSAllowsLocalNetworking` in `Info.plist`, and Android until a network security config allows it for `127.0.0.1`.
* **Downloads, uploads, links and dialogs.** A bare web view leaves some of these out: `WKWebView` doesn't save files or show `confirm()`, and Android's `WebView` doesn't save or upload files.

The plugin's [source](https://github.com/goiridium/iridium-mobile) is a working example of each.

## Good to know
* **Your app pauses in the background.** The phone suspends Iridium with it, so live updates, tickers and job queues stop until the user returns. [`HideConnectionNotifications`](../getting-started/global_config.md#hide-connection-notifications) keeps that from showing a toast each time. The plugin sets it for you.
* **Check your layouts at phone width.** Your panel looks as it does in a phone's browser.
