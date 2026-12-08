package media

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShoulingDDFlashMaterialContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/multimodal/video-shouling-dd-flash-url-r2.json")
	require.NoError(t, err)
	var template ProtocolTemplate
	require.NoError(t, json.Unmarshal(raw, &template))
	require.NoError(t, ValidateTemplate(template, true))

	capability := Capability{
		Model: "Seedance-2.5-720p", UpstreamModel: "shouling2.5-flash-dd-720p",
		MediaType: "video", Template: &template,
	}
	fixture := pngFixture(t)
	encoded := base64.StdEncoding.EncodeToString(fixture)
	publicURL := "https://example.org/reference.png"
	storedURL := "https://storage.example.org/materials/frame.png"

	for _, tc := range []struct {
		name   string
		input  any
		files  []Upload
		url    string
		source string
	}{
		{name: "public URL", input: publicURL, url: publicURL, source: "public_url"},
		{name: "Data URL", input: "data:image/png;base64," + encoded, url: storedURL, source: "r2_private"},
		{name: "Base64 object", input: map[string]any{"b64_json": encoded, "mime_type": "image/png"}, url: storedURL, source: "r2_private"},
		{name: "multipart", files: []Upload{{Field: "images", MIME: "image/png", Data: fixture}}, url: storedURL, source: "r2_private"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := map[string]any{"model": capability.Model, "prompt": "Move gently.", "duration_seconds": 5, "aspect_ratio": "16:9"}
			if tc.input != nil {
				body["images"] = []any{tc.input}
			}
			request, err := NormalizeUploads(capability, "video", body, tc.files)
			require.NoError(t, err)
			engine := Engine{Adapter: &Adapter{}, MaterialExternalizer: &testMaterialExternalizer{}}
			require.NoError(t, engine.prepareDispatch(t.Context(), capability, &request))
			require.Equal(t, []MaterialDispatch{{URL: tc.url, Source: tc.source}}, request.MaterialDispatch["image"])
			require.Equal(t, "/v1/videos", request.Wire.Path)
			require.Equal(t, map[string]any{
				"model": capability.UpstreamModel, "prompt": "Move gently.", "seconds": float64(5),
				"aspect_ratio": "16:9", "images": []any{tc.url},
			}, request.Wire.Body)
		})
	}
}
