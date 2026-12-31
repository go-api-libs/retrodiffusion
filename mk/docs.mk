.PHONY: docs
# Downloads Retro Diffusion's own documentation into api/: the notes for agents, its guides and its specification.
docs:
	go run ./cmd/docs
