.PHONY: record
# Records the calls that cost nothing to api/interactions.json, with the key in RETRO_DIFFUSION_API_KEY, see AGENTS/recording.md.
record:
	go test -run '^TestRecord$$' -count=1 -v ./pkg/retrodiffusion/
