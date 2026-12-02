package media

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
)

// Nonterminal snapshots may differ only in a provider timestamp or request ID.
// Keep state transitions, delivery references, billing quantities and error evidence.
func equivalentPoll(t StoredTask, result UpstreamResult, before, after map[string]any) bool {
	if before == nil || result.Status != "in_progress" || t.State != "in_progress" ||
		result.Diagnostic != "" || result.UpstreamCode != "" || result.UpstreamMessage != "" ||
		len(result.Artifacts) > 0 || result.PartialOutput || result.Rejected {
		return false
	}
	cap := t.Snapshot.Capability
	previous := parseResult(before, cap)
	next := parseResult(after, cap)
	if previous.Status != "in_progress" || !reflect.DeepEqual(previous, next) {
		return false
	}
	fields := []string{"status", "state", "progress", "usage", "error", "errors"}
	if cap.Template != nil {
		fields = append(fields, cap.Template.Response.Status...)
		fields = append(fields, cap.Template.Response.Progress...)
	}
	for _, field := range fields {
		if !reflect.DeepEqual(extractValues(before, field), extractValues(after, field)) {
			return false
		}
	}
	return true
}

func (b *BlobStore) removePriorPoll(t StoredTask) {
	name := filepath.Base(t.ResultPath)
	epoch, err := strconv.ParseInt(strings.TrimPrefix(name, "result-"), 10, 64)
	if err != nil || epoch < 0 || epoch >= t.Epoch || name != fmt.Sprintf("result-%d", epoch) {
		return
	}
	expected, err := b.Path(t.ID, name)
	if err != nil || expected != t.ResultPath {
		return
	}
	if err := os.Remove(expected); err != nil && !os.IsNotExist(err) {
		slog.Warn("media_poll_snapshot_remove_failed", "task_id", t.ID, "epoch", epoch)
	}
}
