# Code Generation
::: info Note
Iridium's documentation assumes you are generating type aliases for your forms, resources, tables, etc.

You don't have to generate these type aliases for Iridium to work. If you prefer the more verbose definitions, you're free to use them. We recommend the aliases, though, to keep your code clean and readable.
:::
Iridium statically types form, table, resource, etc. elements for you based on the underlying struct you define them for. For example, a form based on a `User` struct will define its inputs, grids, cards, etc. with `User` as their generic type.

This produces a verbose DSL that is noisy to read, which is why Iridium bundles a code generator to smooth it over. The generated file is placed next to the file containing the `//go:generate` line, with the same name and an `_iridium` suffix.

## Example
A text area definition without the generated aliases:
```go
// form.go
fields.NewTextArea[models.User]("Bio").
    Live().
    AfterStateUpdated(
        func(state string, ctx *ctxform.Field[models.User]) (string, error) {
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
        func(state string, ctx *ctxform.Field[models.User]) (string, error) {
            err := ctx.Set("Name", state)
            return state, err
        },
    )
```
```go
// form_iridium.go (generated)
type FieldContext = *ctxform.Field[models.User]

func FormTextArea(name string) *fields.TextAreaResolvable[models.User] {
	return fields.NewTextArea[models.User](name)
}
//... More aliases.
```

## Running your code gen
Add a `//go:generate` line to the top of the file you'll write your definitions in:

```go
// iridium/resources/users_resource/resource.go
//go:generate go run github.com/goiridium/iridium/cmd/alias -type=User -source=models/user.go
package users_resource
```

Then, from your module's root, run:

```sh
go generate ./...
```

This writes `resource_iridium.go` next to `resource.go`. Rerun it whenever you change the `//go:generate` line or update Iridium, so the aliases match the version you're using.

:::warning
Don't edit the generated file by hand. Your changes are lost the next time it's generated.
:::

### Flags

| Flag | Meaning |
| --- | --- |
| `-type` | *(required)* The struct to generate aliases for. Use `any` for aliases that aren't tied to a model. |
| `-source` | The file declaring the struct, relative to your module's root. Leave it out when the struct is declared in the file you are generating for. |
| `-group` | The set of templates to generate. Defaults to `resource`, which includes every template. |
| `-templates` | A comma-separated list of templates to generate instead of a group: `form`, `table`, `filter`, `action`, `resource`, `page`, `general`, `widget`. `general` is always included. |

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
Every helper in a generated file instantiates Iridium's generic builders for your model, and Go compiles all of them for every package, whether you call them or not. Once an app has a few dozen generated files, that's much of its build time.

The [CLI](./first_steps/cli.md) can remove the helpers nothing in your module uses:

```sh
go tool iridium prune:aliases ./iridium/...
```

The more generated files your app has, the more of a cold `go build` this saves.

A path can be a `*_iridium.go` file, the file it was generated from, a directory, or a directory followed by `/...` to include its subdirectories. Pass `--dry-run` to list what would be removed without changing anything.

A helper is kept when anything in the module uses it: its own package, another package importing it (matched by the package's real name, which can differ from its path), a dot import, or another helper that's kept. Only your module's own code is read, so another module that uses the helpers (one nested in yours, or beside it in a `go.work` workspace) can lose one it needs. The command refuses to prune while any Go file in the module fails to parse, so a half-written file can't make a used helper look unused. A pruned file starts with a comment saying so.

:::warning Pruned helpers are gone
After pruning, a helper you haven't used yet doesn't exist: your editor stops suggesting it, and using it fails with `undefined: FormSelect` (or whichever helper). Run `go generate` on that file to bring every helper back, then prune again once your code is written. Pruning suits a release build or CI better than a package you're still writing forms in.
:::

## FAQ

### Why generics here?
Form elements, contexts, columns, etc. are statically typed so you can access the underlying struct in, say, an action, with full type support. For example, a record action for `models.User` hands your callbacks the `User` record directly, so you can customize your action's look and behaviour without type assertions.
:::info Tip
This makes more sense once you've written a few callbacks for forms, tables and actions: each one receives your model's type, not an untyped value.
:::

### Are these underlying structs GORM models?
Not necessarily.

Iridium aims to let you drive your forms, tables, etc. off of GORM models, elements in a slice, a file, an API, etc.

Please see the [drivers](../drivers/data/index.md) section of the documentation. The structs you define are interpreted by the `driver` you load for a particular resource.
