# platform-toolbox

A collection of CLI tools for DevOps engineers working with Azure and Azure DevOps.

---

## azure-pipeline

Check Azure DevOps pipeline run details — success, failure, in-progress — directly from your terminal.

### Installation

```bash
go build -o bin/azure-pipeline ./cmd/azure-pipeline
# Optionally move to a directory on your PATH
mv bin/azure-pipeline /usr/local/bin/azure-pipeline
```

Or use the Makefile:

```bash
make build   # produces ./bin/azure-pipeline
```

### Configuration

All commands require three values. Provide them as flags or environment variables:

| Flag | Environment Variable | Description |
|---|---|---|
| `--org` | `AZURE_DEVOPS_ORG` | Azure DevOps organisation name |
| `--project` | `AZURE_DEVOPS_PROJECT` | Project name |
| `--token` | `AZURE_DEVOPS_PAT` | Personal Access Token (needs Build: Read scope) |

**Recommended:** Export env vars in your shell profile so you don't need to pass flags every time:

```bash
export AZURE_DEVOPS_ORG=myorg
export AZURE_DEVOPS_PROJECT=myproject
export AZURE_DEVOPS_PAT=<your-PAT>
```

> **Creating a PAT:** In Azure DevOps → User Settings → Personal Access Tokens → New Token.
> Grant **Build → Read** scope at minimum.

---

### Commands

#### `list` — List all pipelines

Lists every pipeline in the project with the status and result of its most recent run.

```bash
azure-pipeline list
```

Example output:

```
 ID   Pipeline Name           Run ID   State       Result      Finished
 1    Build & Test            1042     completed   succeeded   2026-03-03 14:22
 2    Deploy to Staging       1038     completed   failed      2026-03-02 09:11
 3    Release to Production   1001     completed   succeeded   2026-03-01 16:45
```

---

#### `runs` — List recent runs for a pipeline

Shows the last N runs for a specific pipeline (default: 10).

```bash
azure-pipeline runs --pipeline-id 42
azure-pipeline runs --pipeline-id 42 --limit 5
```

---

#### `status` — Detailed status of a single run

Shows full details of one pipeline run: branch, timestamps, duration, and a direct link to open in your browser.

```bash
azure-pipeline status --pipeline-id 42 --run-id 1001
```

Example output:

```
 Build & Test — Run #1001

✔  State: completed   Result: succeeded

 Field          Value
 Pipeline ID    42
 Pipeline Name  Build & Test
 Run ID         1001
 Run Name       20260303.1
 Branch         main
 Started        2026-03-03 14:20:01
 Finished       2026-03-03 14:22:34
 Duration       2m 33s

Open in browser: https://dev.azure.com/myorg/myproject/_build/results?buildId=1001
```

---

### Global Flags

Available on all commands:

```
--org string       Azure DevOps organisation (env: AZURE_DEVOPS_ORG)
--project string   Azure DevOps project     (env: AZURE_DEVOPS_PROJECT)
--token string     Personal Access Token    (env: AZURE_DEVOPS_PAT)
```

---

### Development

```bash
make build    # Build binary to ./bin/azure-pipeline
make test     # Run tests
make tidy     # Run go mod tidy
make clean    # Remove ./bin
```

---

## Roadmap

More Azure-focused tools planned for this toolbox. Contributions welcome.
