# Changelog

## [2.2.1](https://github.com/d0whc3r/agent-warmup/compare/v2.2.0...v2.2.1) (2026-12-20)


### Bug Fixes

* publish releases only after verifying all uploaded assets ([5521016](https://github.com/d0whc3r/agent-warmup/commit/55210166bf2e9270be991c61a576093df04381a4))

## [2.2.0](https://github.com/d0whc3r/agent-warmup/compare/v2.1.0...v2.2.0) (2026-12-20)


### Features

* serve an embedded Astro control panel with agent-warmup web ([7de076d](https://github.com/d0whc3r/agent-warmup/commit/7de076d8a8e89776b9a84f026dd0e4ef76014486))

## [2.1.0](https://github.com/d0whc3r/agent-warmup/compare/v2.0.0...v2.1.0) (2026-12-20)


### Features

* **tui:** guide setup and review enabled agents before warmups ([57ca685](https://github.com/d0whc3r/agent-warmup/commit/57ca685c9f034fdc9ee90f26b26bbed9ab069b40))


### Bug Fixes

* **deps:** update module charm.land/bubbletea/v2 to v2.4.1 ([#33](https://github.com/d0whc3r/agent-warmup/issues/33)) ([c1491eb](https://github.com/d0whc3r/agent-warmup/commit/c1491eb125523dd37095e01bf2ea0f897f153a52))
* **deps:** update module github.com/charmbracelet/x/ansi to v0.12.1 ([#35](https://github.com/d0whc3r/agent-warmup/issues/35)) ([6c4ffb2](https://github.com/d0whc3r/agent-warmup/commit/6c4ffb28d6db2b0569f644b8b6f3ed7c7455574e))

## [2.0.0](https://github.com/d0whc3r/agent-warmup/compare/v1.3.0...v2.0.0) (2026-11-27)


### ⚠ BREAKING CHANGES

* the configuration moves from warmup.env to config.toml (migrated once, warmup.env.bak kept). Fixed mode, the default agent, the scheduler choice, the tmux session name, and the tick interval are no longer configurable. Release assets are named agent-warmup-<os>-<arch> with amd64 instead of x64, and checksums.txt replaces SHA256SUMS.

### Features

* rewrite agent-warmup in Go ([#27](https://github.com/d0whc3r/agent-warmup/issues/27)) ([9957e5b](https://github.com/d0whc3r/agent-warmup/commit/9957e5ba88b56c6df6881276dd4b59a141dec345))
