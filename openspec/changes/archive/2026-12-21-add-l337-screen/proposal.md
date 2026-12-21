# Proposal: add-l337-screen

## Why

Operators need an inspectable terminal screen in `r2d2` to browse, edit, delete, sync, harvest, and dream over the shared `l337` cross-agent memory store without touching agent transcripts or raw files manually, and `r2d2 health` should report `l337`'s SQLite backup in `nebula s3`.

## What Changes

- Require the published `github.com/ryangerardwilson/l337` module (no `replace` directive).
- Add `internal/l337screen` implementing `r2d2 l337` in process using `l337/memory`.
- Register `l337` in `internal/screen` (`Screens` and `Own`) and dispatch it from `internal/cli`.
- Add `s3://backups/l337.sqlite` to `internal/health/catalog.go`.

## Non-goals

- Running `l337` CLI subprocesses from `r2d2` (operations call exported `l337/memory` functions directly in process).

## Affected Capabilities

- `r2d2`
- `health`
