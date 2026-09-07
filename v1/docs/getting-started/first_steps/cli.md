# Scaffolding your app
:::info
Iridium's CLI tool is under active development.

<<<<<<< Updated upstream
For early adopters looking to get started, please see [here](./manual.md)
:::
=======
You can run the CLI directly from the Iridium module without installing another binary:

```sh
go run github.com/goiridium/iridium/cmd/iridium init my-admin
cd my-admin
```

`init` creates a new project with Iridium's starting directories and boilerplate. Pass `.` instead of `my-admin` when you want to scaffold the current directory.

Once you have a model, the CLI can also scaffold a resource:

```sh
go run github.com/goiridium/iridium/cmd/iridium make:resource Appointment ./iridium/models/appointment.go appointments
```

The arguments are the model name, the model file, and the resource directory name. Review the generated files before building out your form and table; the CLI provides a starting point rather than hiding how an Iridium application is assembled.

If you would rather create each part yourself, continue with the [manual guide](./manual.md).
>>>>>>> Stashed changes
