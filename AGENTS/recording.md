# Recording

`make record` runs `TestRecord` in `pkg/retrodiffusion/record_test.go` with
the key in `RETRO_DIFFUSION_API_KEY`. It makes the calls that cost nothing
and writes them to `api/interactions.json` afresh:

| Call | What it shows |
|---|---|
| the styles listed | every style there is, with the sizes it draws |
| the balance read | the prepaid balance, and what is left of the daily free claim |
| a price asked (`check_cost`) | what a picture would take, and from what it would be paid |
| a tool's price asked (`EstimateEditToolCost`) | what painting inside a mask would take, and from what it would be paid |
| a request read again (`GetInferenceRequest`) | what is kept of a generation for 24 hours, with a fresh link to each output |
| low-poly prices read (`GetLowPolyPricing`) | what a 3D model takes by size and style, the limits, and what a model exports as |
| a size and three prices asked (`SuggestLowPolySize`, `EstimateLowPolyCost`) | the size a prompt asks for, and what a model would take in a standard style, in a Lite one and at a size named |
| the account's models listed, older than none (`ListLowPolyModels`) | that there is a list: it is asked for what is older than a model there is not, so nothing of the account's is in it |
| a model and a job there are not (`GetLowPolyModel`, `GetLowPolyJob`) | the error each is answered with |

The request read again is one of the key's own account, not a day old, so
`RETRO_DIFFUSION_REQUEST_ID` names it. Where that is not set, the call is not
made and its recording stays as it is.

Its answer holds what is the account's, and this repository is public. So
the client asks for a made-up request, and the test's transport, `scrubbed`,
reads the real one and answers without what must not be kept, before the
client records anything. Every run writes the same values:

| What | Recorded as |
|---|---|
| the request's id, in the path and the body | `01234567-89ab-4cde-8f01-23456789abcd` |
| `prompt` | `a harbour at dawn` |
| `token_prefix` | asterisks |
| `token_id` | `0` |
| every link | `https://example.com/output.png` |
| the response's headers | the content type alone |

`TestScrub` checks this without the network. A member of the answer that
names the account and is not in the table is added to `scrubValue` before
the call is made again.

A picture drawn is paid for, so `TestRecord` draws none and leaves the
recording of one in the file. To record another, draw it once with
`WithRecording`, by hand.

No recording holds a picture answered with a link. `output_url_expires_at`
and `billing` of `Inference` are declared in `api/openapi.json` from one such
answer, which `TestCreateInference_Link` decodes.

An answer the library cannot decode yet fails the run that first records it:
`make generate` learns it, and `make record` again passes.

A style the library does not know is refused before it is sent. So a new
style is recorded in two runs: `make record` until the price is asked,
`make generate` to learn the styles listed, and `make record` again.
