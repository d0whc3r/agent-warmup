# Troubleshooting

Run `agent-warmup status` and `agent-warmup logs` first. The log shows why a check skipped an agent or why a request failed.

## Command not found

Run `~/.local/bin/agent-warmup version`. If it works, add `~/.local/bin` to your shell’s PATH. If an older version runs instead, use `type -a agent-warmup` to find competing installations.

## Agent missing or blocked

Run the provider CLI directly and sign in. For Claude, check that `tmux` is installed. For Z.AI or MiniMax, connect the plan in OpenCode. Then run `agent-warmup detect --apply` and `agent-warmup provider list`. See [supported providers](providers.md).

## No warmup at the expected time

Check that the agent is enabled and its work hours include the current hour. Press `a` in the terminal interface to apply saved changes. After editing the file by hand, run `agent-warmup restart`. An active window, a weekly limit or a cooldown can also explain a skipped request. See [scheduling](scheduling.md).
