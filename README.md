<!-- SPDX-FileCopyrightText: 2026 TOSSI Foundation -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

<p align="center">
  <img src="docs/images/tossi_logo.webp" width="96" alt="TOSSI logo">
</p>

<h1 align="center">TOSSI Core NRF</h1>

<p align="center">
  The Network Repository Function of TOSSI Core, the 5G standalone core of the TOSSI Foundation.
</p>

<p align="center">
  <a href="https://tossi.org/docs/"><b>Documentation</b></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/TOSSI-Foundation/TOSSI-CORE">TOSSI Core</a>
  &nbsp;·&nbsp;
  <a href="#build-from-source">Build from source</a>
</p>

## Overview

The NRF is the registry of the core. Every network function registers its NF profile with the NRF and keeps it alive
with heartbeats. A network function that needs another one asks the NRF, which returns the matching profiles.

TOSSI Core NRF is based on the SD-Core NRF (Open Networking Foundation), which is derived from free5GC. It runs as one
of the network functions of [TOSSI Core](https://github.com/TOSSI-Foundation/TOSSI-CORE) and keeps the NF profiles in
MongoDB.

| Item | Value |
|---|---|
| Version | 3.1.3 (see `VERSION`) |
| Go module | `github.com/TOSSI-Foundation/tossi-nrf` |
| Container image | `tossi/nrf:<version>` |
| Configuration | a YAML file (`nrf -cfg <file>`) |
| Licence | Apache-2.0 |

## Features

| Feature | Description |
|---|---|
| NF management | Register, update and deregister NF profiles (Nnrf_NFManagement). |
| Heartbeats | Keeps a profile alive with heartbeats, and can expire profiles that stop sending them. |
| Subscriptions | Create, update and delete subscriptions to NF status changes. |
| Discovery | Returns the NF profiles that match a search (Nnrf_NFDiscovery). |
| Access tokens | Serves the OAuth 2.0 token endpoint `/oauth2/token`. |
| PLMN from TOSSI NMS | When a network function registers without a PLMN list, the NRF takes the PLMNs from TOSSI NMS. If it cannot get any, the registration fails. |
| Storage | Keeps NF profiles and subscriptions in MongoDB. |
| Observability | Prometheus metrics. |

## What TOSSI adds

These changes are in the git history of this repository, on top of the upstream code.

| Change | Description |
|---|---|
| LMF profiles | Keeps `lmfInfo` and the default notification subscriptions of an NF profile, so that the AMF can select an LMF and reach its LPP and NRPPa callbacks. |
| SenF profiles | Keeps `senfInfo` through registration and profile updates, and returns it in discovery results, so that a Sensing Function can be selected by its service area. |
| Instance name | Stores `nfInstanceName` from NF registrations. The AMF uses it to tell its own registration from that of a newer instance. |
| Log lines | Structured key and value log lines, a start line with version and build, a ready line with the SBI address, and a status line with the number of NF profiles by NF type. `TOSSI_STATUS_INTERVAL` sets how often it is written (default 1 minute, 0 turns it off). |
| Shared libraries | Uses [tossi-libs](https://github.com/TOSSI-Foundation/tossi-libs) for OpenAPI models, MongoDB access and logging, in place of the separate upstream libraries. |

## Interfaces

| Interface | Service or protocol | Notes |
|---|---|---|
| SBI | `nnrf-nfm`, `nnrf-disc` | Address, port and scheme in `sbi`. |
| SBI | `/oauth2/token` | Access tokens. |
| Database | MongoDB | `MongoDBUrl` and `MongoDBName`. |
| Metrics | Prometheus `/metrics` | Port 8080. |

## Configuration

The NRF is started with a configuration file:

```sh
nrf -cfg <nrf_config_file.yaml>
```

An example file is `nrfTest/nrfcfg.yaml`. The main settings are under `configuration`:

| Key | Use |
|---|---|
| `sbi` | Scheme, register and bind addresses, port and TLS files of the SBI server. |
| `serviceNameList` | The SBI services this NRF offers. |
| `MongoDBName`, `MongoDBUrl` | The MongoDB database. |
| `mongoDBStreamEnable` | Use MongoDB change streams. |
| `nfProfileExpiryEnable`, `nfKeepAliveTime` | Expiry of NF profiles without heartbeats, and the heartbeat time in seconds. |
| `webuiUri` | The TOSSI NMS address, with `http://` or `https://`. Default `http://webui:5001`. |

## Build from source

The module needs [tossi-libs](https://github.com/TOSSI-Foundation/tossi-libs) next to it, because `go.mod` replaces
`github.com/TOSSI-Foundation/Tossi-libs` with `../tossi-libs`. Go 1.26 or later is required.

```sh
git clone https://github.com/TOSSI-Foundation/tossi-libs.git
git clone https://github.com/TOSSI-Foundation/tossi-nrf.git
cd tossi-nrf

make build          # bin/nrf
make test-local     # unit tests
make help           # all targets
```

To stamp the version in the start line, pass it to the linker:

```sh
make build TOSSI_LDFLAGS="-X github.com/TOSSI-Foundation/Tossi-libs/util/logger.version=$(cat VERSION)"
```

The container image is built from the `Dockerfile`. tossi-libs is a second build context:

```sh
docker build --build-context tossilibs=../tossi-libs -t tossi/nrf:$(cat VERSION) .
```

Set `--build-arg DEBUG_TOOLS=true` to add debugging tools to the image.

## Project layout

```text
nrf.go                 entry point
management/            Nnrf_NFManagement API
discovery/             Nnrf_NFDiscovery API
accesstoken/           OAuth 2.0 token API
producer/              service logic behind the APIs
context/               NF profile handling
dbadapter/             MongoDB access
polling/               PLMN configuration from TOSSI NMS
factory/               configuration file
metrics/               Prometheus metrics
service/               start-up of the server
util/                  helpers for profiles and responses
nrfTest/, test/        example configuration and test helpers
docs/                  images and security policy
```

## License

Licensed under the Apache License, Version 2.0 (see [LICENSE](LICENSE)). This repository contains code from the
projects listed in References; their copyright notices are kept in the source files and in [NOTICE.txt](NOTICE.txt).

## References

| Project | Use in this repository | Licence |
|---|---|---|
| [SD-Core NRF](https://github.com/omec-project/nrf) (Open Networking Foundation) | Upstream project this repository is forked from | Apache-2.0 |
| [free5GC](https://www.free5gc.org/) | Original code of SD-Core NRF | Apache-2.0 |
| [tossi-libs](https://github.com/TOSSI-Foundation/tossi-libs) | OpenAPI models, MongoDB access, logging | Apache-2.0 |
| TOSSI NMS | Source of the PLMN configuration | Apache-2.0 |
| [tossi-lmf](https://github.com/TOSSI-Foundation/tossi-lmf) | Registers `lmfInfo` | Apache-2.0 |
| [tossi-senf](https://github.com/TOSSI-Foundation/tossi-senf) | Registers `senfInfo` | Apache-2.0 |
| [Gin](https://github.com/gin-gonic/gin) | HTTP server of the SBI | MIT |
| [MongoDB Go Driver](https://go.mongodb.org/mongo-driver) | NF profile storage | Apache-2.0 |
| [golang-jwt](https://github.com/golang-jwt/jwt) | Access tokens | MIT |
| [json-patch](https://github.com/evanphx/json-patch) | Profile updates | BSD-3-Clause |
| [mapstructure](https://github.com/go-viper/mapstructure) | Decoding of stored profiles | MIT |
| [google/uuid](https://github.com/google/uuid) | Identifiers | BSD-3-Clause |
| [Prometheus Go client](https://github.com/prometheus/client_golang) | Metrics | Apache-2.0 |
| [zap](https://go.uber.org/zap) | Logging | MIT |
| [urfave/cli](https://github.com/urfave/cli) | Command line | MIT |
| [go.yaml.in/yaml](https://go.yaml.in/yaml/v4) | Configuration file | Apache-2.0 |
| 3GPP TS 23.501 | System architecture for the 5G System (5GS) | Specification |
| 3GPP TS 29.510 | 5G System; Network function repository services; Stage 3 | Specification |
