# Plugins
An Iridium plugin is a regular Go module that other Iridium apps can import: custom components, columns, fields, drivers, widgets, and more.
There's no special plugin API to learn. A plugin uses the same extension points your own app does:

* [custom fields](../forms/components/fields/custom.md), [columns](../tables/columns/custom.md) and [widgets](../widgets/custom.md);
* [data drivers](../drivers/data/custom.md) and [file drivers](../drivers/files/local.md);
* [overriding](../advanced/overriding/index.md) Iridium's own views and resolvers;
* [registered assets](../customization/assets.md) for the CSS and JS a plugin's components need. Namespace them with `Package` (see [assets for a plugin](../customization/assets.md#assets-for-a-plugin)) so they never clash with the app's or another plugin's.

The [plugin directory](https://goiridium.dev/plugins) lists plugins you can use today. [Iridium for Laravel](../../laravel/index.md), which serves your panels inside a Laravel for Go app, has its own section in these docs.

To share a plugin with the community, post it in [GitHub Discussions](https://github.com/goiridium/iridium/discussions).

## Creating a Plugin
There's no step-by-step plugin guide yet. Start from the pages above; the [notes for plugin authors](../customization/assets.md#notes-for-plugin-authors) cover shipping styles, and [GitHub Discussions](https://github.com/goiridium/iridium/discussions) is a good place to ask.
