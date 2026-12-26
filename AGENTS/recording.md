# Recording

`make record` runs `TestRecord` in `pkg/retrodiffusion/record_test.go` with
the key in `RETRO_DIFFUSION_API_KEY`. It makes the calls that cost nothing
and writes them to `api/interactions.json` afresh:

| Call | What it shows |
|---|---|
| the styles listed | every style there is, with the sizes it draws |
| the balance read | the prepaid balance, and what is left of the daily free claim |
| a price asked (`check_cost`) | what a picture would take, and from what it would be paid |

A picture drawn is paid for, so `TestRecord` draws none and leaves the
recording of one in the file. To record another, draw it once with
`WithRecording`, by hand.

A style the library does not know is refused before it is sent. So a new
style is recorded in two runs: `make record` until the price is asked,
`make generate` to learn the styles listed, and `make record` again.
