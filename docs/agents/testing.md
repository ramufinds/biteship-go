# Tests and fixtures

How endpoint methods are tested here: the shared helpers, where the fixtures come from, and the one test that checks the layout of the source itself.

## Helpers

- Endpoint methods are tested against an `httptest.Server`: assert method, path, headers and body sent, and decode both a success fixture and an `*Error` fixture. `newTestClient`, `fixture` and `wantError` in `biteship_test.go` do the plumbing.
- `newTestClient` takes one `exchange`: the request the client should send (method, path, raw query, JSON body) and the status and body the fake Biteship answers with. It also checks `Authorization`, and that `Content-Type` is there exactly when a body is.
- A method that takes a path id gets a row in `TestEmptyIDIsRejected`.
- No test talks to the real Biteship API.

## Fixtures

- Fixtures copy the JSON examples from the Biteship docs into `testdata/<resource>_<action>.json` (`_request` for a body the client should send). Change them only where the docs' example isn't valid JSON (comments, missing or trailing commas, `{...}` placeholders), and keep their typos. Where the docs show no error body, build one from their error table.
- A request test builds the Go struct and compares what the client sends with the docs' own request example, so a wrong tag or a missing `omitempty` shows up as a diff against Biteship's words, not ours.
- A fixture taken from Biteship's Postman collection instead of a docs page is named `postman_<resource>_<action>.json`, and its test is `Test<Method>FromPostman`. They exist for what the docs pages don't show (see `biteship-api.md`, "Where the docs are thin"). `draft_orders_delete.json` predates the prefix and is from the collection too.
- When the docs or the collection change, compare the library against the collection again: for each request, check method and path, decode every example body into the matching type, and list the JSON keys no field covers. The last run (December 2026) left only the camelCase COD keys, which `CashOnDelivery.UnmarshalJSON` handles.
- Placeholders the docs use for values (`<<FILE_URL>>`) stay as they are.
- `TestFixturesAreValidJSON` fails on a fixture that doesn't parse.

## CI

- `.github/workflows/ci.yml` runs `go vet ./...` and `go test ./... -race` on Go 1.22 (the minimum in `go.mod`) and on the current release, for every pull request and every push to `master`. `gofmt -l .` runs on the current release only, since its output can shift between releases.
- Raising the minimum Go version means changing `go.mod` and the matrix in that file together.
- `.gitattributes` keeps LF in every working copy, so the gofmt check gives the same answer on Windows as in CI.

## Layout test

- `layout_test.go` parses the package's own source and checks the CRUD sections of every resource file. The rule it enforces is in `endpoints.md`.
