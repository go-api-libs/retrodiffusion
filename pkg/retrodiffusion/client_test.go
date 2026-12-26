package retrodiffusion_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/go-api-libs/api/apitest"
	"github.com/go-api-libs/retrodiffusion/pkg/retrodiffusion"
)

// newClient is a client of a server that answers every request with status and body.
func newClient(t *testing.T, status int, body string) *retrodiffusion.Client {
	t.Helper()

	c, err := retrodiffusion.NewClient(retrodiffusion.WithAPIKey("key"),
		retrodiffusion.WithBaseURL(apitest.BodyServer(t, status, "application/json", []byte(body))))
	if err != nil {
		t.Fatal(err)
	}

	return c
}

// The API's documentation names three shapes of an error, all to be handled: a code and a message, a list of messages
// and a message alone.
func TestErrorShapes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		status     int
		body, want string
	}{
		{http.StatusBadRequest, `{"detail": {"code": "inference_failed", "message": "Unable to run inference."}}`, "Unable to run inference. (code: inference_failed)"},
		{http.StatusBadRequest, `{"detail": [{"msg": "Not enough balance."}]}`, "Not enough balance."},
		{
			http.StatusUnauthorized, `{"detail": {"code": "invalid_token", "message": "Invalid token.", "request_id": "070ef31d-b384-426e-b4e8-3773d9ad1c94"}}`,
			"Invalid token. (code: invalid_token, request ID: 070ef31d-b384-426e-b4e8-3773d9ad1c94)",
		},
		{
			http.StatusUnprocessableEntity, `{"detail": [{"loc": ["body", "reference_images", 0], "msg": "field required", "type": "value_error.missing"},
			{"loc": ["body", "width"], "msg": "too large", "type": "value_error", "ctx": {"limit_value": 512}, "input": 1024}]}`,
			"body.reference_images.0: field required (value_error.missing); body.width: too large (value_error)",
		},
		{http.StatusUnprocessableEntity, `{"detail": "Not Found"}`, "Not Found"},
	} {
		_, err := newClient(t, tc.status, tc.body).CreateInference(t.Context(), retrodiffusion.InferenceRequest{PromptStyle: "rd_core__default"})
		if err == nil || !strings.HasSuffix(err.Error(), ": "+tc.want) {
			t.Errorf("%d %s:\ngot  %v\nwant %s", tc.status, tc.body, err, tc.want)
		}
	}

	if _, err := newClient(t, http.StatusBadRequest, `{"detail": [{"msg": "Not enough balance."}]}`).
		RunEditTool(t.Context(), retrodiffusion.ToolIDImageEdit, retrodiffusion.EditToolRequest{}); err == nil || !strings.HasSuffix(err.Error(), "Not enough balance.") {
		t.Errorf("an edit tool's error: %v", err)
	}
}

// An asynchronous request is answered with the task to ask for.
func TestCreateInference_Async(t *testing.T) {
	t.Parallel()

	const id = "8d24e990-4f0c-4c8e-9d55-0d3b0a8f6c11"

	got, err := newClient(t, http.StatusAccepted, `{"status": "accepted", "task_id": "`+id+`", "request_id": "`+id+`", "message": "Inference accepted."}`).
		CreateInference(t.Context(), retrodiffusion.InferenceRequest{PromptStyle: "rd_core__default", Async: new(true)})
	if err != nil {
		t.Fatal(err)
	}

	if got.TaskID.String() != id || got.RequestID.String() != id {
		t.Errorf("got task %s of request %s", got.TaskID, got.RequestID)
	}
}

// A large picture is answered with a link in place of the picture, when the link runs out and what it was paid from.
func TestCreateInference_Link(t *testing.T) {
	t.Parallel()

	got, err := newClient(t, http.StatusOK, `{"created_at": 1798302314, "credit_cost": 1, "balance_cost": 0.1, "base64_images": [],
		"output_urls": ["https://example.com/output.png"], "model": "rd_core", "remaining_credits": 0, "remaining_balance": 0.104,
		"request_id": "01234567-89ab-4cde-8f01-23456789abcd", "outputs_retained_until": 1798388685, "output_url_expires_at": 1798303215,
		"billing": {"source": "balance", "reason": "no_plan", "balance_charged": 0.1, "balance_left": 0.104}}`).
		CreateInference(t.Context(), retrodiffusion.InferenceRequest{PromptStyle: "rd_core__default"})
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Base64Images) != 0 || len(got.OutputURLs) != 1 || got.OutputURLs[0] != "https://example.com/output.png" {
		t.Errorf("got the pictures %v at %v", got.Base64Images, got.OutputURLs)
	}

	if got.OutputURLExpiresAt.Unix() != 1798303215 || got.OutputsRetainedUntil.Unix() != 1798388685 {
		t.Errorf("got a link until %s, kept until %s", got.OutputURLExpiresAt, got.OutputsRetainedUntil)
	}

	if want := (retrodiffusion.InferenceBilling{Source: "balance", Reason: "no_plan", BalanceCharged: 0.1, BalanceLeft: 0.104}); got.Billing != want {
		t.Errorf("got billing %+v, want %+v", got.Billing, want)
	}
}

// An update of a style sends what it changes, and no empty name besides.
func TestUpdateUserStyle_Name(t *testing.T) {
	t.Parallel()

	var sent string

	c, err := retrodiffusion.NewClient(retrodiffusion.WithAPIKey("key"), retrodiffusion.WithHTTPClient(&http.Client{
		Transport: apitest.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
			b, err := io.ReadAll(r.Body)
			sent = string(b)

			return &http.Response{
				StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}},
				Body: io.NopCloser(strings.NewReader(`{}`)), Request: r,
			}, err
		}),
	}))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.UpdateUserStyle(t.Context(), "user__mine_1a2b", &retrodiffusion.UpdateStyleRequest{Description: "darker"}); err != nil {
		t.Fatal(err)
	}

	if sent != `{"description":"darker"}` {
		t.Errorf("sent %s", sent)
	}
}

// The styles the documentation names are sent, also those the API lists by another name, as default:rd_flux.
func TestPromptStyle_Documented(t *testing.T) {
	t.Parallel()

	for _, style := range []retrodiffusion.PromptStyle{"rd_fast__default", "rd_fast__game_asset", "rd_core__default", "rd_pro__default"} {
		if _, err := newClient(t, http.StatusOK, `{}`).CreateInference(t.Context(), retrodiffusion.InferenceRequest{PromptStyle: style}); err != nil {
			t.Errorf("%s: %v", style, err)
		}
	}
}
