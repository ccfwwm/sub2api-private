package service

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
)

func TestSSEStreamTimingSeparatesFirstEventAndTextDelta(t *testing.T) {
	t.Run("Responses", func(t *testing.T) {
		timing := &sseStreamTiming{}
		timing.observeOpenAIData("[DONE]", "")
		if !timing.firstEvent.IsZero() {
			t.Fatal("terminal sentinel was counted as an event")
		}
		timing.observeOpenAIData(`{"type":"response.created"}`, "response.created")
		firstEvent := timing.firstEvent
		timing.observeOpenAIData(`{"type":"response.reasoning_text.delta","delta":"thinking"}`, "response.reasoning_text.delta")
		timing.observeOpenAIData(`{"type":"response.output_text.delta","delta":""}`, "response.output_text.delta")
		if firstEvent.IsZero() || !timing.firstTextDelta.IsZero() {
			t.Fatal("expected an event timestamp and no visible text timestamp")
		}
		timing.observeOpenAIData(`{"type":"response.output_text.delta","delta":"hello"}`, "response.output_text.delta")
		if timing.firstTextDelta.IsZero() || timing.firstEvent != firstEvent {
			t.Fatal("expected a text timestamp and an unchanged first event timestamp")
		}
	})

	t.Run("Chat Completions", func(t *testing.T) {
		timing := &sseStreamTiming{}
		timing.observeOpenAIData(`{"choices":[{"delta":{"role":"assistant"}}]}`, "")
		firstEvent := timing.firstEvent
		if firstEvent.IsZero() || !timing.firstTextDelta.IsZero() {
			t.Fatal("expected a first event without visible text")
		}
		timing.observeOpenAIData(`{"choices":[{"delta":{"content":"hello"}}]}`, "")
		if timing.firstTextDelta.IsZero() || timing.firstEvent != firstEvent {
			t.Fatal("expected visible chat text to be measured after the first event")
		}
	})

	t.Run("Anthropic", func(t *testing.T) {
		timing := &sseStreamTiming{}
		timing.observeAnthropicEvent(&apicompat.AnthropicStreamEvent{Type: "message_start"})
		timing.observeAnthropicData(`{"type":"content_block_delta","delta":{"type":"thinking_delta","thinking":"thinking"}}`, "")
		if timing.firstEvent.IsZero() || !timing.firstTextDelta.IsZero() {
			t.Fatal("expected an event timestamp and no visible text timestamp")
		}
		timing.observeAnthropicEvent(&apicompat.AnthropicStreamEvent{
			Type:  "content_block_delta",
			Delta: &apicompat.AnthropicDelta{Type: "text_delta", Text: "hello"},
		})
		firstText := timing.firstTextDelta
		timing.observeAnthropicData(`{"type":"content_block_delta","delta":{"type":"text_delta","text":"again"}}`, "")
		if firstText.IsZero() || timing.firstTextDelta != firstText {
			t.Fatal("the first visible text timestamp should be retained")
		}
	})
}
