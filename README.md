# TrueBlocks Khedra

## Overview

Khedra is TrueBlocks' service management system that provides specialized blockchain data indexing, monitoring, and serving capabilities. It operates as a collection of microservices managed through a unified CLI and REST API interface.

## Prerequisites

Before installing or running Khedra, you must have [chifra](https://github.com/TrueBlocks/trueblocks-core) (command line tools) installed and running.

```bash
git clone --depth 1 --no-single-branch --recurse-submodules --branch develop https://github.com/TrueBlocks/trueblocks-core
cd trueblocks-core
mkdir build && cd build
../scripts/go-work-sync.sh
cmake ../src
make -j 4
```

Add `./bin` to your `$PATH`.

`Khedra` will not run without `chifra` being installed and working. You'll know `chifra` is working when you can run this command without error:

```
chifra status
```

You will have to provide a valid "mainnet" RPC endpoint (preferrably locally run).

See the [chifra book](https://chifra.trueblocks.io) for more information.

## Quick Start

To configure and start khedra (assumes $PATH is updated):

```bash
khedra daemon # runs the daemon to index/monitor chains
```

> **Note:** The first time you run `khedra daemon`, before khedra is configured, it opens the browser-based setup wizard at `http://localhost:<control_port>`. Complete setup in your browser; the services start when you finish.

## Usage

### Basic Commands

```bash
# Start all enabled services (the first run opens the setup wizard)
khedra daemon

# Stop scraping chains once each has indexed its block
khedra daemon --stop-at mainnet:2269848,gnosis:16214414

# View current configuration
khedra config show

# Edit configuration
khedra config edit
```

### Service Management

Control individual services at runtime:

```bash
# Pause services
khedra pause scraper    # Pause blockchain indexing
khedra pause monitor    # Pause address monitoring
khedra pause all        # Pause all pausable services

# Resume services
khedra unpause scraper
khedra unpause monitor
khedra unpause all
```

**Pausable Services**: `scraper`, `monitor`  
**Always-On Services**: `control`, `api`, `ipfs`

### Stopping at a Block

`khedra daemon --stop-at <chain>:<block>[,<chain>:<block>...]` stops scraping each listed chain once it has indexed its block. Each round is shortened so the scraper does not pass the block; after it, the scraper skips that chain while the other chains and services keep running. Each chain may appear once and must be enabled.

### Rebuilding Chunks

With khedra stopped, `rescrape` rebuilds index chunks from the node:

```bash
khedra rescrape --chain gnosis 14019803,14061591
```

Each block names a chunk. A block inside an existing finalized chunk rebuilds that chunk in place; the new chunk and its bloom replace the old ones only if the rebuilt chunk ends at the same block. A block that no chunk contains (a gap left by removed chunks) builds the next chunk after the chunk before it, stopping where the scraper would cut it; it fails if that chunk would run into the next existing chunk. Blocks are handled in order, so a list can refill a gap one chunk at a time. If a local manifest lists a replaced chunk, its hashes are set to a placeholder until the chunk is re-published.

### REST API Control

Service management via HTTP (Control Service on port 8338 or an available value):

```bash
# Check service status
curl "http://localhost:8338/isPaused"

# Pause/unpause services
curl -X POST "http://localhost:8338/pause?name=scraper"
curl -X POST "http://localhost:8338/unpause?name=scraper"
curl -X POST "http://localhost:8338/pause?name=all"
```

### Control Service Discovery

The daemon writes a small metadata file `control.json` containing `{schema,pid,port,version,started}` under `~/.khedra/run/` (override with `KHEDRA_RUN_DIR`).

`GET /control/info` returns:

```json
{
  "ok": true,
  "metadata": {"schema":1,"pid":12345,"port":8338,"version":"vX.Y.Z","started":"2025-01-01T12:00:00Z"},
  "regenerated": false,
  "runtime": {"paused": {"scraper": false, "monitor": true}, "schema":1}
}
```

If the stored PID no longer corresponds to a running process, the file is regenerated transparently and `regenerated` is `true` in that first response.

## Configuration

Khedra uses a YAML configuration file, `~/.khedra/config.yaml`, written by the setup wizard or edited directly (`khedra config edit`).

### Environment Variables

- `TB_KHEDRA_GENERAL_<FIELD>`, `TB_KHEDRA_LOGGING_<FIELD>`, `TB_KHEDRA_CHAINS_<CHAIN>_<FIELD>`, `TB_KHEDRA_SERVICES_<SERVICE>_<FIELD>`: override a value in the configuration file (for example, `TB_KHEDRA_SERVICES_SCRAPER_ENABLED=true`)
- `TB_KHEDRA_WAIT_FOR_NODE`: a process name to wait for before the daemon starts; `TB_KHEDRA_WAIT_SECONDS` (default 30) is the delay after it appears
- `KHEDRA_EMBED`: Set to `"1"` to disable browser auto-opening during setup

### Configuration Sections

- **General**: Data directories, logging preferences
- **Chains**: RPC endpoints, indexing settings per blockchain
- **Services**: Which services to enable and their specific settings
- **Ports**: Network ports for API, control, and IPFS services

## Architecture

Khedra consists of five core services:

1. **Scraper**: Indexes blockchain transactions and builds the Unchained Index
2. **Monitor**: Tracks specific addresses and detects relevant transactions
3. **API**: Provides REST endpoints for querying indexed data
4. **IPFS**: Distributed data sharing and chunk distribution
5. **Control**: HTTP interface for service management (pause/unpause)

Services communicate through shared data structures and can be independently controlled.

## Configuration

Before using `khedra`, you may need to configure it to point at the TrueBlocks indexing data or specify custom indexing rules:

- **Config File**: By default, `khedra` may look for a configuration file at `~/.trueblocks/trueblocks-khedra.conf`.  
- **Environment Variables**:  
  - `KHEDRA_DATA_DIR`: Path to where you want `khedra` to store or read data.  
  - `KHEDRA_LOG_LEVEL`: Adjusts the verbosity of logs (`DEBUG`, `INFO`, `WARN`, `ERROR`).
  - `TB_KHEDRA_WAIT_FOR_NODE`: (Optional) Name of the node process to wait for before starting (e.g., `erigon`, `geth`). If not set, Khedra starts immediately.
  - `TB_KHEDRA_WAIT_SECONDS`: (Optional) Number of seconds to wait for node stabilization after detection (default: 30). Only used when `TB_KHEDRA_WAIT_FOR_NODE` is set.

Refer to the sample configuration file (`.conf.example`) in this repo for a template of possible settings.

## Usage

Once khedra is built and configured, you may use these commands:

### Basic Commands

```bash
# Start the daemon with all enabled services (the first run opens the setup wizard)
khedra daemon

# View or edit configuration
khedra config show
khedra config edit
```

### Service Management

Khedra provides runtime control over individual services:

```bash
# Pause a specific service (scraper or monitor)
khedra pause scraper
khedra pause monitor

# Pause all pausable services
khedra pause all

# Unpause services
khedra unpause scraper
khedra unpause monitor
khedra unpause all
```

**Note**: Only the `scraper` and `monitor` services can be paused/unpaused. The `control`, `api`, and `ipfs` services cannot be paused. The service must be enabled in configuration and currently running to be paused.

## Docker Support

As of the latest version, we've removed docker support for this tool.

## Documentation

Complete documentation is available in the [Khedra Book](./book/), including:

- **User Manual**: Installation, configuration, and usage guides
- **Technical Specification**: Architecture, APIs, and implementation details
- **Command Reference**: Complete CLI and REST API documentation

## Contributing

Khedra is part of the [TrueBlocks](https://github.com/TrueBlocks/trueblocks-core) ecosystem. Please refer to the main TrueBlocks repository for:

- Contributing guidelines
- Development setup
- Issue reporting
- Community guidelines

## License

This project uses the same license as TrueBlocks Core. See the [LICENSE](LICENSE) file for details.

---

*TrueBlocks Khedra - Blockchain indexing and monitoring for the decentralized web*
