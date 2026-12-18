# TSX web probe

Proves H3/H4/H5 on the web target: TSX components render, `tsx.RegisterFunctions`
calls Go (in WebAssembly), and TSX can use `fetch`, `EventSource` and `WebSocket`.

```sh
CGO_ENABLED=0 go tool nsgo build -target web   # 35 s, 89.5 MB site
python3 -m http.server 8765 --directory dist/Probe-0.1.0-web
chromium --headless=new --virtual-time-budget=9000 --dump-dom http://127.0.0.1:8765/
```

Observed output in the DOM (`data-testid="out"`):

```
greet=hi web
fetch=hello
WebSocket=function
EventSource=function
EventSource-ctor=ok
WebSocket-ctor=ok
```

The web build has no TLS certificate pinning: the browser checks the host
certificate through its own trust store. Native Go clients pin the leaf
fingerprint (see `client/client.go`). This module is a probe, not part of
`flocafe-nsgo/lan`.
