# Error codes

How Biteship's numeric error codes map to constants in `error.go`, and what the `Error` type carries beyond the code.

## Constants

- Error codes are `ErrorCode` constants named `ErrCode<Resource><What>`, in `error.go` under a comment naming the endpoint. One constant per number: the quota and plan codes that every API shares are `ErrCodePlan<What>`, never repeated per resource (two names for one value can't sit in the same `switch`).
- The number says where a code belongs: the first 3 digits are the HTTP status, the next 2 the resource (`00` none in particular, `01` rates, `02` orders, `03` trackings, `09` payments, `11` draft orders), the last 3 the error.
- Resource `00` has two groups, and neither takes a resource in its name:
  - Plan and quota, `ErrCodePlan<What>`: `42200000` to `42200003` and `40200000`. The same `42200000` answers Rates, Tracking, Maps and Orders when the month's quota is gone.
  - No resource in particular, `ErrCode<What>`: `40000000` invalid request, `40400000` not found, `42900000` rate limited, `50300000` temporarily unavailable. The docs only list them on the Shipping Label pages, but Biteship's Postman collection uses `40400000` for a missing draft order as well.
- Before adding a constant, search `error.go` for the number. If it's there under another resource's name, it's a shared code: rename it to the shared form instead of adding a second name.

## The Error type

- `Details` stays `json.RawMessage`: its shape depends on the code (the order that already uses a reference id, the list of invalid fields).
- `Amount`, `FeatureKey` and `RequiredTier` are top-level keys of the body, next to `error`, not under `details`. They only come with the plan codes.
- A non-JSON error body (a gateway's HTML page) still becomes an `*Error`, with the HTTP status text as its message and code 0.
