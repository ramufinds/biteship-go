# Webhooks

What Biteship sends to a webhook URL, and the small amount of help the library gives a handler. Everything here is in `webhook.go`.

## What the library has

- Payload types, one per event: `WebhookOrderStatus`, `WebhookOrderPrice`, `WebhookOrderWaybillID`, plus `WebhookPayload` to read `event` first.
- `ValidateWebhook(r, headerName, secret)` and `WebhookMiddleware(headerName, secret)`: the header check below.
- `WebhookHeaderDeliveryID` and `WebhookHeaderDeliveryAttempt`: the names of the two delivery headers.
- It does not read the body, route events or answer the request. That stays with the caller.

## How Biteship authenticates a call

- There is no signature over the body. On a webhook in the dashboard you can set a "signature key" and a "secret", and Biteship sends the secret, as is, in a header named after the key.
- So the check is a comparison of one header, in constant time. It proves who is calling and nothing about the payload.
- An empty header name or secret makes `ValidateWebhook` fail for every request. Never let an unset value turn into "everything passes".
- The middleware answers 401 with no body.
- `WebhookMiddleware` lets a request with an empty (or whitespace-only) body through without checking the header. That is the installation request below: the docs say it carries the secret, a production integration saw it arrive unsigned, and refusing it means the webhook can never be saved. Keep the exemption tied to the body being empty, never to a flag or a header. `ValidateWebhook` itself stays a pure header check.
- The middleware peeks at the body through a buffered reader and puts it back, so the handler still reads the whole payload.

## Behaviour a handler has to live with

- When a webhook is saved, Biteship POSTs an empty body (not even `{}`) to the URL and only saves it on a 2xx. That request carries neither delivery header and is never retried. Don't rely on it carrying the secret header (see above).
- Biteship disables a webhook that keeps answering non-2xx, so a handler that received a delivery fine but failed to apply it is usually better off answering 2xx and logging.
- A delivery counts as failed unless it gets a 2xx within 45 seconds.
- Retries are off by default (1 to 3 can be switched on per webhook). A retry repeats the body and `X-Biteship-Delivery-Id`.
- The `order.price` payload really spells its key `shippment_fee`.
