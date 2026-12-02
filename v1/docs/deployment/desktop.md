# Desktop Apps
Iridium doesn't have a desktop integration yet. Since an Iridium app is a plain `net/http` server, you can still wrap one in a desktop shell like [Wails](https://wails.io/):
start your server in a goroutine on a local address, then point the shell's window at it. [`ServeListener`](./index.md#serving-on-your-own-listener) helps here: you open the listener first, so you know the URL before you open the window.

If you try this, keep in mind that:
* any program on the machine can reach a server on `127.0.0.1`, so your panel still needs [authentication](../authentication/index.md);
* production settings make cookies `Secure`, and a webview may refuse them over plain HTTP (see [deployment](./index.md#what-production-changes)).

## Tips
* If you'll be storing data locally, it can be useful to lower the [debounce](../getting-started/global_config.md#input-debounce) on fields like inputs. It makes the UI feel much snappier, and your user's PC can likely handle the extra requests.

## Future
Post V1, additional docs and guides for running your Iridium powered applications as desktop apps will be created to better guide you through this process. Iridium likely needs a few additional features & hooks to make this experience easy.
