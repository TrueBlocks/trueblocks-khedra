# Command-Line Interface

Khedra provides a deliberately small command-line interface (CLI): daemon startup (which runs the setup wizard the first time), configuration viewing and editing, pausing and unpausing services, and rebuilding index chunks.

## CLI Architecture

The CLI is built using the `urfave/cli` library. Beyond the commands listed below there is only a hidden `version` command (the same as `--version`). There are no status, metrics, or restart commands; the Control Service API below reports status and restarts services.

### Design Principles

1. **Simplicity**: Minimal command set focused on essential operations
2. **Clarity**: Each command has a clear, single purpose
3. **REST API Integration**: Service control via HTTP API for automation
4. **Self-Documenting**: Built-in help for all commands

## Command Overview

Khedra implements these core commands (current implementation):

### Essential Commands

#### `khedra daemon`
Start Khedra daemon with all configured services.

```bash
khedra daemon
khedra daemon --stop-at mainnet:2269848,gnosis:16214414
```

The first time you run it, before khedra is configured, the daemon starts the browser-based setup wizard (see [Installation Wizard](wizard.md)) and starts the other services once the wizard finishes. It configures:
- General settings (data directories, logging)
- Chain configurations (RPC endpoints, indexing preferences)
- Service settings (which services to enable)
- Service ports (API, control, IPFS services)

**Options**:
- `--stop-at <chain>:<block>[,<chain>:<block>...]`: stop scraping each listed chain once it has indexed its block. Each round is shortened so the scraper does not pass the block; after it, the scraper skips that chain. The other chains and services keep running. Each chain may appear once and must be enabled.

Starts enabled services in a simple order: Control first, then the remaining enabled services in whatever order the configuration map iteration yields (not guaranteed / currently unordered). Services:
- **Scraper** (pausable)
- **Monitor** (pausable, disabled by default; functionality limited)
- **API** (if enabled)
- **IPFS** (if enabled)
- **Control** (always started)

The daemon runs until interrupted (Ctrl+C) or receives a termination signal.

#### `khedra config`
Manage Khedra configuration.

```bash
# Display current configuration
khedra config show

# Edit configuration in default editor
khedra config edit
```

Configuration management:
- `show`: Display current configuration in readable format
- `edit`: Open configuration file in system editor (respects `$EDITOR` environment variable)

#### `khedra pause <service>`
Pause running services.

```bash
# Pause specific services
khedra pause scraper
khedra pause monitor

# Pause all pausable services
khedra pause all
```

**Supported Services**:
- `scraper`: Blockchain indexing service
- `monitor`: Address monitoring service
- `all`: All pausable services

**Non-Pausable Services**: `control`, `api`, `ipfs`.

#### `khedra unpause <service>`
Resume paused services.

```bash
# Resume specific services
khedra unpause scraper
khedra unpause monitor  

# Resume all paused services
khedra unpause all
```

Same service support as pause command. A service must be paused to unpause it. Only `scraper` and `monitor` are recognized plus the alias `all`.

#### `khedra rescrape <block,block,...>`
Rebuild index chunks from the node. Khedra must be stopped; the command fails if the daemon is running.

```bash
khedra rescrape --chain gnosis 14019803,14061591,14107550,14155364
```

Each block, in a comma separated list with no spaces, names a chunk:
- A block inside an existing finalized chunk rebuilds that chunk in a temporary folder. The new chunk and its bloom replace the old ones only if the rebuilt chunk ends at the same block; otherwise that chunk fails and is left alone.
- A block that no chunk contains (a gap left by removed chunks) builds the next chunk after the chunk before it, stopping where the scraper would cut it. It fails if that chunk would run into the next existing chunk.

Blocks are handled in order, so one list can refill a gap a chunk at a time. Blocks past the last finalized block, and block 0, are refused. If a local manifest lists a replaced chunk, its hashes are set to a placeholder until the chunk is re-published.

**Options**:
- `--chain <name>`: the chain whose chunks to rebuild (default `mainnet`); it must be enabled.

### Control Service API

Status, pause, unpause, and restart operations are available via a minimal HTTP interface on the Control Service (first available of ports 8338, 8337, 8336, 8335). Every endpoint accepts any HTTP method; the examples use GET.

#### Status Queries
```bash
# Check all service status
curl "http://localhost:8338/isPaused"

# Check specific service
curl "http://localhost:8338/isPaused?name=scraper"
curl "http://localhost:8338/isPaused?name=monitor"

# /status is the same as /isPaused
curl "http://localhost:8338/status"
```

#### Pause Operations (implemented as HTTP GET)
```bash
# Pause specific service
curl "http://localhost:8338/pause?name=scraper"
curl "http://localhost:8338/pause?name=monitor"

# Pause all pausable services
curl "http://localhost:8338/pause?name=all"
curl "http://localhost:8338/pause"    # alternative
```

#### Unpause Operations (implemented as HTTP GET)
```bash
# Unpause specific service
curl "http://localhost:8338/unpause?name=scraper"
curl "http://localhost:8338/unpause?name=monitor"

# Unpause all services
curl "http://localhost:8338/unpause?name=all"
curl "http://localhost:8338/unpause"   # alternative
```

#### Restart Operations
```bash
# Restart a specific service
curl "http://localhost:8338/restart?name=scraper"

# Restart all services (the default)
curl "http://localhost:8338/restart?name=all"
```

#### API Responses

Status queries return simple JSON arrays like:
```json
[
  {"name": "scraper", "status": "running"},
  {"name": "monitor", "status": "paused"}, 
  {"name": "control", "status": "not pausable"},
  {"name": "ipfs", "status": "not pausable"}
]
```

Control operations return result arrays. Example:
```json
[
  {"name": "scraper", "status": "paused"}
]
```

#### Error Handling

Invalid service names return an error JSON body with 400.
```json
{"error": "service 'invalid' not found or is not pausable"}
```

## Usage Examples

### Complete Startup Workflow

```bash
# Start the daemon; the first time, it opens the setup wizard in your browser
khedra daemon
```

### Service Management During Operation

```bash
# Check what's running
curl "http://localhost:8338/isPaused"

# Pause indexing temporarily  
khedra pause scraper

# Resume when ready
khedra unpause scraper

# Pause everything for maintenance
khedra pause all

# Resume normal operations
khedra unpause all
```

### Configuration Management

```bash
# View current settings
khedra config show

# Modify configuration
khedra config edit

# Restart daemon to apply changes
# (stop with Ctrl+C, then restart)
khedra daemon
```

## Environment Variables (current)

- `TB_KHEDRA_WAIT_FOR_NODE` (optional): process name to block on before starting
- `TB_KHEDRA_WAIT_SECONDS` (default 30 if waiting): post-detect delay
- `TB_KHEDRA_LOGGING_LEVEL`: one of `debug|info|warn|error`
- `KHEDRA_EMBED`: set to `1` to keep the first-run wizard from opening a browser
- `EDITOR`: used by `khedra config edit`

## Error Handling

### Common Issues

**Service not found**: Ensure service name is correct (`scraper`, `monitor`, or `all`)

**Control service unavailable**: Verify daemon is running and control service is enabled

**Permission denied**: Ensure proper file permissions for configuration and data directories

**Port conflicts**: Control service scans 8338 → 8335 and uses the first open port

### Debugging

Enable debug logging:
```bash
TB_KHEDRA_LOGGING_LEVEL=debug khedra daemon
```

Check service status:
```bash
curl "http://localhost:8338/isPaused"
```

View configuration:
```bash
khedra config show
```
