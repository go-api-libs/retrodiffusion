// This file is written by hand, not by the generator.

package retrodiffusion

import (
	"bytes"
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/MarkRosemaker/cassette"
)

const (
	// recordings is the file the calls are recorded to, from this package's directory.
	recordings = "../../api/interactions.json"
	// requestIDEnv names the variable that holds the id of a request of the key's account, read again where it is set.
	requestIDEnv = "RETRO_DIFFUSION_REQUEST_ID"
	// prompt is what the price is asked for, and what the request read again is recorded as having asked for.
	prompt = "a harbour at dawn"
	// outputURL is recorded in place of every link, since a link to a picture is signed for the account.
	outputURL = "https://example.com/output.png"
)

// madeUpRequest is the id the request read again is recorded under, in place of its own.
var madeUpRequest = uuid.MustParse("01234567-89ab-4cde-8f01-23456789abcd")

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
		Prompt:      prompt,
		PromptStyle: "rd_core__default",
		Width:       512,
		Height:      384,
		NumImages:   1,
		CheckCost:   new(true),
	}); err != nil {
		t.Fatal(err)
	}

	// what painting inside a mask would take, which paints nothing
	if _, err := c.EstimateEditToolCost(ctx, ToolIDInpainting, EditToolRequest{
		InputImage: square(t, color.NRGBA{R: 0x3c, G: 0x8c, B: 0x3c, A: 0xff}),
		MaskImage:  square(t, color.NRGBA{A: 0xff}),
		Prompt:     prompt,
	}); err != nil {
		t.Fatal(err)
	}

	recordLowPoly(t, c)

	id := os.Getenv(requestIDEnv)
	if id == "" {
		t.Logf("%s is not set: the request read again is left as it was recorded", requestIDEnv)
		return
	}

	own, err := uuid.Parse(id)
	if err != nil {
		t.Fatal(err)
	}

	// the client asks for the made-up request and is answered scrubbed, so nothing of the account's is ever recorded
	c, err = NewClient(WithRecording, WithDebugFile(recordings), WithHTTPClient(&http.Client{Transport: scrubbed{own}}))
	if err != nil {
		t.Fatal(err)
	}

	// a request read again, with a fresh link to each of its outputs
	if got, err := c.GetInferenceRequest(ctx, madeUpRequest); err != nil {
		t.Fatal(err)
	} else if len(got.Outputs) == 0 {
		t.Error("the request has no outputs, and an empty list says nothing of what one holds: read one not a day old")
	}
}

// square is a small picture of one colour, as a tool is sent one: nobody's, so it may be recorded.
func square(t *testing.T, c color.NRGBA) string {
	t.Helper()

	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	draw.Draw(img, img.Rect, image.NewUniform(c), image.Point{}, draw.Src)

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}

	return base64.StdEncoding.EncodeToString(out.Bytes())
}

// noSuch is the id of no model and of no job.
const noSuch = "00000000-0000-4000-8000-000000000000"

// recordLowPoly makes the low-poly calls that cost nothing: what models take, the size a prompt asks for, what one
// would take in a standard style and in a Lite one, the account's models, and a model and a job there are not.
func recordLowPoly(t *testing.T, c *Client) {
	t.Helper()

	ctx := t.Context()

	pricing, err := c.GetLowPolyPricing(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if len(pricing.Styles) == 0 || len(pricing.ExportTargets) == 0 {
		t.Error("the pricing lists no styles or no export targets, and an empty list says nothing of what one holds")
	}

	if _, err := c.SuggestLowPolySize(ctx, LowPolySizeRequest{Prompt: prompt}); err != nil {
		t.Error(err)
	}

	for _, style := range []string{"rd_lowpoly__detailed", "rd_lowpoly__blocky_lite"} {
		if _, err := c.EstimateLowPolyCost(ctx, LowPolyEstimateRequest{Operation: "generate", Prompt: prompt, Style: style}); err != nil {
			t.Error(err)
		}
	}

	if _, err := c.EstimateLowPolyCost(ctx, LowPolyEstimateRequest{Operation: "generate", Prompt: prompt, Size: new(256)}); err != nil {
		t.Error(err)
	}

	// only that there is a list is kept: whatever it holds is the account's
	if _, err := c.ListLowPolyModels(ctx, &ListLowPolyModelsParams{Limit: 1, BeforeID: noSuch}); err != nil {
		t.Error(err)
	}

	if _, err := c.GetLowPolyModel(ctx, noSuch); err == nil {
		t.Error("a model there is not was answered with one")
	}

	if _, err := c.GetLowPolyJob(ctx, noSuch); err == nil {
		t.Error("a job there is not was answered with one")
	}
}

// forgetFree removes the recordings of the calls TestRecord makes, so that each is in the file once, as this run
// answered it: every call that is not a picture drawn, but for the request read again where this run reads none.
func forgetFree(t *testing.T) {
	t.Helper()

	ias, err := cassette.InteractionsReadFile(recordings)
	if err != nil {
		t.Fatal(err)
	}

	kept := slices.DeleteFunc(ias, func(ia *cassette.Interaction) bool {
		if strings.Contains(ia.Request.URL.Path, "/inferences/requests/") {
			return os.Getenv(requestIDEnv) != ""
		}

		switch ia.Request.URL.Path {
		case "/v1/lowpoly/estimate", "/v1/lowpoly/size", "/v1/edit/tools/inpainting/estimate":
			return true
		}

		return ia.Request.Method == http.MethodGet || asksPrice(ia.Request.Body)
	})

	if err := kept.WriteFile(recordings); err != nil {
		t.Fatal(err)
	}
}

// asksPrice reports whether body, a request for a picture, only asks what it would take.
func asksPrice(body []byte) bool {
	var req struct {
		CheckCost bool `json:"check_cost"`
	}

	return json.Unmarshal(body, &req) == nil && req.CheckCost
}

// scrubbed sends a request for madeUpRequest as one for own, and answers with nothing of the account's: no header but
// the content type, and the body as scrub leaves it. A client recording through it never holds what must not be kept.
type scrubbed struct{ own uuid.UUID }

func (s scrubbed) RoundTrip(req *http.Request) (*http.Response, error) {
	sent := req.Clone(req.Context())
	sent.URL.Path = strings.ReplaceAll(req.URL.Path, madeUpRequest.String(), s.own.String())

	rsp, err := http.DefaultTransport.RoundTrip(sent)
	if err != nil {
		return nil, err
	}
	defer rsp.Body.Close()

	body, err := io.ReadAll(rsp.Body)
	if err != nil {
		return nil, err
	}

	if body, err = scrub(body, s.own); err != nil {
		return nil, err
	}

	return &http.Response{
		Status: rsp.Status, StatusCode: rsp.StatusCode, Proto: rsp.Proto, ProtoMajor: rsp.ProtoMajor, ProtoMinor: rsp.ProtoMinor,
		Header: http.Header{"Content-Type": {rsp.Header.Get("Content-Type")}},
		Body:   io.NopCloser(bytes.NewReader(body)), ContentLength: int64(len(body)), Request: req,
	}, nil
}

// scrub is body, JSON, with what is the account's replaced, each by the same value on every run: the prompt, the start
// and the number of the key, every link, and the id own by madeUpRequest. A body that is no JSON is an error.
func scrub(body []byte, own uuid.UUID) ([]byte, error) {
	out := &bytes.Buffer{}
	if err := scrubValue(jsontext.NewDecoder(bytes.NewReader(body)), jsontext.NewEncoder(out), "", own); err != nil {
		return nil, err
	}

	return bytes.TrimSpace(out.Bytes()), nil
}

// scrubValue writes the next value of dec to enc, scrubbed: key is the member that holds it, or that holds its array.
func scrubValue(dec *jsontext.Decoder, enc *jsontext.Encoder, key string, own uuid.UUID) error {
	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}

	switch tok.Kind() {
	case jsontext.KindBeginObject, jsontext.KindBeginArray:
		if err := enc.WriteToken(tok); err != nil {
			return err
		}

		for dec.PeekKind() != jsontext.KindEndObject && dec.PeekKind() != jsontext.KindEndArray {
			if tok.Kind() == jsontext.KindBeginObject {
				name, err := dec.ReadToken()
				if err != nil {
					return err
				}

				if err := enc.WriteToken(name); err != nil {
					return err
				}

				key = name.String()
			}

			if err := scrubValue(dec, enc, key, own); err != nil {
				return err
			}
		}

		if tok, err = dec.ReadToken(); err != nil { // the closing bracket, or why there is none
			return err
		}
	case jsontext.KindString:
		switch s := tok.String(); {
		case key == "prompt":
			tok = jsontext.String(prompt)
		case key == "token_prefix":
			tok = jsontext.String(strings.Repeat("*", len(s)))
		case key == "url", key == "output_urls", strings.Contains(s, "://"):
			tok = jsontext.String(outputURL)
		default:
			tok = jsontext.String(strings.ReplaceAll(s, own.String(), madeUpRequest.String()))
		}
	case jsontext.KindNumber:
		if key == "token_id" {
			tok = jsontext.Int(0)
		}
	default: // true, false or null, which say nothing of the account
	}

	return enc.WriteToken(tok)
}

// What is the account's never leaves scrub, wherever in the answer it is, and the rest leaves it as it came.
func TestScrub(t *testing.T) {
	t.Parallel()

	own := uuid.MustParse("5c0ffee5-0000-4000-8000-000000000000")

	got, err := scrub([]byte(`{"request_id": "`+own.String()+`", "status": "succeeded", "token_id": 27, "token_prefix": "abcd-1234",
		"request": {"prompt": "what nobody is to read", "width": 512, "tile_x": false, "seed": null}, "balance_cost": 0.1,
		"output_urls": ["https://bucket.example.org/`+own.String()+`.png?signature=5ec2e7"],
		"outputs": [{"position": 0, "url": "https://bucket.example.org/0.png?signature=5ec2e7", "url_expires_at": 1798303798}]}`), own)
	if err != nil {
		t.Fatal(err)
	}

	const want = `{"request_id":"01234567-89ab-4cde-8f01-23456789abcd","status":"succeeded","token_id":0,"token_prefix":"*********",` +
		`"request":{"prompt":"a harbour at dawn","width":512,"tile_x":false,"seed":null},"balance_cost":0.1,` +
		`"output_urls":["https://example.com/output.png"],` +
		`"outputs":[{"position":0,"url":"https://example.com/output.png","url_expires_at":1798303798}]}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}

	if _, err := scrub([]byte(`<html>`+own.String()), own); err == nil {
		t.Error("a body that is no JSON was let through")
	}
}
