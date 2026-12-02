package media

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPollKeepsProgressTransitionsAndFinalResponse(t *testing.T) {
	task := StoredTask{State: "in_progress", Snapshot: Snapshot{Capability: Capability{MediaType: "video"}}}
	var previous map[string]any
	written := 0
	for i := 0; i < 100; i++ {
		object := map[string]any{"id": "video-a", "status": "running", "progress": i / 20, "timestamp": fmt.Sprint(i)}
		result := parseResult(object, task.Snapshot.Capability)
		if !equivalentPoll(task, result, previous, object) {
			written++
			previous = object
		}
	}
	require.Equal(t, 5, written)
	for _, state := range []string{"failed", "completed"} {
		object := map[string]any{"id": "video-a", "status": state}
		require.False(t, equivalentPoll(task, parseResult(object, task.Snapshot.Capability), previous, object))
	}
}
