# Roadmap

Work not yet done in this module.

- **Draw in a style of your own.** `CreateUserStyle` returns its ID, as
  `user__my_style_1a2b3c4d`, but `CreateInference` refuses it before it is
  sent, since `PromptStyle` is an enum of the styles listed. Either
  openapi-codegen learns an enum that takes values of a pattern besides, or
  the request takes any string, and a style misspelt is refused by the API.
- **Version 2 of the API.** `api/llms.txt`, the API's own documentation,
  recommends it for what is new: every generation is a task, errors have one
  shape, and a key makes a request safe to send again. Version 1 stays, with
  no plan to end it.
- **Low-poly 3D models**, asynchronous edits and assistant sessions, which
  the documentation has and the client does not.
- **Record the free calls that never were.** `ListEditTools` decodes into
  empty objects, so outside debug mode any answer with content fails.
  `make record` could list the tools and ask for the service's status at no
  cost.
- **What was only ever recorded empty:** the `plan` of an account that has
  one, and an inference's `output_images` and `output_urls`.
- **What was never recorded:** a picture answered with a link, whose
  `output_url_expires_at` and `billing` are declared from an answer read by
  hand, and a request read again that failed, is pending or is past its 24
  hours, whose outputs may lack what the one recorded has.
