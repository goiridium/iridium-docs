# Alpine
Iridium's table component maintains some client side state via an Alpine data component.

## Common Alpine state
Here is a selection of common Alpine variables you can access via [attributes](../advanced/attributes.md) throughout many of the components you'll use as part of your table:

```js
selectedRows: [],   // ids of the selected rows
rowIds: [],         // ids of the rows on screen
filters: {},        // filter name -> value
sorts: {},          // column name -> 'asc' | 'desc'
bulkActions: [],
search: '',
page: 1,
perPage: 10,
hiddenColumns: [],  // keys of the columns the user hid
columnOrder: [],    // column keys, in the user's order
loading: false,     // true while the table is fetching
```

Changing `search`, `page`, `perPage`, `sorts` or `filters` refreshes the table for you. There are helpers too, such as `setSearch(value)`, `setPage(page)`, `setPerPage(size)` and `setFilter(name, value)`, which leaves a [disabled](./filters/index.md#disabled) filter as it is.

## More Table State
For everything you can hook into, read the table component's JavaScript: [table.js](https://github.com/goiridium/iridium/blob/main/static/js/components/table.js).

## Custom actions + Alpine Example
When working with custom actions, like [header actions](./actions/header_actions.md), you can tie into the table's Alpine state client side to take more control of your table.

For example, here we're creating a header action that when clicked will set the search field of your table to `grace` (or clear it, if there's already a search):

<<< @/sandbox/tables/alpine.go#search-action{go}

<IridiumDemo id="alpine-search-action" :min-height="460" />

The action has no `Callback`, so clicking it never reaches your server: Alpine does all the work.

Attributes can bind state as well as react to clicks. This button shows every employee, and hides itself once they're all on screen:

<<< @/sandbox/tables/alpine.go#per-page-action{go}

<IridiumDemo id="alpine-per-page-action" :min-height="420" />
