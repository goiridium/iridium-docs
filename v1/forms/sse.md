# Live Reset via SSE
Forms can be reset via a specific SSE event, meaning the server can tell the form to fetch a fresh version of itself.

Generally, you should allow users to control their forms dynamically through [reactivity](./reactivity.md) initiated by themselves,
but there are cases where your form needs to act more like a live data display than a traditional CRUD form.

For example, imagine the following scenario:
1. You want to allow users to generate a weekly report and see any updates as the process runs live.
2. So you make a new `create` page where users can configure their report.
3. After the user specifies their report and hits `submit`, they are re-directed to a view page.
4. The view page has a text-area component that shows logs as the report runs.
5. You want those logs to update live as the report runs instead of requiring the user to refresh the page.
6. Once the job completes, you flip a bit, and hide the live log view and display all the final fields.

SSE's for Iridium's forms allow you to achieve this live, instantly updating, data view.