package retrodiffusiontest_test

import (
	"context"
	"net/url"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/go-api-libs/retrodiffusion/pkg/retrodiffusion"
	"github.com/go-api-libs/retrodiffusion/pkg/retrodiffusion/retrodiffusiontest"
)

// kept answers a request read again with the request it keeps.
type kept struct {
	retrodiffusion.UnimplementedService
	retrodiffusion.InferenceRequestResult
}

func (k kept) GetInferenceRequest(ctx context.Context, id uuid.UUID) (*retrodiffusion.InferenceRequestResult, error) {
	if id != k.RequestID {
		return k.UnimplementedService.GetInferenceRequest(ctx, id)
	}

	return &k.InferenceRequestResult, nil
}

// A test's fake answers a request read again, and the client reads what it answered: the link and each time.
func TestGetInferenceRequest(t *testing.T) {
	t.Parallel()

	at := time.Unix(1798302314, 0)
	want := retrodiffusion.InferenceRequestResult{
		RequestID: uuid.MustParse("01234567-89ab-4cde-8f01-23456789abcd"), Status: "succeeded", CompletedAt: at,
		Outputs: retrodiffusion.InferenceRequestResultOutputs{{
			MediaType: "image/png", Available: true, URL: url.URL{Scheme: "https", Host: "example.com", Path: "/output.png"},
			URLExpiresAt: at.Add(15 * time.Minute), RetainedUntil: at.Add(24 * time.Hour),
		}},
	}

	got, err := retrodiffusiontest.NewClient(t, kept{InferenceRequestResult: want}).GetInferenceRequest(t.Context(), want.RequestID)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(*got, want) {
		t.Errorf("got  %+v\nwant %+v", *got, want)
	}

	if _, err := retrodiffusiontest.NewClient(t, kept{}).GetInferenceRequest(t.Context(), want.RequestID); err == nil {
		t.Error("a request the fake does not keep was answered")
	}
}
