# <img src="website/public/icon.svg" width="48" height="48" alt=""> agent-warmup

Schedule a small request to your coding agent before you start work. On a fixed five-hour plan, a successful warmup at 08:00 can put the next reset at 13:00. On rolling plans, a warmup checks availability.

**Each warmup uses real quota.** Only Claude Code starts enabled. You can also use Codex, Z.AI, Kimi, OpenCode Go, MiniMax and Antigravity. [Check your provider](docs/providers.md).

## Contents

- [Install](#install)
- [Set your schedule](#set-your-schedule)
- [Web panel](#web-panel)
- [Help](#help)

## Install

You need macOS or Linux and a supported CLI that you’ve signed in to. Claude Code also needs `tmux`.

```sh
curl -fsSL https://raw.githubusercontent.com/d0whc3r/agent-warmup/main/install.sh | bash
agent-warmup
```

[Installation options and verification](docs/install.md) • [Website and searchable docs](https://d0whc3r.github.io/agent-warmup/)

## Set your schedule

1. Select an agent with the arrow keys. Press **Space** to turn it on or off.
2. Press **d** to find its CLI. Press **Enter** to edit work hours and **Esc** to return.
3. Press **a** to apply the schedule. Use **t** to see the timeline.

Run `agent-warmup status` to check the schedule or `agent-warmup stop` to stop it. To try a warmup now, press **r** in the interface and review the agents before confirming.

![Example data showing Claude and Codex enabled, with session usage, estimated resets and the next check](docs/screens/overview.png)

<details>
<summary>Explore the editor, timeline and run confirmation with sample data</summary>

**Enter** opens settings for the selected agent.

![Claude settings with work hours selected, Haiku as the model and a 90% weekly stop](docs/screens/editor.png)

**t** switches to the 24-hour timeline.

![Claude and Codex timelines showing work hours, active windows and predicted windows](docs/screens/timeline.png)

**r** lists all agents that will receive a request. Press **Esc** to cancel.

![Confirmation listing Claude and Codex, with Enter to run both or Esc to cancel](docs/screens/review.png)

</details>

## Web panel

Run `agent-warmup web` and open the private link in your terminal. [Configure providers, check usage and filter logs](docs/web.md) from the same binary. Press **Ctrl+C** to close the panel. The scheduler keeps running.

![Web panel showing work hours and usage for Claude and Codex](docs/screens/agent-web-schedule.png)

## Help

[Terminal shortcuts](docs/terminal.md) • [Commands](docs/commands.md) • [Configuration](docs/configuration.md) • [Scheduling](docs/scheduling.md) • [Troubleshooting](docs/troubleshooting.md)

[Development](docs/development.md) • [Architecture](docs/architecture.md) • [MIT license](LICENSE)
