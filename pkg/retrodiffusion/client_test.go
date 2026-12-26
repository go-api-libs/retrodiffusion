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
