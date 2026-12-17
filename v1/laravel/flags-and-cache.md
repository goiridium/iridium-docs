# Flags and cache

## Feature flags
`Feature` gates a page, or any callback with an `Authorize`, while a Laravel feature flag is on:

```go
pages.NewPanelTablePage[models.Report]("Reports", "reports", table).
	Authorize(iridiumlaravel.Feature[*ctxpanel.PanelPage](features.Reports))
```

`Active` checks a flag inline:

```go
on, err := iridiumlaravel.Active(ctx, features.Reports)
if err != nil {
	return err
}
```

A flag that can't be read fails the request rather than counting as off.

## Cache
`Cached` is Laravel's `cache.Remember` for widget and other callbacks:

```go
total, err := iridiumlaravel.Cached(ctx, "posts:total", time.Minute, func(ctx context.Context) (int, error) {
	return model.Query[models.Post]().Count(ctx)
})
if err != nil {
	return err
}
```

Both return their errors for your callback to return.
