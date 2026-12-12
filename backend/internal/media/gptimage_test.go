package media

import (
	"context"
	"errors"
	"github.com/stretchr/testify/require"
	"os"
	"testing"
	"time"
)

func TestGPTImageOutputBilling(t *testing.T) {
	for _, tc := range []struct{ price, reserve, capture string }{{"0.04", "0.16000000", "0.12000000"}, {"0.40", "1.60000000", "1.20000000"}} {
		rule := Rule{Charges: []Charge{{Name: "generation", Unit: "output", QuantitySource: "successful_outputs", Price: &tc.price, Refundable: true, Trigger: "success", Method: "linear", Rounding: Rounding{Mode: "none", Step: "1", Minimum: "0", Scope: "aggregate"}}}}
		req := Request{Quantities: map[string][]string{"requested_images": {"4"}}}
		_, maximum, err := Quote(PriceCard{}, rule, req, Identity{Multiplier: "1", TimeMultiplier: "1"})
		require.NoError(t, err)
		require.Equal(t, tc.reserve, maximum)
		require.NotContains(t, req.Quantities, "successful_outputs")
		req.Quantities["successful_outputs"] = []string{"3"}
		calc, err := Calculate(rule, req.Quantities, "1", "1", "success", &maximum)
		require.NoError(t, err)
		require.Equal(t, tc.capture, calc.Total)
		failure, err := Calculate(rule, req.Quantities, "1", "1", "failure", &maximum)
		require.NoError(t, err)
		require.Equal(t, "0.00000000", failure.Total)
	}
	for _, v := range []any{0, -1, 1.5, 5, "abc"} {
		_, err := requestedImages(Capability{MaxImageOutputs: 4}, map[string]any{"n": v})
		require.Error(t, err)
	}
	_, err := requestedImages(Capability{}, map[string]any{"n": 2})
	require.Error(t, err)
}

func TestGPTImageTaskIdentity(t *testing.T) {
	now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	id := PublicImageID("mt_a", "image", now)
	require.Regexp(t, "^task_g_20261212_[a-z2-7]{20}$", id)
	require.Equal(t, id, PublicImageID("mt_a", "image", now.In(time.FixedZone("other", -3600))))
	require.NotEqual(t, id, PublicImageID("mt_a", "image_edit", now))
	require.NotEqual(t, id, PublicImageID("mt_b", "image", now))
}

type imageTestStorage struct{}

func (imageTestStorage) Validate(context.Context) error { return nil }
func (imageTestStorage) Externalize(context.Context, string, string, string) (string, string, error) {
	return "", "", errors.New("upload failed")
}
func TestGPTImageR2Failure(t *testing.T) {
	engine := Engine{MaterialExternalizer: imageTestStorage{}}
	path := t.TempDir() + "/test"
	require.NoError(t, os.WriteFile(path, []byte("test"), 0600))
	url, err := engine.publishImage(context.Background(), path, "image/png")
	require.Empty(t, url)
	require.Error(t, err)
}
