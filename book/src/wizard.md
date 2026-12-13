# Wizard Screen Documentation

## Introduction

Khedra's configuration wizard provides a streamlined, interactive way to set up your installation. Rather than manually editing the `config.yaml` file, the wizard walks you through each configuration section with clear explanations and validation. It runs in your browser, served by khedra's control service.

### User Interface Features

- **Browser pages**: one page per step: welcome, paths, chains, index, services, logging, and summary, then the dashboard
- **Validation**: input is checked before you move on; RPC endpoints are probed as you enter them
- **Drafts**: your answers are saved as a draft as you go, so an interrupted setup resumes where it left off; the configuration file is written only when you finish

## Using the Wizard

The wizard starts on its own the first time you run the daemon, before khedra is configured:

```bash
khedra daemon
```

khedra prints the wizard's address (`http://localhost:<control port>`, the first free port from 8338 down to 8335) and opens it in your browser. Set `KHEDRA_EMBED=1` to keep it from opening the browser. The daemon's services start once you finish the wizard.

## Implementation Details

- **Pages**: `app/templates/` holds one HTML template per step (`paths.html`, `chains.html`, `index.html`, `services.html`, `logging.html`, `summary.html`, `dashboard.html`), sharing `base.html` and `progress.html`.
- **Serving and steps**: `app/control.go` serves the pages from the control service, keeps the current step in the `KHEDRA_WIZARD_STEP` cookie, and saves the configuration when you finish.
- **Drafts**: `pkg/install/draft.go` saves and loads the in-progress answers.
- **Checks**: `pkg/install/validation.go` and `pkg/install/validity.go` validate the answers; `pkg/install/rpc_probe.go` tests RPC endpoints.
