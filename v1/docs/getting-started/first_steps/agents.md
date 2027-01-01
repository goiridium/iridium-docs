# Building with agents
Iridium is newer than the training data of today's coding agents. Left to guess, an agent writes what it knows from other stacks: hand-written HTML, CSS and JavaScript, every page in one package, and the generic constructors instead of the [generated helpers](../code_gen.md). Iridium ships a guide written for agents, so the job is making sure yours reads it.

:::warning Rather not hand your agent our instructions?
`AGENTS.md` is instructions from us that your agent follows as if they were yours. Read it before you let it in ([on GitHub](https://github.com/goiridium/iridium/blob/main/AGENTS.md)), as you would any file that steers your agent. If you'd rather not use it, your agent can learn Iridium from code instead:
* **Clone the [demo](https://github.com/goiridium/iridium-demo)** next to your app and tell your agent to copy its patterns: one package per resource, generated helpers, tests that load every page.
* **Point it at the test app inside the module.** `test/e2e/server/resources`, beside `AGENTS.md` in the module (see [below](#the-guide-ships-with-iridium) for where that is), uses nearly every feature, at exactly the version you build with.
* **Point it at these docs** for the parts you're building, and let your own tests catch the rest (see [Keeping it on course](#keeping-it-on-course)).
* **Take only the rules you agree with.** Copy the lines you want from `AGENTS.md` into your own instructions file, and leave the rest.
:::

## The guide ships with Iridium
Every release since `v0.1.0-alpha.4` has an `AGENTS.md` at the root of the module, written for an agent working in an app that uses Iridium. It's the copy for the version your `go.mod` names, so it describes the API you actually have:

```sh
IRIDIUM=$(go list -m -f '{{.Dir}}' github.com/goiridium/iridium)
cat "$IRIDIUM/AGENTS.md"
```

To read it in your browser, it's [on GitHub](https://github.com/goiridium/iridium/blob/main/AGENTS.md). That's the copy on `main`, which can be ahead of the release you use.

It opens with a short guide (keys, app layout, generated helpers, drivers, access control, saving, errors users see, live updates, middleware and testing, upgrading), walks through each part of Iridium, and ends with the mistakes to avoid. Next to it in the module are `test/e2e/server/resources` (a working app that uses nearly every feature) and `MIGRATING.md` (the breaking changes in each release, for upgrades).

Is your app a [Laravel for Go](../../../laravel/index.md) app? The Laravel plugin has [a guide of its own](../../../laravel/install.md#with-a-coding-agent), which its installer writes into the app.

## Point your agent at it
Agents don't go looking in the Go module cache on their own. Tell them about the guide in the instructions file your agent loads at the start of every session: `CLAUDE.md` for Claude Code, `AGENTS.md` for the agents that read that one. To keep a single copy, write it in `AGENTS.md` and give Claude Code a `CLAUDE.md` holding just the line `@AGENTS.md`.

The [CLI](./cli.md) does this for you: `go tool iridium make:agents` copies the guide into your module as `AGENTS.md`, beside a `CLAUDE.md` that imports it, and `init` does the same for a new project. Rerun it after upgrading Iridium: it replaces the `AGENTS.md` it wrote. Keep your own lines (like the ones below) in `CLAUDE.md`, which it leaves as it is.

If you already had an `AGENTS.md` or a `CLAUDE.md` of your own, it's kept, and the guide goes into `iridium_agents.md` (or `iridium_claude.md`) for you to point your file at. `--force` replaces your files instead. If one of the two is a link to the other, it stays one.

If you write the instructions yourself, a few lines are enough:

```md
## The interface
Built with Iridium (github.com/goiridium/iridium). Before changing any page, read Iridium's
guide for agents, the copy for the version in go.mod:
    $(go list -m -f '{{.Dir}}' github.com/goiridium/iridium)/AGENTS.md

- App code is Go only: no JavaScript of our own, no CSS in Go strings, no raw HTML pages.
- One package per resource, made with `go tool iridium make:resource`.
- Build forms and tables from the generated helpers (`go generate ./...`); never edit `*_iridium.go`.
- Every page gets a test that loads it, as the guide's "Testing your app" shows.
```

## Keeping it on course
* **Scaffold, don't hand-build.** Ask for the [CLI](./cli.md) and the [generated helpers](../code_gen.md), so the files come out in the shape these docs assume.
* **Name your legacy code.** Agents copy the code around them more than any guide. If part of your app predates these conventions, say so in the instructions file (e.g. "`internal/webui` is legacy: don't copy its patterns"), or the agent will extend it in the same style.
* **Ask before custom JavaScript.** When a feature seems to need a script of its own (a view that updates every second, a media player), have the agent look for Iridium's way first, like [table polling](../../tables/index.md#polling), [live tables](../../tables/live.md), [custom widgets](../../widgets/custom.md) or a [registered asset](../../customization/assets.md), and check with you before it writes one.
* **Let tests catch the rest.** A test that loads every page (see [Testing](../../testing.md)) turns most mistakes into a failure the agent can see and fix.

:::info Working on Iridium itself?
An agent changing Iridium, rather than an app that uses it, follows `MAINTAINING.md` in the Iridium repository instead.
:::
