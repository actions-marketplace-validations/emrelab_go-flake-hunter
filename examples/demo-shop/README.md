# Demo Shop

A Go HTTP shop with 13 packages and 49 tests for trying go-flake-hunter across
multiple packages and connected workflows. It includes catalog, inventory,
cart, coupons, tax, shipping, payment and order quoting.
It intentionally contains unreliable tests; do not use it as an example of
correct test isolation. It has no external dependencies.

## Try the TUI

From the go-flake-hunter repository root:

```sh
make build
cd examples/demo-shop
../../go-flake-hunter tui ./... --budget 1000 --timeout 3m
```

Choose **Start a scan**, then open **Findings**. Select a finding and press
Enter for details, `r` to replay it, or `g` to preview a regression test. The
preview does not write a test; `w` opens a separate confirmation. Environment
replay prompts for a value; use `remote` for `DEMO_SHIPPING_REGION`.

For a non-interactive run, from this directory:

```sh
../../go-flake-hunter hunt ./... --budget 1000 --timeout 3m --jobs 4
```

A normal scan should find three deliberately planted problems:

| Package | Expected class | What happens |
|---|---|---|
| `internal/checkout` | order | A promotion test leaves shared state behind and changes another test's total. |
| `internal/config` | env | A test assumes `DEMO_SHIPPING_REGION` is not `remote`. |
| `internal/session` | repeat | A test assumes a process-wide counter is reset between runs. |

The other packages and the HTTP handler tests are clean controls. A scan also
reports that the server package uses the network because its `main` function
calls `ListenAndServe`; its handler tests use `httptest` and do not open a port.
Actual findings depend on scan budget and environment. Start with
`DEMO_SHIPPING_REGION` unset so the environment-dependent test passes initially.
Scans create `.go-flake-hunter` directories under the demo's packages. Generating
regression tests writes additional Go files only after confirmation.

## Run the service

From this directory, in a separate terminal:

```sh
go run ./cmd/shop
```

Then try:

```sh
curl http://localhost:8080/health
curl http://localhost:8080/products
curl 'http://localhost:8080/checkout?product=coffee&quantity=2'
curl 'http://localhost:8080/quote?product=coffee&quantity=2&coupon=WELCOME10'
```

Stop the server with Ctrl+C. It listens only on the local machine. `go test ./...`
usually passes in the default environment and test order; the planted failures
are exposed by repeated runs, alternative ordering or a changed environment.
