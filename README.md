# iridium-docs
Iridium's documentation website powered by [vitepress](https://vitepress.dev)

#### Commands
```
npm run sandbox       # build the live examples (needs Go 1.27)
npm run docs:dev      # docs dev server on http://localhost:5173
npm run docs:build    # build the site into .vitepress/dist (uses the committed sandbox build)
npm run docs:preview  # serve the built site
```

#### Live examples
The interactive examples in the docs are real Iridium, not screenshots or mockups. `sandbox/` is an ordinary Iridium app: every example is a page in its panel, and `npm run sandbox` compiles the app to WebAssembly. In the browser, a service worker (`public/sandbox/sw.js`, on the [Iridium WASM](https://github.com/goiridium/iridium-wasm) plugin) runs it and answers every request under `/sandbox/`, so the forms, their htmx requests, validation and toasts all run the same Go a server would. There's no backend.

To add an example, write it in `sandbox/` and register it with `demo("slug", ...)`, marking the code to show with `// #region name` and `// #endregion name`. Then, in the page:

```md
<<< @/sandbox/fields/text.go#types{go}

<IridiumDemo id="text-types" />
```

So the page shows exactly the code that runs, and a renamed Iridium API breaks the build instead of the docs. `go test ./...` in `sandbox/` renders every example. Pass `:min-height="300"` to `<IridiumDemo>` to set how tall the frame grows while a dropdown or date picker is open; when nothing is open, the frame fits its content.

The build writes `public/sandbox/rt/` (the gzipped module, `wasm_exec.js`, the plugin's worker and a manifest) and copies Iridium's CSS and JS to `public/static/assets/`. All of it is committed, so Cloudflare Pages only runs `vitepress build` and never needs Go: rerun `npm run sandbox` and commit the result whenever an example or Iridium changes. The module ships gzipped because Cloudflare Pages caps files at 25 MiB.
