# Policies
Policies are a group of authorization checks that concern one model or struct in particular. They traditionally map directly to CRUD
actions, meaning you generally should define policies for all of your particular models/resources. They can be extended
beyond traditional CRUD operations as well.

When you define a form or table page apart of a resource, those pages will check for your model's policy file to understand 
what the currently logged in user can perform. *If none are registered, it will allow all operations.*

For example, you can set certain conditions based on the currently logged in user
to prevent them from, say, deleting a certain model like Appointments if their role is not `admin`.

## Defining a policy
To create a new policy, we recommend creating a `policy` directory in your application. [Best Practicies](../../getting-started/best_practices.md).

Each policy file direclty relates to one particular model. As an example, if your application has an appointment model (with a list of appointments, create/edit/view page, etc.) 
you'll want to create a `appointment_policy.go` file.

```sh
# create a policy directory inside your Iridium directory 
mkdir iridium/policies

# create a new policy file
touch user_policy.go
```

Inside your policy file, you can define any number of functions attached to a policy struct to control certain permissions.

Each policy method must at a minimum accept Iridium's `context.CustomContext` interface.

Below, we'll show an example of defining & registering a policy for a custom appointment model defined in the`Appointment` struct. <Tooltip tip="Please keep in mind models.Appointment is a stand-in for any custom model/struct you need in your application. It's not an Iridium type - just an example."/>

```go

// Your policy struct has no content, it's solely used to organize
// related methods
type AppointmentPolicy struct {}

// A function that defines whether users can create a particular appointment
func (_ AppointmentPolicy) Create(ctx context.CustomContext) bool {
    // As an example, only users with an id of `1` can create apppointments.
    return ctx.User().GetId() == 1
}
```

Policy methods also allow any number of arguments. This is particularly useful when defining permission checks like `edit`.

```go

func (_ AppointmentPolicy) Edit(ctx context.CustomContext, appointment *Appointment) bool {
    // Users can only edit an appointment if they are the owner of that appointment
    if appointment.User.Id == ctx.User().GetId() {
        return true
    }
    return false
}
```

Additionally, you can provide information about the policy check if you want greater insight why it passed or failed elsewhere in your application

```go
func (_ AppointmentPolicy) Delete(ctx context.CustomContext, appointment *Appointment) auth.Response {
    if appointment.User.Id == ctx.User().GetId() {
        return auth.Allow()
    }
    return auth.Deny("You must be an appointment's owner to delete it")
}
```

## Registering Policies
You'll need to register all of your policy files with their underlying type when booting iridium.

You can do this by creating a method in your main statement to organize each policy registration and calling that before serving Iridium. 
If you'd prefer, you can also include `init` statements in each policy file to register them as they are used. The choice is yours.


:::info
All three of these methods are functionally equivalent. Whatever you prefer
:::
### Register a policy
You can register a new policy as using the `RegisterPolicy` method as so:

```go
import "github.com/iridiumgo/iridium/bootstrap/auth/policy"

policy.RegisterPolicy(&Appointment, &AppointmentPolicy{})
```


### Register multiple policies
You can register multiple policies at once using `RegisterPolicies`

```go
import "github.com/iridiumgo/iridium/bootstrap/auth/policy"

policy.RegisterPolicies(map[interface{}]policy.Policy{
    models.Post{}:    &policies.PostPolicy{},
    models.Comment{}: &policies.CommentPolicy{},
    models.User{}:    &policies.UserPolicy{},
})
```

### Register a typed policy
If you'd prefer to register a policy using types rather than passing empty instantiations, you can do so as:

```go
import "github.com/iridiumgo/iridium/bootstrap/auth/policy"

policy.RegisterTypedPolicy[Appointment, AppointmentPolicy]()
```

## Common Policy Methods
Here is a list of common methods found in policy files. Please note, none of these are required - you can create policy methods with your own names
and implementation and call them throughout Iridium

* View <- Determine if a user can view a particular model bubbaino
* ViewAny <- A
* Create <- Authorize creations
* Edit <- Authorize edits
* Delete <- Authorize deleting data
* 

## Calling a policy
Iridium will attempt 

