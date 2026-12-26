To install the library, use the following command:

```shell
go get github.com/go-api-libs/retrodiffusion/pkg/retrodiffusion
```

The client reads your API key from `RETRO_DIFFUSION_API_KEY`, or takes it with `retrodiffusion.WithAPIKey`.

### Example: Draw a Picture

```go
package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/go-api-libs/retrodiffusion/pkg/retrodiffusion"
)

func main() {
	c, err := retrodiffusion.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	req := retrodiffusion.InferenceRequest{
		Prompt:      "a harbour at dawn", // the subject alone, never "pixel art"
		PromptStyle: "rd_fast__default",
		Width:       128,
		Height:      128,
		NumImages:   1,
	}

	price := req
	price.CheckCost = new(true)

	cost, err := c.CreateInference(ctx, price)
	if err != nil {
		panic(err)
	}

	fmt.Println("It costs", cost.BalanceCost, "dollars.")

	rsp, err := c.CreateInference(ctx, req)
	if err != nil {
		panic(err)
	}

	for i, img := range rsp.Base64Images {
		png, err := base64.StdEncoding.DecodeString(img)
		if err != nil {
			panic(err)
		}

		if err := os.WriteFile(fmt.Sprintf("harbour-%d.png", i), png, 0o644); err != nil {
			panic(err)
		}
	}
}
```

### Example: Fetch a Large Picture

A large result comes as links in `OutputURLs`, with `Base64Images` empty, so read `Base64Images` first and
`OutputURLs` then. A link is good until `OutputURLExpiresAt`, 15 minutes on. Until `OutputsRetainedUntil`, 24 hours
on, `GetInferenceRequest` reads the request again, with a fresh link to each of its outputs:

```go
kept, err := c.GetInferenceRequest(ctx, rsp.RequestID)
if err != nil {
	panic(err)
}

for _, out := range kept.Outputs {
	fmt.Println(out.MediaType, "at", out.URL.String(), "until", out.URLExpiresAt)
}
```
