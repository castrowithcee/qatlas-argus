# Qatlas Argus

[![Tests](https://img.shields.io/github/actions/workflow/status/castrowithcee/qatlas-argus/final-check.yml?branch=main&label=tests)](https://github.com/castrowithcee/qatlas-argus/actions/workflows/final-check.yml)
[![Release](https://img.shields.io/github/v/release/castrowithcee/qatlas-argus?label=release)](https://github.com/castrowithcee/qatlas-argus/releases/latest)
[![License](https://img.shields.io/github/license/castrowithcee/qatlas-argus)](LICENSE)

Qatlas Argus makes your codebases and their tests visible. It shows the state of your projects in one place and
runs their tests without overloading your machine. You use it in the terminal interface, your coding agents use
the same data on the command line.

- **Projects:** all your repositories in one overview.
- **Code:** where files and functions grow too large, checked against limits you set.
- **Tests:** what is running, waiting or failed, with logs and history. Tests that start at the same time share
  the machine through a queue.
- **Hosts:** run tests on another machine and follow them from yours.

Argus starts the `just` or `make` recipes a project already has. It adds nothing to your projects, and they stay
testable without it.

## Installation

Argus runs on Linux, macOS and Windows, on x86-64 and ARM64. It installs for your user only and needs no
administrator rights.

**Linux, macOS and WSL**

```sh
curl -fsSL https://github.com/castrowithcee/qatlas-argus/releases/latest/download/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://github.com/castrowithcee/qatlas-argus/releases/latest/download/install.ps1 | iex
```

The installer checks the signature and the checksum of the release before it installs anything. For that it needs
`ssh-keygen`, which is part of OpenSSH. If you prefer to read the script first, or want a specific version, see the
[releases](https://github.com/castrowithcee/qatlas-argus/releases).

Update to the latest version at any time:

```sh
qargus update
```

## First steps

```sh
qargus project add path/to/project   # add a project
qargus                               # open the terminal interface
qargus --help                        # all commands
```

## License

[AGPL-3.0](LICENSE)
