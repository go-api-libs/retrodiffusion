// This file is written by hand, not by the generator.

package retrodiffusion

import (
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/MarkRosemaker/cassette"
)

// recordings is the file the calls are recorded to, from this package's directory.
const recordings = "../../api/interactions.json"

// TestRecord makes the calls that cost nothing and records them, see AGENTS/recording.md. It is run by make record,
// with the key in RETRO_DIFFUSION_API_KEY: those calls are recorded afresh, and a picture once paid for stays.
func TestRecord(t *testing.T) {
	if os.Getenv("RETRO_DIFFUSION_API_KEY") == "" {
		t.Skip("RETRO_DIFFUSION_API_KEY is not set")
	}

	forgetFree(t)

	c, err := NewClient(WithRecording, WithDebugFile(recordings))
	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()

	// the styles there are, each with the sizes it draws
	if _, err := c.ListAvailableStyles(ctx, nil); err != nil {
		t.Fatal(err)
	}

	// what the account has left, and of its daily free claim
	if _, err := c.GetBalance(ctx); err != nil {
		t.Fatal(err)
	}

	// what a wide picture by RD Core would take, which draws nothing
	if _, err := c.CreateInference(ctx, InferenceRequest{
		Prompt:      "a harbour at dawn",
		PromptStyle: "rd_core__default",
		Width:       512,
		Height:      384,
		NumImages:   1,
		CheckCost:   new(true),
	}); err != nil {
		t.Fatal(err)
	}
}

// forgetFree removes the recordings of the calls TestRecord makes, so that each is in the file once, as this run
// answered it: every call that is not a picture drawn.
func forgetFree(t *testing.T) {
	t.Helper()

	ias, err := cassette.InteractionsReadFile(recordings)
	if err != nil {
		t.Fatal(err)
	}

	kept := slices.DeleteFunc(ias, func(ia *cassette.Interaction) bool {
		return ia.Request.Method == http.MethodGet || strings.Contains(string(ia.Request.Body), `"check_cost":true`)
	})

	if err := kept.WriteFile(recordings); err != nil {
		t.Fatal(err)
	}
}
