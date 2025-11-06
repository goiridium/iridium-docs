# Policies
Policies are a group of authorization checks that concern one model or struct in particular. They traditionally map directly to CRUD
actions, meaning you generally should define policies for all of your particular models/resources. They can be extended
beyond traditional CRUD operations as well.

When you define a form or table page apart of a resource, those pages will check for your model's policy file to understand 
what the currently logged in user can perform. *If none are registered, it will allow all operations.*

For example, you can set certain conditions based on the currently logged in user
to prevent them from, say, deleting a certain model like Appointments if their role is not `admin`.

## Defining a policy

