# Drivers
Drivers power your resources and bridge the gap between your forms, tables, widgets, etc. and your chosen data source.

Iridium's objective is not to tie you into using `GORM` as the backer for all your app's core data management. It's up to you to instruct Iridium where your data lives, either in a database via a `GORM` interface, an in-memory array, or somewhere else entirely.

## Supported Drivers
* GORM Driver
* Array Driver
* Custom Drivers

## Limits of Iridium Drivers
Iridium's drivers inherently need to be able to handle saving, reading, sorting, etc. an unknown struct in order to allow you, the developer, to plug-and-play with them immediately and 
auto-magically wire up your data layer without writing any custom code.

However, this means our drivers are relatively slow compared to writing your own custom methods. And, in some cases, like sorting/filtering many millions of records in our array
driver, extremely slow, due to a reliance on run-time reflection in certain areas. Additionally, our default drivers purposely avoid multi-threading on array drivers.

Ultimately, for small collections of data, these drivers will suit most dev's needs, and do help you spin up your application quickly, but there can come a time when the performance overhead
starts to become quite noticeable. We offer some easy ways to speed things up.

### Custom Callbacks
*These are almost required for the array driver for medium or larger sized data*

Iridium's drivers offer callbacks to allow you to define how filters and sorting are applied to your table.

### Custom Drivers
Iridium allows you to write and register your own driver. This allows you to make your data layer be anything you want (files, DBs, serial bus, whatever), but it also allows you to become
more specific about the type of data involved. Our drivers are slow because we don't know what your data or infastructure looks like, so we have to use some reflection and keep things
general. However, you do know what these requirements are, and therefore can fully customize your driver to be as efficient as possible for your environment and your targeted data and introduce 
your own caching and other performance techniques like multithreaded searches, etc.

Additionally, you can completely ignore some costly decisions Iridium bakes in for certain features. Our drivers require you to `Select *` everything, because we want you to be able to write callbacks
in your table that can change their behaviour on an individual row basis with full type support. You may not use this feature or only use a couple fields, but we can't know that. However, in your
own driver, you can easily set this Model array to null and not use those callbacks to drastically speed up performance.

:::warning **Using something other than our GORM driver limits some of your functionality**

Our GORM driver is a special driver, since it allows us to easily provide you methods to perform joins across tables and other DB specific logic.

It should be clear that if you have an array or custom driver, we do not provide hooks for cross table joins, because you're (likely) working outside a table! 

It is certaintly possible to fake joins across say two array elements, but we want to keep your array & custom drivers simple for `V1` of Iridium. You'll need to keep your forms and tables related directly to your chosen data for the time being.
:::

### FAQ
* Do I have to use GORM to communicate with my DB?
    * Short answer, no. You can write a custom driver and write raw SQL if you'd prefer. You could also use your own ORM of choice in your custom driver.
    * If you're asking if you can use another ORM with all the functionality of our GORM driver, unfortunately not right now. If you'd like to convert our GORM driver into the ORM of your choosing and contribute that to the project, then absolutely! <Tooltip tip="We're a small project right now after-all."/>
