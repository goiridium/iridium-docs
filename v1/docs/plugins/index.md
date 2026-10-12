# Plugins
An Iridium plugin is a regular Go module that other Iridium apps can import: custom components, columns, fields, drivers, widgets, and more.
There's no special plugin API to learn. A plugin uses the same extension points your own app does:

* [custom fields](../forms/components/fields/custom.md), [columns](../tables/columns/custom.md) and [widgets](../widgets/custom.md);
* [data drivers](../drivers/data/custom.md) and [file drivers](../drivers/files/local.md);
* [overriding](../advanced/overriding/index.md) Iridium's own views and resolvers;
* [registered assets](../customization/assets.md) for the CSS and JS a plugin's components need. Namespace them with `Package` (see [assets for a plugin](../customization/assets.md#assets-for-a-plugin)) so they never clash with the app's or another plugin's.

Plugins can be shared with the community through Iridium's [plugin directory](https://goiridium.dev/plugins), making them easy for others to discover.

## Creating a Plugin
Guide coming soon. In the meantime, the [notes for plugin authors](../customization/assets.md#notes-for-plugin-authors) cover shipping styles, and our [Discord](https://discord.gg/WpCQ3EVRwg) is a good place to ask.

## Uploading a Plugin
Instructions for listing your plugin in the [directory](https://goiridium.dev/plugins) are coming soon. Until then, reach out to us on [Discord](https://discord.gg/WpCQ3EVRwg) or [GitHub](https://github.com/goiridium/iridium).
