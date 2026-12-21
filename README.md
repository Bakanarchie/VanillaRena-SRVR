# VanillaRena-SRVR

Server side of the Persona 4 Arena Recomp project, written in Go with PostgreSQL as the database.

## Run

```sh
go run ./cmd/server
```

The server listens on port `8080` by default (set `PORT` to change it).

```sh
curl http://localhost:8080/ping
# Hello, World!
```
