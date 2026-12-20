# Terminal interface

Run `agent-warmup` without arguments. The overview lists every agent, its enabled state, work hours and session usage. The header shows whether the scheduler is running and when the UI last read its status. Press `u` to refresh.

## Contents

- [Agent overview](#agent-overview)
- [Configure an agent](#configure-an-agent)
- [Read the timeline](#read-the-timeline)
- [Review a manual run](#review-a-manual-run)
- [Key bar](#key-bar)
- [Mouse](#mouse)

## Agent overview

These screenshots use sample data. Claude is the only agent enabled on a fresh install.

![Claude and Codex enabled, with session usage, estimated resets and the next check](screens/overview.png)

## Configure an agent

Use ↑ and ↓ to select an agent. Press `space` to turn it on or off and `d` to find its CLI. Press `enter` to open the editor. On terminals at least 120 columns wide, it opens alongside the overview.

![Claude settings with work hours selected, Haiku as the model and a 90% weekly stop](screens/editor.png)

Select **work hours**, press `enter` and type a range such as `8-18`. Press `enter` to save and `esc` to return. You can also press `/` and type `hours claude 8-18`. Use `tab` to complete a command, agent or value.

Valid edits save immediately. An invalid edit leaves the file unchanged. Press `a` to install or update the schedule. **Scheduled warmups use real quota.**

## Read the timeline

Press `t` to switch between the overview and the timeline. Each row shows work hours, current and predicted windows, and the next check. When the schedule is inactive or changes are pending, the timeline is a preview.

![Claude and Codex timelines showing work hours, active windows and predicted windows](screens/timeline.png)

`▼` marks the current time. Use ← and → to move the hour cursor `▽`. Press `[` to start at that hour or `]` to end after it.

## Review a manual run

Press `r` or type `/run` to review **all enabled agents**, including those outside work hours.

![Confirmation listing Claude and Codex, with Enter to run both or Esc to cancel](screens/review.png)

Press `enter` to send requests or `esc` to cancel. The non-interactive CLI command `agent-warmup run` sends requests immediately.

## Key bar

The two lines at the bottom are the key bar. Each key shows in a box, followed by what it does. The key bar changes with what is open: the overview, timeline, run confirmation, edit panel, the command line, a typed value, the log, or the help. `?` shows every key.

| Key | Action |
| --- | --- |
| `↑`/`↓` or `k`/`j` | Select the previous or next agent |
| `t` | Switch between the overview and timeline |
| `←`/`→` or `h`/`l` | Move the hour cursor |
| `space` | Turn the agent on or off |
| `m` | Use the next suggested model |
| `[` / `]` | Start the work hours at the cursor / end them after the cursor |
| `w` | Type the weekly stop percent |
| `enter` | Open the edit panel |
| `d` | Detect the agent's binary |
| `r` | Review a warmup for all enabled agents |
| `a` | Apply the schedule (install the scheduler) |
| `x` | Stop the scheduler |
| `v` | View warmup.log |
| `u` | Refresh the status |
| `/` | Open the command line |
| `?` | Show all keys and commands |
| `esc` | Close the panel, the help, the log, or the command line |
| `q`, `ctrl+c` | Quit |

In the edit panel, `↑`/`↓` select a field, `←`/`→` change it, and `enter` types a new value.

## Mouse

The mouse does the same things as the keys. Every action still has a key.

- Click an agent in either view to select it.
- Click a lane's hour strip to move the hour cursor to that hour.
- Drag across the hour strip to set the work hours: they start at the hour where you press and end after the hour where you release.
- Use the wheel to move through the lanes, or to scroll the log.
- Click a key in the key bar to press it.
- Click a field of the edit panel to select it.

You can turn every agent off. The scheduled tick then does nothing.

The UI fits an 80x24 terminal and does not use color alone to show state: each state has a symbol, and the legend explains them. It respects `NO_COLOR`. Without a terminal, `agent-warmup` prints the status instead.
