# Install and set up

Use agent-warmup on macOS or Linux with a coding CLI you already use. Log in to the CLI first. Claude Code also needs `tmux`.

## Install the binary

```bash
curl -fsSL https://raw.githubusercontent.com/d0whc3r/agent-warmup/main/install.sh | bash
```

The script installs one static binary at `~/.local/bin/agent-warmup` for macOS or Linux on amd64 or arm64. It makes sure that the sha256 checksum of the download is correct.

- Set `INSTALL_DIR` to install somewhere else.
- Set `VERSION=v1.2.3` to install a specific release. The default is the latest release.

The script also removes what an older TypeScript install left behind: the old launchd job, the old cron block, and their tmux sessions. When an old global install of `agent-warmup` comes earlier on your `PATH`, the script prints the command that removes it.

If macOS blocks the first launch, allow it in System Settings > Privacy & Security > Open Anyway.

Each release carries a signed build provenance attestation for the binaries and `checksums.txt`. To check that a binary comes from this repository's release workflow, run [`gh attestation verify`](https://cli.github.com/manual/gh_attestation_verify):

```bash
gh attestation verify ~/.local/bin/agent-warmup --repo d0whc3r/agent-warmup
```

## Choose your agents

Open `agent-warmup`. Only Claude starts enabled. Use the arrow keys to select each agent and Space to turn it on or off. Press `d` to find its CLI, then Enter to set work hours. Press Esc to return.

**Each warmup uses real quota.** Press `a` to install the schedule when you are ready. For a manual test, press `r`, check the list of agents and press Enter to send requests or Esc to cancel.

## Check the schedule

Run `agent-warmup status` to see the scheduler and enabled agents. Use `agent-warmup logs -f` to follow decisions and `agent-warmup stop` to remove the schedule. See the [terminal guide](terminal.md) for all shortcuts.

For a new installation using only Codex, the equivalent setup from the shell is:

```sh
agent-warmup detect --apply
agent-warmup provider codex enable
agent-warmup provider claude disable
agent-warmup start
agent-warmup status
```
