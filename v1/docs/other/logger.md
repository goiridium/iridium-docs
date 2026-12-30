# Logging
Iridium has its own basic internal logger. It logs things like warnings about your configuration, failed requests, and debugging information for development, so you get some insight into how Iridium is working without forking our library to add your own log statements.

You can replace our logger with your own or a third-party one: satisfy our interface and register it during start up.

:::info Do I need log outputs from Iridium at all?
**No, they're not required and can be silenced.**
* If you'd prefer to keep your logs clear of our output, set `EnableInternalLogging` to `false` and Iridium logs nothing (asserts still panic in development, see [below](#assert)).
* Our logs are only really useful if you need to understand more about how Iridium is working, e.g. when doing advanced [overriding](../advanced/overriding/component_views.md).
:::

## Configuration
Two [config](../getting-started/global_config.md#logging) fields control our logger:

<<< @/sandbox/customization/logger.go#config{go}

* `EnableInternalLogging` (default `true`) turns Iridium's logs on or off.
* `InternalLogLevel` (default `config.LogLevelInfo`) is the least severe level that's printed: `config.LogLevelDebug`, `LogLevelInfo`, `LogLevelWarn` or `LogLevelError`. Set `config.LogLevelDebug` to see why Iridium refused a request.

Both are applied when you create your app (`iridium.NewApp(cfg)`). Before that, Iridium logs errors only.

## Our Logger
Our basic logger wraps Go's `log` package, and prefixes each line with its level. You can see its source [here](https://github.com/goiridium/iridium/blob/main/core/logger/logging.go).

We have four levels:
* Debug
* Info
* Warn
* Error

An error that failed a request ends with the route it came through, so you can tell which form or action it was:

```
[ERROR] form action failed: UNIQUE constraint failed: teams.name (POST /teams/create/form/action)
```

It's the route's pattern, never the address itself, which may hold a secret such as a password reset link's token. To send these errors to an error tracker, set an [`ErrorReporter`](../getting-started/global_config.md#error-reporter) rather than reading the log.

### Assert
We have a special additional level called `Assert`, for when you critically misconfigure part of your application (passing the wrong types into one of our components, say) and need to be stopped until it's fixed. Iridium uses `Assert` throughout.

An assert **panics** while [`EnableInternalAsserts`](../getting-started/global_config.md#enable-internal-asserts) is on, which Iridium only allows when `AppEnv` is `config.EnvDevelopment` or `config.EnvTest`. Otherwise it's logged as an error and your app keeps running.

You're welcome to use the same functions in your own code:

<<< @/sandbox/customization/logger.go#use{go}

## Bringing your own logger
Implement our `ILogger` interface, in a `logger_adapter.go` <Tooltip tip="A suggested name: any name works."/> file for example, calling out to your own logger. Each method receives a `printf` style format and its arguments, so format them together:

<<< @/sandbox/customization/logger.go#adapter{go}

Then register it in place of ours, during start up:

<<< @/sandbox/customization/logger.go#set{go}

Your logger only receives messages at or above `InternalLogLevel`: Iridium filters them before calling it. `EnableInternalLogging: false` silences everything. `logger.GetLevel()` tells you the current level, and `config.ParseLogLevel(name)` reads a level's name (`debug`, `info`, `warn` or `warning`, `error`).
