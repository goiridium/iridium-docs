# Live Components
A live component will perform a request to your backend whenever a user updates a particular component field.

This allows you to run your field level [validation](./validation.md), & [reactivity](./reactivity.md) you defined server-side for your users as they work on a form to make
the experience more dynamic.

This creates an experience for your users where validation & reactivity appears to happen client side, without introducing two validation or reactivity lifecycles for the developer.

## Live
The `Live` method uses Iridum's [attributes](../advanced/attributes.md) hooks to introduce HTMX attributes similar to the following:

```html
<input hx-post="/form/live" hx-trigger="changed input delay:500ms"
    hx-target="form" hx-swap="outerHTML"/>

<!-- For inputs like a switch, there is no included delay -->
```

This will trigger the `live` endpoint apart of your form with your form's current state

Only the validation for the changed field [(or dependent fields)](./reactivity.md), will trigger on `live` endpoints. Your entire form is then swapped back into your HTML to show your user any validation errors if their input does not satisfy your field's [validaiton](./validation.md) requirements.

## Downside of Live endpoints
`Live` inheritly posts your form to the backend and then waits for a network response. This means your form's validation and reactivity's performance is more often constraint by your network speed
than the actual validation & reactivity performance costs.

Of course, this also means there is one source of truth for your form - no duplicated logic across the front-end and backend, which can help prevent bugs, maintenance, and speed up your development time.

## Writing client-side reactivity
Client side reactivity and validation still has it place however. Iridium natively supports some basic [HTML input rules](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input) and will support better Alpine.js hook integration in the future.

If you need access to client-side logic today, you'll need to read through our [attributes](../advanced/attributes.md) section.