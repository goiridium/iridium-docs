# Installation

## Requirements
* [Go](https://go.dev/dl/) 1.27.2 or newer
* A Go module for your application (`go mod init my-app` if you are starting from scratch)

You don't need Node, npm, or a frontend build step. Iridium ships its compiled CSS and JavaScript inside the module.

[templ](https://templ.guide/) is only needed once you write your own components or override Iridium's views.

## Install
Add Iridium to your module:
```sh
go get github.com/goiridium/iridium
```

Iridium's repository is private for now, so tell Go not to look it up in the public module proxy:
```sh
go env -w GOPRIVATE=github.com/goiridium/*
```

## Next Steps
1. I want to scaffold a new app quickly. [Use the CLI](./first_steps/cli.md)
2. I want to understand each part of the setup. [Follow the manual guide](./first_steps/manual.md)
3. I want to see an app running first. [Live demo](https://demo.goiridium.dev/admin/login)
4. I want an example application I can run myself. [Demo source](https://github.com/goiridium/iridium-demo)
5. I want to know how the pieces fit together first. [Core concepts](./concepts.md)

## API Reference
Reference docs for every package will live on [pkg.go.dev](https://pkg.go.dev/github.com/goiridium/iridium) once Iridium is public. Until then, your editor's go-to-definition is your friend: Iridium's methods carry doc comments.
