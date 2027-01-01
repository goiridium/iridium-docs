# Flags and cache

## Feature flags
`Feature` gates a page, or any callback with an `Authorize`, while an [application-wide](https://laravel.com/go/docs/feature-flags#application-wide-features) Laravel feature flag is on:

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

While the flag is off, a page gated with `Feature` answers 404, as though it weren't there. A flag that can't be read fails the request rather than counting as off.

`Feature` and `Active` take only flags that are on or off for everyone (`feature.Global`). For a flag decided per user, write a Laravel ability, and gate with [`Page`](./authorization.md) or the other helpers:

```go
// SeeReports lets in the users who have the new reports.
func SeeReports() auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		on, err := feature.For(user).Active(ctx, features.NewReports)
		if err != nil {
			return err
		}
		if !on {
			return auth.DenyAsNotFound()
		}
		return nil
	}
}
```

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
