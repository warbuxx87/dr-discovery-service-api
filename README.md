# Discovery Service API

> Go client library and Swagger spec for the Data Relay Discovery Service.

<p>
<img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
<img src="https://img.shields.io/badge/Swagger-85EA2D?style=flat-square&logo=swagger&logoColor=black" alt="Swagger" />
</p>

A shared Go package with the typed client and API contract for the [discovery service](https://github.com/warbuxx87/dr-discovery-service). Relays use it to register, and oracles use it to look relays up.

## Where it fits

Part of Alkemi's distributed market-data platform: a set of Go microservices that collect completed trades from exchange containers, relay them to oracles and a VWAP price index, and settle results on-chain.

```mermaid
flowchart LR
	EX[Exchange containers] -->|completed trades| DR[Data Relay Service]
	SB[Switchboard Service] -. whitelist + service keys .-> DR
	SB -. service keys .-> PI
	DS[Discovery Service] -. relay registry .-> OR
	DR -->|REST / WebSocket| PI[Price Index Service<br/>VWAP]
	DR -->|REST / WebSocket| OR[Oracles / Book-keeper nodes]
	OR -->|settlement votes| SC[(Settlement contract)]
	ADM[Switchboard Dashboard] --> SB
```

## How it works

- `dr-discovery-service-api.go` holds the request and response types and client functions.
- The documented API lives in `docs/swagger` and is published to Confluence through CI.

## Stack

Go, Swagger

## Running locally

```bash
go get <module>   # import as a library
```

## Credits

Built at Alkemi by Raynaldo Rivera and me (2019–2020).

---
<sub>Part of <a href="https://github.com/warbuxx87">Ryan Breen's</a> work · <a href="https://www.linkedin.com/in/breen-ryan/">LinkedIn</a></sub>
