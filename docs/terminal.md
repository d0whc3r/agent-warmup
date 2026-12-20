# Terminal interface

Run `agent-warmup` without arguments. The overview lists every agent, its enabled state, work hours and session usage. The header shows whether the scheduler is running and when the UI last read its status. Press `u` to refresh.

1. Choose an agent with `↑` or `↓`. Press `space` to enable or disable it. Only Claude starts enabled.
2. Press `d` to find the selected agent’s CLI. Press `enter` to edit its model, hours, weekly limit or binary path. Return with `esc`.
3. Review the enabled agents. Edits save immediately. An invalid edit leaves the file unchanged. Press `a` to install or update the schedule. Scheduled warmups use real quota.
4. For a manual warmup, press `r` or type `/run`. Review **all enabled agents** and press `enter` to send requests or `esc` to cancel. The non-interactive CLI command `agent-warmup run` still runs immediately.

Press `t` to switch between the overview and the 24-hour timeline. Each lane shows work hours, current and predicted windows, and the next check. `▼` marks the current time and `▽` marks the hour cursor. Use `[` and `]` to set the start and end of work hours.

The selected agent’s details and recent activity appear below the list. At 120 columns or wider, the editor opens alongside it. Press `/` for commands such as `hours claude 8-18`. Use `tab` to complete a command, agent or value.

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
