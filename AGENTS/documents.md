# The API's own documents

`make docs` downloads what Retro Diffusion writes for those who call its API
into `api/`, and they are committed, so that they are read here and a diff
shows what changed upstream:

| File | What it is |
|---|---|
| `api/llms.txt` | the API's notes for agents: every endpoint in brief |
| `api/docs/*.md` | its guides: the whole reference (`README.md`), low-poly 3D models, edit tools, the pixel fixer, assistant sessions, moving to version 2 |
| `api/docs/website.llms.txt` | the website's notes for agents: what the product is, with its prices |
| `api/upstream.json` | the API's own specification, of version 2 |

Nothing is generated from them. `api/upstream.json` is evidence where no
call is recorded: an operation declared from it says so in its schema's
description, and a recording, once there is one, is right where they differ.
A new document upstream is added to `documents` in `cmd/docs/main.go`.
