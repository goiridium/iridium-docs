# Custom Drivers
A custom driver is a set of functions that implement our `driver.Driver` interface and allow you to bridge between your resources and a source of data.

You could, for example, create an Iridium resource that reads and writes to:
* An API
* A Queue
* A File

## Writing a custom driver
You'll need to develop your own custom driver, then register it with Iridium before using it/