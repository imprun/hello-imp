# hello-imp

Your first imps — minimal sample apps for the [imprun](https://imprun.dev) platform, one per runtime. Each directory is a self-contained windforce-core app: register it as a git source with the matching `subpath`, deploy, and run.

| Directory | Runtime | App key |
| --- | --- | --- |
| `typescript/` | TypeScript (bun) | `hello_ts` |
| `python/` | Python | `hello_python` |
| `go/` | Go | `hello_go` |

Every app exposes one action, `echo`: it echoes the input back, and keeps a run counter in per-action state (`ctx.state`) — so a successful run also proves the SDK callback path end to end.

```jsonc
// input
{ "message": "hello" }
// output
{ "ok": true, "runtime": "python", "input": { "message": "hello" }, "runs": 3 }
```

## Run one

1. Create the app from a git source pointing at this repo with `subpath` set to the runtime directory.
2. Deploy, then run the `echo` action:

```text
POST /execution/v1/workspaces/{ws}/runs
{ "app": "hello_python", "action": "echo", "input": { "message": "hello" } }
```

The Go app needs a cell image with the Go toolchain (`ghcr.io/imprun/windforce-core-go`); TypeScript and Python run on the default image.
