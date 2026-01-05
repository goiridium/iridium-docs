# Configuration
Iridium has some global state used to configure certain interal state of the application.

Our global config defaults to some pratical options already, but as you progress in building your applicaiton,
you'll want to override the default configuration





## Reading from an env
Iridium does not set its global configuration from an env. In fact, it's your responsibility to implement this if you want 
to use your `env` to set configuration. You can use any library for this like [go-env](https://github.com/Netflix/go-env)

<Tooltip text="" tip=""/>