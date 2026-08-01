# firefly-mcp

MCP (Model Context Protocol) server for [Firefly III](https://firefly-iii.org) written in Go. It exposes Firefly III accounts, transactions, budgets, categories, bills, piggy banks and tags as MCP tools so LLM clients like Claude Desktop or opencode can read and manage your personal finances.

Built with [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go) against the Firefly III REST API (`/api/v1`).

## Tools

### System & insights

| Tool | Description |
|---|---|
| `get_current_user` | Returns the currently authenticated Firefly III user. |
| `get_system_info` | Returns system and version information. |
| `get_basic_summary` | Basic sums of the user's data (net worth, balance, spent, earned) for a date range. |
| `get_expense_insights` | Total amount spent between two dates. |
| `get_income_insights` | Total amount earned between two dates. |

### Accounts

| Tool | Description |
|---|---|
| `list_accounts` | Lists all accounts, optionally filtered by type. |
| `get_account` | Returns one account by id. |
| `create_account` | Creates a new account (asset, expense, revenue, cash, liability). |
| `update_account` | Updates an account (only provided fields change). |
| `delete_account` | Permanently deletes an account. |
| `search_accounts` | Searches for accounts by a query term. |

### Transactions

| Tool | Description |
|---|---|
| `list_transactions` | Lists transactions, optionally filtered by date range and type. |
| `get_transaction` | Returns one transaction by id. |
| `create_transaction` | Creates a withdrawal, deposit or transfer. Expense/revenue accounts are auto-created from the name. |
| `update_transaction` | Updates a transaction (only provided fields change). |
| `delete_transaction` | Deletes a transaction. |
| `search_transactions` | Searches through the user's transactions. |

### Budgets, categories, bills, piggy banks, tags

| Tool | Description |
|---|---|
| `list_budgets` / `get_budget` / `create_budget` | Manage budgets. |
| `list_budget_limits` | Lists budget limits for a date range (optionally per budget). |
| `list_categories` / `get_category` / `create_category` | Manage categories. |
| `list_bills` / `get_bill` / `create_bill` | Manage bills (subscriptions). |
| `list_piggy_banks` / `get_piggy_bank` / `create_piggy_bank` | Manage piggy banks. |
| `list_tags` / `create_tag` | Manage tags. |

All list tools return the JSON:API envelope (`data`, `meta` with pagination, `links`).

## Configuration

Configuration comes from environment variables, a `.env` file, and CLI flags. Priority is **flag > environment variable > default**.

| Variable | Required | Default | Description |
|---|---|---|---|
| `FIREFLY_URL` | yes | — | Base URL of the Firefly III instance, e.g. `https://firefly.example.com`. |
| `FIREFLY_TOKEN` | yes | — | Firefly III personal access token used with `Authorization: Bearer`. |
| `FIREFLY_BASE_PATH` | no | `/api/v1` | Base path of the Firefly III REST API. |
| `FIREFLY_TRANSPORT` | no | `stdio` | MCP transport: `stdio` or `http`. |
| `FIREFLY_HTTP_ADDR` | no | `:8443` | HTTP listen address (`http` transport only). |
| `FIREFLY_HTTP_PATH` | no | `/mcp` | HTTP endpoint path (`http` transport only). |

Create a personal access token in Firefly III: **Options → Profile → OAuth → Personal Access Tokens**. The token needs read/write permissions for the resources you plan to use (`accounts`, `transactions`, `budgets`, `categories`, `bills`, `piggy_banks`, `tags`).

### Using a `.env` file

Copy `.env.example` to `.env` and fill in your values. The server loads it automatically (path configurable with `-env`):

```sh
cp .env.example .env
# edit .env with your FIREFLY_URL and FIREFLY_TOKEN
./bin/firefly-mcp
```

Note: when launched by an MCP host (e.g. Claude Desktop), the working directory may differ, so point `-env` at the absolute path of your file, or set the environment variables directly in the host configuration.

## Usage

### Build

```sh
go build -o bin/firefly-mcp ./cmd/firefly-mcp
```

### Transports

- **stdio** (default): used when the host launches the binary.

  ```sh
  FIREFLY_URL=https://firefly.example.com FIREFLY_TOKEN=your-token ./bin/firefly-mcp
  ```

- **HTTP** (streamable HTTP). The port is configurable via the `FIREFLY_HTTP_ADDR` env var or the `-addr` flag:

  ```sh
  FIREFLY_HTTP_ADDR=:9000 ./bin/firefly-mcp -transport http
  # equivalent:
  ./bin/firefly-mcp -transport http -addr :9000
  ```

### Registering with a client

Example for Claude Desktop (`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "firefly": {
      "command": "/absolute/path/to/bin/firefly-mcp",
      "args": [],
      "env": {
        "FIREFLY_URL": "https://firefly.example.com",
        "FIREFLY_TOKEN": "your-token"
      }
    }
  }
}
```

For an HTTP client, use `"url": "http://localhost:8443/mcp"` instead of `command`.

## Docker

### Use the published image (GHCR)

Pull the prebuilt multi-arch (amd64 + arm64) image and run it:

```sh
docker pull ghcr.io/kuuhakudev/firefly-mcp:latest
```

or use the compose file, which reads your `.env` and runs it hardened (non-root, read-only filesystem, no capabilities):

```sh
cp .env.example .env   # fill in FIREFLY_URL and FIREFLY_TOKEN
docker compose up -d
```

The MCP HTTP endpoint is then available at `http://localhost:8443/mcp`. The host port is configurable:

```sh
FIREFLY_MCP_PORT=9000 docker compose up -d
```

### Build the image locally

```sh
cp .env.example .env   # fill in FIREFLY_URL and FIREFLY_TOKEN
docker compose -f docker-compose-build.yml up --build -d
```

This builds `firefly-mcp:latest` (multi-stage) and runs it as an HTTP MCP server on `http://localhost:8443/mcp`. The container runs non-root with a read-only filesystem, all Linux capabilities dropped and `no-new-privileges`.

### Runtime image alternatives

The build uses an `ARG RUNTIME_IMAGE` so you can swap the runtime base image:

| Image | Size | Notes |
|---|---|---|
| `gcr.io/distroless/static-debian12:nonroot` (default) | ~11 MB | No shell/package manager, non-root, CA certs included. Most secure, recommended. |
| `scratch` | ~9 MB | Empty base image; CA certs are copied from the build stage. No shell to debug with. |
| `alpine:3.20` | ~17 MB | Adds a shell and `apk`, easier to debug (`apk add curl`). Slightly larger attack surface. |

```sh
# example: alpine runtime
docker build --build-arg RUNTIME_IMAGE=alpine:3.20 -t firefly-mcp:alpine .
```

Notes:
- The runtime image has no shell, so the container does not define a `HEALTHCHECK` for the distroless/scratch variants. To add one, use the `alpine` runtime image and a `wget`/`curl` healthcheck.
- The server listens on `:8443` by default (`FIREFLY_HTTP_ADDR`); remember the host port mapping in Compose must match.

## Development

```sh
go test ./...
go vet ./...
```
