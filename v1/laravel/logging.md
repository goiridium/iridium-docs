# Logs and errors

## Logs
Iridium logs through `slog`, so Laravel's log settings apply. To see Iridium's debug lines alongside the app's info lines:

```sh
LOG_LEVEL=info,iridium/core/logger=debug
```

What Iridium logs while the app is built, such as its development notice, is held and logged once a server or worker starts. Commands like `./app list` stay quiet.

## Errors
What Iridium reports through its `ErrorReporter` goes to Laravel's error reporting: a callback's returned error, or a panic Iridium caught, as a `*web.PanicError`.

A [widget that fails](../docs/widgets/index.md#when-a-widget-fails) shows an error in its own place, and the page still answers 200. So it's the report that tells you, and it names the widget.

## Tracing
With Laravel's tracing on, each Iridium request gets a span named by Iridium's own route, under Laravel's span for the mount.
