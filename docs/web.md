# Web panel

Run `agent-warmup web` and open the private link printed in your terminal. Keep the command running while you use the panel. The binary includes the site, so you only need a browser with JavaScript enabled.

The link grants control of the CLI, including executable paths. Keep it private. Each launch listens on a new local port on `127.0.0.1` and generates a new access key. If you lose the connection, open the complete link from the current terminal.

![Schedule showing two enabled agents, their work hours and quota readings, and the activity log](screens/agent-web-schedule.png)

The screenshots use an isolated profile with sample readings and logs.

## Configure an agent

1. Choose **Edit** next to the provider. Check **Enable warmups** to include it in scheduled checks and manual runs.
2. Enter the model and the path to a trusted executable. **Detect** looks for an installed CLI. Review the path before saving.
3. Enter local hours. A start of 9 and end of 18 includes 09:00 through 17:59. Use 24 for midnight.
4. Set the weekly stop percentage. Scheduled warmups skip the provider at or above this threshold when weekly usage is available.
5. Choose **Save changes**. The CLI validates and writes [config.toml](configuration.md) and reapplies an active schedule. If another window changed the same provider, cancel and reopen the editor to review its settings.

![Mobile editor for Codex with a 9 to 18 workday and an 85 percent weekly stop](screens/agent-web-edit.png)

## Monitor and run

Choose **Start scheduler** to install the schedule. The next check is when the scheduler evaluates the agents. It may [skip a request](scheduling.md). Orange blocks mark enabled work hours and the dark line marks the current local time. **Restart** removes and reinstalls the schedule.

The panel rereads status, cached usage and the last 200 log lines every five seconds while visible. Use **Check usage** for a fresh probe. A dash means no percentage is available. Filter **Activity log** by agent or message to narrow down a failure.

**Run now** asks you to confirm the enabled agents. It sends real requests immediately and spends quota, even outside work hours.

## Stop the panel or the schedule

Press **Ctrl+C** in the terminal to stop the panel. Closing the tab leaves the server running. To stop scheduled checks too, choose **Stop scheduler** before leaving or run `agent-warmup stop`.
