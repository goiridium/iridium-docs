# Code Generation
::: info Note
Iridium's documentation assumes you are generating type aliases for your forms, resources, tables, etc.

You DO NOT have to generate these type aliases for Iridium to function. If you prefer the more verbose definitions, you are free to use them. However, we highly encourage the type aliases to keep your code clean and readable.
:::
Iridium statically types form, table, resource, etc. elements for you based on the underlying struct you define them for. For example, a form based on a `User` struct will define its inputs, grids, cards, etc. with `User` as their generic type.

This produces a verbose DSL that is noisy to read, which is why Iridium bundles a code generator to smooth it over. The generated file is placed next to the file containing the `//go:generate` line, with the same name and an `_iridium` suffix.

### Example
A text area definition without the generated aliases:
```go
// form.go
components.NewTextAreaResolvable[models.User, string]("Bio").
    Live().
    AfterStateUpdated(
        func(state string, ctx *ctxForm.Field[models.User]) (string, error) {
            err := ctx.Set("Name", state)
            return state, err
        },
    )
```

The same definition with them:
```go
// form.go
FormTextArea("Bio").
    Live().
    AfterStateUpdated(
        func(state string, ctx FieldContext) (string, error) {
            err := ctx.Set("Name", state)
            return state, err
        },
    )
```
```go
// form_iridium.go (generated)
type FieldContext = *ctxForm.Field[models.User]

func FormTextArea(name string) *components.TextAreaResolvable[models.User, string] {
	return components.NewTextAreaResolvable[models.User, string](name)
}
//... More aliases.
```

## Running your code gen
Add a `//go:generate` line to the top of the file you'll write your definitions in:

```go
// iridium/resources/users/user_resource.go
//go:generate go run github.com/goiridium/iridium/cmd/alias -type=User -source=models/user.go
package users
```

Then, from your module's root, run:

```sh
go generate ./...
```

This writes `user_resource_iridium.go` next to `user_resource.go`. Rerun it whenever you change the `//go:generate` line or update Iridium, so the aliases match the version you're using.

:::warning
Don't edit the generated file by hand. Your changes are lost the next time it's generated.
:::

### Flags

| Flag | Meaning |
| --- | --- |
| `-type` | *(required)* The struct to generate aliases for. Use `any` for aliases that aren't tied to a model. |
| `-source` | The file declaring the struct, relative to your module's root. Leave it out when the struct is declared in the file you are generating for. |
| `-group` | The set of templates to generate. Defaults to `resource`, which includes every template. |
| `-templates` | A comma-separated list of templates to generate instead of a group: `form`, `table`, `filter`, `action`, `resource`, `page`, `general`, `widget`. |

Pass either `-group` or `-templates`, not both.

### What gets generated
Beyond the constructors (`Form`, `FormInput`, `Table`, `TextColumn`, `Resource`, `ListPage`, ...), the generator writes type aliases named after your model, which make good return types for your own functions:

```go
type UserForm = form.FormDefinitionResolvable[models.User]
type UserTable = table.TableDefinition[models.User]
type UserResource = resource.IResource[models.User]
```

```go
func GetUserForm() *UserForm {
    return Form(getDriver()).Schema(FormInput("Name"))
}
```

Because the generated names are fixed (`Form`, `Table`, `FieldContext`, ...), generate aliases for only one model per package. Give each resource its own package, as in our [suggested project structure](./best_practices.md#project-structure).

#### Pair
Options for selects, radios and filters are key/value pairs, `collections.Pair[string, string]`. The generator gives you `Pair` as a shorthand for it, to cut down on the noise:

<<< @/sandbox/concepts/concepts.go#pair{go}

Both build the same options: the `Key` is what's stored, the `Value` what your user sees.

## Pruning unused helpers
::: info Not in a release yet
`prune:aliases` is on Iridium's `main` branch and ships with the next alpha after v0.1.0-alpha.15.
:::

Every helper in a generated file instantiates Iridium's generic builders for your model, and Go compiles all of them for every package, whether you call them or not. Once an app has a few dozen generated files, that's much of its build time.

The CLI can remove the helpers nothing in your module uses:

```sh
go run github.com/goiridium/iridium/cmd/iridium prune:aliases ./iridium/...
```

On one real app with 41 generated files, this took a cold `go build ./...` from about 143s to 55s.

A path can be a `*_iridium.go` file, the file it was generated from, a directory, or a directory followed by `/...` to include its subdirectories. Pass `--dry-run` to list what would be removed without changing anything.

A helper is kept when anything in the module uses it: its own package, another package importing it (matched by the package's real name, which can differ from its path), a dot import, or another helper that's kept. The command refuses to prune while any Go file in the module fails to parse, so a half-written file can't make a used helper look unused. A pruned file starts with a comment saying so.

:::warning Pruned helpers are gone
After pruning, a helper you haven't used yet doesn't exist: your editor stops suggesting it, and using it fails with `undefined: FormSelect` (or whichever helper). Run `go generate` on that file to bring every helper back, then prune again once your code is written. Pruning suits a release build or CI better than a package you're still writing forms in.
:::

## FAQ

### Why generics here?
Form elements, contexts, columns, etc. are statically typed so you can access the underlying struct in, say, an action, with full type support. For example, a record action for `models.User` hands your callbacks the `User` record directly, so you can customize your action's look & behaviour without type assertions.
:::info Tip
If this doesn't make sense, it doesn't have to! Experiment a little with forms, tables, resources, actions, etc. callback functions, and you'll understand the power of having a typed model within your request contexts.
:::

### Are these underlying structs GORM models?
Not necessarily.

Iridium aims to let you drive your forms, tables, etc. off of GORM models, elements in a slice, a file, an API, etc.

Please see the [drivers](../drivers/data/index.md) section of the documentation. The structs you define are interpreted by the `driver` you load for a particular resource.
