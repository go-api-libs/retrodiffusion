- **Prices first**: a request with `CheckCost` says what a picture would take, and draws nothing.
- **Known styles**: a request naming a style the library does not know is refused before it is sent. That holds for a
  style of your own too, which the library can create, change and delete but not draw in yet.
- **Asynchronous requests**: a request with `Async` is answered with a `TaskID`, which `GetInferenceJob` asks for.
- **Large results**: a picture too large to answer with comes as a link in `OutputURLs`, good for 15 minutes, and
  `GetInferenceRequest` reads a request again for 24 hours, with a fresh link to each of its outputs.
- **Low-poly 3D models**: `GenerateLowPolyModel` starts a job that builds one, `GetLowPolyJob` asks for it, and
  `ExportLowPolyModel` gives the model as a `.glb` or another file. `EstimateLowPolyCost` says what a job would take.
- **Errors**: a `*retrodiffusion.Error` holds what the API says went wrong, in each of the shapes it says it in.
- **A fake for tests**: package `retrodiffusiontest` starts a server that answers as your test says, and a client that
  calls it.
- **Debug mode**: with `retrodiffusion.WithDebugFile`, a response the client cannot decode is decoded as far as possible
  and added to that file, for the specification to learn from. Its credentials are masked; a prompt or a signed link
  is written as it came.
