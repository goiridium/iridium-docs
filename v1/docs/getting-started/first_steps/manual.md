# Building your first Iridium application (manually)
For this *manual* getting started guide, we'll be creating and launching a basic administrator panel with a list, edit, and create screen for a
single resource type. We've chosen to use an `Appointment` model with an array driver. Meaning we'll store, create, edit, list, etc. our appointments from
an in-memory array.

:::info Before you begin
If you'd prefer to skip a lot of manual steps please use our [cli](./cli.md).

Additionally, this example application is avaliable here: [https://github.com/iridiumgo/iridium-example](https://github.com/iridiumgo/iridium-example).
Feel free to clone and run it yourself.

Our full featured demo is also avaliable here: [a](https://iridiumgo.dev). Feel free to clone and run it yourself.
:::

## 1. Create a new Iridium package
Create a new go package in your application to store your iridium files
```sh
mkdir iridium
```

Then create a new directory for your panels, and a file for your admin panel.

<<<<<<< Updated upstream
=======
```go
//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Appointment -source=./iridium/models/appointment.go -driver=array
package appointments
```

Run generation from your module's root:
>>>>>>> Stashed changes

```sh
# in root directory.
# Create a new panel directory & admin_panel go file
mkdir iridium/panels
touch iridium/panels/admin_panel.go
```
*See more on panels [here](../../panels/index.md)*

Then in your `admin_panel.go` file paste the following code:

```go
// admin_panel.go

<<<<<<< Updated upstream
func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		Resources(
            /* Will register your first resource here */
        ).
		RootMiddleware(
			middleware.SetPanel,
		).
		PanelMiddleware(
			middleware.Spa,
			middleware.ErrorPages,
		)
=======
    "my-app/iridium/models"

    "github.com/goiridium/iridium/core/driver"
    "github.com/goiridium/iridium/core/driver/slicedriver"
    "github.com/goiridium/iridium/core/form"
    "github.com/goiridium/iridium/core/table"
)

var (
    appointments = []models.Appointment{
        {ID: 1, Name: "Planning meeting", Date: time.Now()},
    }
    appointmentsMu sync.RWMutex
)

func appointmentDriver() driver.IDriver[models.Appointment] {
    return slicedriver.NewSliceDriver[models.Appointment](&appointments, &appointmentsMu)
>>>>>>> Stashed changes
}
```
*We'll be attaching a `resource` we're about to create later so Iridium can register it.*


## 2. Create a resource
A resource is a collection of CRUD endpoints for a single model type. 

For example, we'll be using an `Appointment` model
stored inside our `models` directory for the remainder of this tutorial. You, naturally, would use your own model(s).

:::details Appointment example model
```go
// models/appointment.go
package models

type Appointment struct {
    ID        uint
    Name      string 
    Date      time.Time
}
``` 
:::


Now, create a resources directory.
```sh
# in root directory.
mkdir iridium/resources/
```

Then create a new directory and file for your chosen resource. 

```sh
mkdir iridium/resources/user/
touch iridium/resources/user/user_resource.go
```

## 3. Generate your resource type aliases
Inside your `user_resource.go` file, paste the following command to generate your resource's type aliases at the top of your file:

```go
//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=<Your model name> -source=<path to model file> -driver=array
```

:::details Example of valid generation command
```go
//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Appointment -source=./models/appointment.go -driver=array
```
:::

Then run that command. You should see a file called `user_resource_iridium.go` generated in your `resources/user` directory. You can ignore this file for now - it contains the generated type aliases 
and does not need to be edited.

## 4. Create a basic driver
In order to create a basic resource driven off an array driver, we'll need to create a new in-memory array with some example data and then register a driver for it.

:::info
In your actual application, you'd likely want to source this data from elsewhere, or use a [gorm](../../drivers/data/gorm.md) driver to connect to a database.
For this example, we're just defining an array with some sample data next to our resource definition to make the initial walkthrough easier.
:::

```go
// resources/user/user_resource.go
package user

myAppointments := []models.Appointment{
    {ID: 1, Name: "Appointment 1", Date: time.Now()},
    {ID: 2, Name: "Appointment 2", Date: time.Now()},
} 
```

After creating a new in-memory array of Appointments, we'll create a basic driver for it.

```go
// resources/user/user_resource.go
package user

myAppointments := []models.Appointment{
    {ID: 1, Name: "Appointment 1", Date: time.Now()},
    {ID: 2, Name: "Appointment 2", Date: time.Now()},
} 

// Create a function that returns an array driver for our in-memory array.
func getDriver() driver.IDriver[models.Appointment] {
    return arraydriver.NewArrayDriver[models.Appointment](&myAppointments)
}
```

## 5. Create a new resource
Now that we have a driver, we can create a method that returns a new resource instance.

```go
// resources/user/user_resource.go
package user

func GetAppointmentResource() AppointmentResource {
	return Resource("Jobs"). // Create a resource
		Driver(getDriver()) // Register the driver for this resource.
}
```

## 6. Create a new form
Now that we have a basic resource setup, we can create a method that returns a new form definition for our resource.

```go
// resources/user/user_resource.go
package user

// Create a form definition for our resource.
// Our form will have two fields:
// - Name: A Name field to store data in the appointment's Name property
// - Date: A Date field to store data in the appointment's Date property
func GetAppointmentForm() *form.FormDefinitionResolvable[models.Job] {
    return Form(getDriver()).
        Schema(
            FormInput("Name"),
            FormTime("Date"),
        )
}
```
*You can read more about forms [here](../../forms/index.md).*


## 7. Create a new table
We can also create a method that returns a new table definition for our resource. This allows us to list all our records in a table.

```go
// resources/user/user_resource.go
package user

func GetAppointmentTable() *table.TableDefinitionResolvable[models.Job] {
    return Table(getDriver()).
        Columns(
            TextColumn("Name"),
            TextColumn("Date"),
        )
}
```

*You can read more about tables [here](../../tables/index.md).*

## 8. Create your pages
Iridium's type alias file also provides some methods to quickly create common pages for your resource.

Below, we'll add a create, edit, view, and list page for our resource. To do this, go back to the function that defines your resource and add the following lines:

```go
// resources/user/user_resource.go
package user

func GetAppointmentResource() AppointmentResource {
	return Resource("Jobs"). 
		Driver(getDriver()).
		Pages(
		    // List page needs your GetAppointmentTable() method passed in
			ListPage(GetAppointmentTable()),
			
			// Create, view, and edit pages need 
			// your GetAppointmentForm() method passed in
			CreatePage(GetAppointmentForm()),
			ViewPage(GetAppointmentForm()),
			EditPage(GetAppointmentForm()),
		)
}
```

## 9. Register your resource
Go back to your `admin_panel.go` and register your new resource.

```go
<<<<<<< Updated upstream
// iridium/panels/admin_panel.go
// ...
        Resources(
            resources.GetAppointmentResource(), // Register here <---
        ).
// ...
=======
package panels

import (
    "net/http"

    "my-app/iridium/resources/appointments"

    "github.com/goiridium/iridium/core/panel"
    "github.com/goiridium/iridium/network/middleware"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
    return panel.NewPanel(mux).
        ID("admin").
        Path("admin").
        Resources(appointments.GetAppointmentResource()).
        Middleware(
            middleware.SetPanel,
            middleware.Compression,
            middleware.Spa,
            middleware.ErrorPages,
        )
}
>>>>>>> Stashed changes
```

## 10. Launch your application
Finally, find your `main.go` file and add in the following lines to create a new Iridium application and register your panel.

*You'll need to create a mux and pass it into your panel's `NewAdminPanel` method as show below.*

```go
// main.go
package main

import (
    "net/http"
    "my-app/iridium/panels"
<<<<<<< Updated upstream
=======

    "github.com/goiridium/iridium/core/iridium"
>>>>>>> Stashed changes
)

func main() {
   mux := http.NewServeMux()

   iridium.NewIridiumApp().
        RegisterPanels(
            panels.NewAdminPanel(mux),
        ).
        Serve(mux)
}
```

Now run your app!

```sh
go run main.go
```

Visit `http://localhost:3333/admin` to see your new panel!


## Next steps
Now that you've created your first Iridium panel, you can begin exploring the rest of the Iridium documentation to learn more about the features available.
