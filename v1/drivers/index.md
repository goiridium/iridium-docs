# Drivers
Drivers power your resources and bridge the gap between your forms, tables, widgets, etc. and your chosen data source.

Iridium's objective is not to tie you into using `GORM` as the backer for all your app's core data management. It's up to you to instruct Iridium where your data lives, either in a database via a `GORM` interface, an in-memory array, or somewhere else entirely.

## Supported Drivers
* GORM Driver
* Array Driver
* Custom Drivers

:::warning **Using something other than our GORM driver limits some of your functionality**

Our GORM driver is a special driver, since it allows us to easily provide you methods to perform joins across tables and other DB specific logic.

It should be clear that if you have an array or custom driver, we do not provide hooks for cross table joins, because you're (likely) working outside a table! 

It is certaintly possible to fake joins across say two array elements, but we want to keep your array & custom drivers simple for `V1` of Iridium. You'll need to keep your forms and tables related directly to your chosen data for the time being.
:::

### FAQ
* Do I have to use GORM to communicate with my DB?
    * Short answer, no. You can write a custom driver and write raw SQL if you'd prefer. You could also use your own ORM of choice in your custom driver.
    * If you're asking if you can use another ORM with all the functionality of our GORM driver, unfortunately not right now. If you'd like to convert our GORM driver into the ORM of your choosing and contribute that to the project, then absolutely! <Tooltip tip="We're a small project right now after-all."/>
