# Iridium for Laravel
Iridium is a plain Go library first and was designed not to rely on any framework. That's our intended direction: it will always work on its own, in a simple (or complex) Go project. If you don't use Laravel, start with the [main docs](../docs/getting-started/index.md).

`iridium-laravel` is for teams that want Laravel's backend tooling alongside Iridium's UI. It serves Iridium admin panels inside a [Laravel for Go](https://github.com/laravel/go-framework) app, as a Laravel package. Iridium core doesn't import Laravel. This module imports both and connects them.

:::danger Experimental
Support for Laravel for Go is evolving and experimental. Its API may change between releases.
:::

## What you get
Your panels run inside the Laravel app, not beside it. They use Laravel's router, session, users, database, queues, disks, logs and tests:

| Laravel | In your panels |
|---|---|
| Router and middleware | Panels mount on Laravel's router, in the `Web` group or on their own. [How it works](./how-it-works.md) |
| `auth.Session` | The panels' user is whoever Laravel signed in. [Signing in](./sign-in.md) |
| Policies and abilities | Gate pages, records, row and bulk actions. [Authorization](./authorization.md) |
| `go.laravel.com/model` | Tables and forms read and write your Laravel models, with their hooks, events and scopes. [Models](./models.md) |
| Form structs and `validation` | Forms run the same rules as your handlers. [Validation](./validation.md) |
| Disks (`local`, `public`, `s3`) | File uploads are stored on Laravel's disks. [Files](./files.md) |
| Model events | Tables refresh and forms warn when a record changes, from any process. [Live updates](./live-updates.md) |
| Notifications, batches, workflows | Laravel code reaches a panel user's inbox, and queued work reports back. [Notifications and queues](./notifications.md) |
| Failed jobs and workflow runs | Ready-made admin pages to see, retry, delete and cancel them. [Failed jobs and workflow runs](./queues.md) |
| Feature flags and cache | Gate pages behind a flag, cache widget data. [Flags and cache](./flags-and-cache.md) |
| Logging, error reporting, tracing | Iridium logs and reports through Laravel. [Logs and errors](./logging.md) |
| `laraveltest` | Test panels with Laravel's test client and database. [Testing](./testing.md) |

## A first look
The plugin is one line in `bootstrap/app.go`:

```go
var admin = iridiumlaravel.New(panels.NewAdminApp).SignInWithLaravel[models.User]()

func Options() laravel.Options {
	return laravel.Options{
		// ...
		Packages: []laravel.Package{admin},
	}
}
```

A resource reads posts through Laravel's ORM, checks your policies, and validates with the form struct your handler already uses:

```go
posts := laraveldriver.New[models.Post]()

resource.New[models.Post]("Post").
	Authorize(iridiumlaravel.Page(policies.ViewAnyPost()))

var storePost = laravelrules.For[models.Post, posts.StorePost]()

Form(d).BeforeAction(storePost.Rest).Schema(
	FormInput("Title").Rules(storePost.Rule()),
	FormTextArea("Body").Rules(storePost.Rule()),
)
```

## Packages
| Import | What it is |
|---|---|
| `github.com/goiridium/iridium-laravel` | The plugin: mounting, sign-in, authorization, live updates, notifications, queues, flags |
| `.../iridium-laravel/laraveldriver` | An Iridium data driver on Laravel's ORM |
| `.../iridium-laravel/laravelrules` | Iridium field rules from a Laravel form struct |
| `.../iridium-laravel/laravelfiles` | An Iridium upload driver on Laravel's disks |
| `.../iridium-laravel/resources/failed_job_resource` | An admin page of the failed queue jobs |
| `.../iridium-laravel/resources/workflow_run_resource` | An admin page of the workflow runs |
| `.../iridium-laravel/iridiumtest` | Test helpers on `laraveltest` |

Most examples here use `iridiumlaravel` as the name of the root package.

## The demo
The plugin's repository has a `demo/` app: the stock Laravel for Go skeleton with a `Post` model, a policy, an image, a Laravel handler and an admin panel built on the plugin. The examples in these pages come from it. [Install](./install.md#run-the-demo) shows how to run it.
