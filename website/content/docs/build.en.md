---
title: Build from source
description: Build Policy Gate in Go or point the published binary to your own policy pack.
url: /build/
weight: 20
---

## When should I build?

If you only want to use rules from your fork, **you do not need** a new executable. Check out the pack and pass `--config` and `--profile`. Build when you change the CLI source or want to test a new behavior.

## Build at your fork root

For v1.2.0, install **Go 1.26 or a compatible version** as specified by [`go.mod`](https://github.com/iacstack/iac-policy-gate/blob/v1.2.0/go.mod). The first build may download Go modules.

~~~bash
go version
mkdir -p bin
go build -mod=readonly -trimpath -o bin/iac-policy-gate ./cmd/iac-policy-gate
./bin/iac-policy-gate --version
~~~

A local build without release metadata reports `dev` from `--version`. That is expected.

## What happens if I omit `--config`?

The CLI reads `policy-gate.yaml` from the current working directory and defaults to the `basic` profile. Keep a team-owned `policy-gate.yaml` in your checkout and run from there, or specify the path on the runner.

To build with a different default **local file**, change the second argument to `flags.String("config", ...)` in [`internal/gate/cli.go`](https://github.com/iacstack/iac-policy-gate/blob/v1.2.0/internal/gate/cli.go), for example:

~~~text
config := flags.String("config", "company/policy-gate.yaml", "local policy configuration")
~~~

Then rebuild. The path is relative to the working directory. **There is no default repository URL:** putting a remote address there will not make the CLI fetch anything. That requires separate support for remote resolution, pinned revisions and authentication.

## What you can set without rebuilding

`--plan` (JSON), `--config` (local YAML), `--profile` (name in that YAML), `--format` (text or JSON), and optionally `--decision-policy` (YAML advisory) or `--deploy-policy` together with `--deploy-context` (deployment decision and trusted context).

<div class="pager"><a href="../quickstart/">← Quickstart</a><a href="../pipelines/">CI integration →</a></div>
