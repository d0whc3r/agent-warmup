# Command reference

Run `agent-warmup` in a terminal to open the interactive interface. The CLI works in scripts too. **The run command sends real requests immediately and uses quota.**

```text
agent-warmup                                 Open the terminal UI
agent-warmup web                             Serve the local web panel and print its private link
agent-warmup status [AGENT]                  Show the scheduler and every enabled agent, or one agent
agent-warmup usage [AGENT]                   Read the usage of every enabled agent now, or one agent
agent-warmup run [AGENT]                     Warm every enabled agent now, or one agent
agent-warmup start | stop | restart          Install, remove, or reload the scheduler
agent-warmup logs [-f]                       Show the warmup log
agent-warmup detect [--apply]                Find the installed agent CLIs
agent-warmup provider [list]                 List the agents
agent-warmup provider AGENT enable|disable   Turn an agent on or off
agent-warmup provider AGENT model NAME       Set an agent's model
agent-warmup provider AGENT binary PATH      Set an agent's binary path
agent-warmup upgrade                         Replace the binary with the latest release
agent-warmup uninstall                       Remove the scheduler, tmux sessions, arm scripts, workdir, and cache
agent-warmup version                         Print the version, commit, and build date
agent-warmup completion bash|zsh|fish|powershell  Print a shell completion script
```

`AGENT` is an agent ID, for example `claude` or `codex`. Without it, `status`, `usage`, `run`, and the scheduler's hidden `tick` command act on every enabled agent. To change the work hours or the weekly stop, use the [web panel](web.md), the terminal UI or edit `config.toml`.

The global flag `-v` (`--verbose`) logs debug details to stderr. Exit status 0 means success, 1 an error, and 2 a bad command line. When an arm script fails, `run` and the scheduler's hidden `tick` command print the agent and the script's status, for example `✗ kimi failed (status 7)`. Then they exit with 1.

Run `agent-warmup --help` to see the paths of the configuration file, the cache, the logs, and the launchd plist.

## Upgrade and uninstall

`agent-warmup upgrade` downloads the latest GitHub release, makes sure that its checksum is correct, and replaces the binary in place. `agent-warmup version` prints the version you have.

`agent-warmup uninstall` removes the scheduler entries, the tmux sessions, the arm scripts, the workdir when it is inside `WARMUP_HOME`, and the usage cache. It keeps `config.toml` and the logs. Delete the binary yourself if you no longer want it.
