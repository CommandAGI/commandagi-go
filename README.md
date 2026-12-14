# CommandAGI Go SDK

Go client for [CommandAGI](https://commandagi.com) — launch cloud computers and 3D robot simulations
and control them, or bring your own robot online.

> 🚧 **Early.** The HTTP control surface (launch / attach / stop, register-robot) is implemented; the
> realtime stream/control path (`Observe` / `Act` / `Bridge.Run` over the WebSocket) is **TODO** —
> the protocol is documented inline. For the full experience today use the
> [Python](https://github.com/CommandAGI/commandagi-sdk-python) or
> [Node](https://github.com/CommandAGI/commandagi-sdk-typescript) SDK, or the
> [HTTP + WebSocket API](https://commandagi.com/docs/robots) directly.

```bash
go get github.com/commandAGI/commandagi-go
```

```go
cagi := commandagi.New("")              // reads COMMANDAGI_API_KEY
world, err := cagi.Launch("simulation/warehouse")
if err != nil { log.Fatal(err) }
defer world.Close()
// obs, _ := world.Observe()            // TODO (WebSocket)
```

Auth: create an API key with an `operator` scope (dashboard → API keys). Set `COMMANDAGI_API_KEY`
(and optionally `COMMANDAGI_BASE_URL`).

Docs: https://commandagi.com/docs/robots
