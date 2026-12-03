# validation

Requires Go 1.26.11 or newer. The local runtime and CI use Go 1.27.4.
The Go runtime and lint tool are pinned in `mise.toml`. Run `mise exec -- make ci`
to verify the lint configuration, formatting, race tests, and statement coverage.
