# Pages
There are generally 3 types of pages supported by Iridium:
1. Panel Pages
2. Base Pages
3. External Pages

Most users will only ever interact with Panel Pages. Iridium has a single `base` page, and no builtin `external pages`, though they exist for you to work with if required.

## Panel Pages
Panel pages are any pages that belong to your current [Panel](../panels/index.md). They allow you to specify a title, description, header actions, header widgets,
and some content, either a table, form, or custom. They are wrapped by Iridium's navigation bar and header.

## Base Pages
Base pages are pages that are apart of your panel, but they are not wrapped inside your navigation or header bars, don't offer header widgets or header actions hooks, etc.
They are essentially a bare page.

Iridium's login page is considered a `base` page. You can learn about overriding the login page here:

## External Pages
External pages are simple a hook to allow you to render out content you borrow from Iridium, like say buttons, or form fields, outside of your panel's route.

For example, you could create a custom page at `/info` that borrow's Iridium's components, and is not apart of your panels.