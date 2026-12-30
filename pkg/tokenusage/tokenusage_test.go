package tokenusage

import (
	"bytes"
	"testing"

	"github.com/higress-group/wasm-go/pkg/wrapper"
	"github.com/stretchr/testify/require"
)

type stubHTTPContext struct {
	wrapper.HttpContext
	contexts   map[string]interface{}
	attributes map[string]interface{}
}

func newStubHTTPContext() *stubHTTPContext {
	return &stubHTTPContext{
		contexts:   map[string]interface{}{},
		attributes: map[string]interface{}{},
	}
}

func (s *stubHTTPContext) GetContext(key string) interface{}       { return s.contexts[key] }
func (s *stubHTTPContext) SetContext(key string, v interface{})    { s.contexts[key] = v }
func (s *stubHTTPContext) GetUserAttribute(key string) interface{} { return s.attributes[key] }
func (s *stubHTTPContext) SetUserAttribute(key string, v interface{}) {
	s.attributes[key] = v
}
func (s *stubHTTPContext) SetUserAttributeMap(v map[string]interface{}) { s.attributes = v }

func (s *stubHTTPContext) GetBoolContext(key string, def bool) bool {
	if v, ok := s.contexts[key].(bool); ok {
		return v
	}
	return def
}

func (s *stubHTTPContext) GetStringContext(key, def string) string {
	if v, ok := s.contexts[key].(string); ok {
		return v
	}
	return def
}

func (s *stubHTTPContext) GetByteSliceContext(key string, def []byte) []byte {
	if v, ok := s.contexts[key].([]byte); ok {
		return v
	}
	return def
}

func TestParseTokenUsageEventWithoutUsageIsEmpty(t *testing.T) {
	event := []byte(`data: {"choices":[{"delta":{"content":"Hello"},"model":"gpt-4o"}]}` + "\n\n")
	parsed := ParseTokenUsageEvent(event)
	require.Zero(t, parsed)
	require.False(t, parsed.HasModel)
	require.False(t, parsed.HasInputToken)
	require.False(t, parsed.HasOutputToken)
	require.False(t, parsed.HasTotalToken)
	require.False(t, parsed.HasInputTokenDetails)
	require.False(t, parsed.HasOutputTokenDetails)
	require.Nil(t, parsed.InputTokenDetails)
	require.Nil(t, parsed.OutputTokenDetails)
}

func TestParseTokenUsageEventOpenAI(t *testing.T) {
	event := []byte(`data: {"id":"chatcmpl-1","model":"gpt-4o","usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15,"prompt_tokens_details":{"cached_tokens":4},"completion_tokens_details":{"reasoning_tokens":2}}}` + "\n\n")
	parsed := ParseTokenUsageEvent(event)

	require.True(t, parsed.HasModel)
	require.Equal(t, "gpt-4o", parsed.Model)
	require.True(t, parsed.HasInputToken)
	require.Equal(t, int64(10), parsed.InputToken)
	require.True(t, parsed.HasOutputToken)
	require.Equal(t, int64(5), parsed.OutputToken)
	require.True(t, parsed.HasTotalToken)
	require.Equal(t, int64(15), parsed.TotalToken)
	require.True(t, parsed.totalTokenExplicit)
	require.True(t, parsed.HasInputTokenDetails)
	require.Equal(t, map[string]int64{"cached_tokens": 4}, parsed.InputTokenDetails)
	require.True(t, parsed.HasOutputTokenDetails)
	require.Equal(t, map[string]int64{"reasoning_tokens": 2}, parsed.OutputTokenDetails)
}

func TestParseTokenUsageEventAnthropic(t *testing.T) {
	event := []byte(`data: {"type":"message_delta","message":{"id":"msg_1","model":"claude-3-5-sonnet","usage":{"input_tokens":12,"output_tokens":7}},"usage":{"cache_creation_input_tokens":3,"cache_read_input_tokens":4}}`)
	parsed := ParseTokenUsageEvent(event)

	require.Equal(t, "claude-3-5-sonnet", parsed.Model)
	require.True(t, parsed.HasInputToken)
	require.Equal(t, int64(12), parsed.InputToken)
	require.True(t, parsed.HasOutputToken)
	require.Equal(t, int64(7), parsed.OutputToken)
	require.True(t, parsed.HasAnthropicCacheCreationInputToken)
	require.Equal(t, int64(3), parsed.AnthropicCacheCreationInputToken)
	require.True(t, parsed.HasAnthropicCacheReadInputToken)
	require.Equal(t, int64(4), parsed.AnthropicCacheReadInputToken)
	require.True(t, parsed.HasInputTokenDetails)
	require.Equal(t, map[string]int64{
		InputTokenDetailsKeyAnthropicMessagesUsageCacheCreationInputTokens: 3,
		InputTokenDetailsKeyAnthropicMessagesUsageCacheReadInputTokens:     4,
	}, parsed.InputTokenDetails)
	require.True(t, parsed.HasTotalToken)
	require.Equal(t, int64(26), parsed.TotalToken)
	require.False(t, parsed.totalTokenExplicit)
}

func TestParseTokenUsageEventGemini(t *testing.T) {
	event := []byte(`data: {"modelVersion":"gemini-2.5-pro","usageMetadata":{"promptTokenCount":11,"candidatesTokenCount":22,"totalTokenCount":33,"promptTokensDetails":{"textTokenCount":9},"candidatesTokensDetails":{"textTokenCount":20},"cachedContentTokenCount":2,"toolUsePromptTokenCount":1,"thoughtsTokenCount":3}}`)
	parsed := ParseTokenUsageEvent(event)

	require.Equal(t, "gemini-2.5-pro", parsed.Model)
	require.Equal(t, int64(11), parsed.InputToken)
	require.Equal(t, int64(22), parsed.OutputToken)
	require.Equal(t, int64(33), parsed.TotalToken)
	require.True(t, parsed.HasInputTokenDetails)
	require.Equal(t, map[string]int64{
		"textTokenCount": 9,
		InputTokenDetailsKeyGeminiCachedContentTokenCount: 2,
		InputTokenDetailsKeyGeminiToolUsePromptTokenCount: 1,
	}, parsed.InputTokenDetails)
	require.True(t, parsed.HasOutputTokenDetails)
	require.Equal(t, map[string]int64{
		"textTokenCount": 20,
		OutputTokenDetailsKeyGeminiThoughtsTokenCount: 3,
	}, parsed.OutputTokenDetails)
}

func TestParsedTokenUsageMergePreservesAbsentFields(t *testing.T) {
	acc := ParseTokenUsageEvent([]byte(`{"model":"gpt-4o","usage":{"prompt_tokens":10,"prompt_tokens_details":{"cached_tokens":4}}}`))
	require.Equal(t, int64(10), acc.TotalToken)
	require.False(t, acc.totalTokenExplicit)

	// Empty model and absent details must not shadow previously recorded state.
	acc.Merge(ParseTokenUsageEvent([]byte(`{"model":"","usage":{"completion_tokens":5}}`)))
	require.Equal(t, "gpt-4o", acc.Model)
	require.Equal(t, int64(5), acc.OutputToken)
	require.Equal(t, int64(15), acc.TotalToken)
	require.Equal(t, map[string]int64{"cached_tokens": 4}, acc.InputTokenDetails)
	require.False(t, acc.HasOutputTokenDetails)

	// Explicit total wins for this event; present output details replace.
	acc.Merge(ParseTokenUsageEvent([]byte(`{"usage":{"total_tokens":20,"completion_tokens_details":{"reasoning_tokens":6}}}`)))
	require.Equal(t, int64(20), acc.TotalToken)
	require.True(t, acc.totalTokenExplicit)
	require.Equal(t, map[string]int64{"reasoning_tokens": 6}, acc.OutputTokenDetails)
	require.Equal(t, map[string]int64{"cached_tokens": 4}, acc.InputTokenDetails)

	// Present input details replace the whole map; absent output details retain.
	acc.Merge(ParseTokenUsageEvent([]byte(`{"usage":{"prompt_tokens_details":{"cached_tokens":9}}}`)))
	require.Equal(t, map[string]int64{"cached_tokens": 9}, acc.InputTokenDetails)
	require.Equal(t, map[string]int64{"reasoning_tokens": 6}, acc.OutputTokenDetails)
	require.Equal(t, int64(20), acc.TotalToken)
	require.Equal(t, int64(10), acc.InputToken)
	require.Equal(t, int64(5), acc.OutputToken)
}

func TestParsedTokenUsageMergeAnthropicMessageStartThenDelta(t *testing.T) {
	// Anthropic streams input/output in message_start and then only a cumulative
	// output_tokens in each message_delta. Merge must replace, not accumulate.
	acc := ParseTokenUsageEvent([]byte(`{"type":"message_start","message":{"id":"msg_1","model":"claude-sonnet-4-5","usage":{"input_tokens":5,"output_tokens":1}}}`))
	require.Equal(t, int64(5), acc.InputToken)
	require.Equal(t, int64(1), acc.OutputToken)
	require.Equal(t, int64(6), acc.TotalToken)

	delta := []byte(`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":40}}`)
	acc.Merge(ParseTokenUsageEvent(delta))
	require.Equal(t, int64(40), acc.OutputToken)
	require.Equal(t, int64(45), acc.TotalToken)

	// A repeated identical delta must not accumulate output again.
	acc.Merge(ParseTokenUsageEvent(delta))
	require.Equal(t, int64(5), acc.InputToken)
	require.Equal(t, int64(40), acc.OutputToken)
	require.Equal(t, int64(45), acc.TotalToken)
	require.False(t, acc.totalTokenExplicit)
	require.Equal(t, "claude-sonnet-4-5", acc.Model)

	// A usage event that omits output_tokens preserves the accumulated values.
	acc.Merge(ParseTokenUsageEvent([]byte(`{"usage":{"prompt_tokens_details":{"cached_tokens":2}}}`)))
	require.Equal(t, int64(40), acc.OutputToken)
	require.Equal(t, int64(45), acc.TotalToken)
	require.Equal(t, map[string]int64{"cached_tokens": 2}, acc.InputTokenDetails)

	// An explicit output_tokens=0 zeroes the accumulated output and total.
	acc.Merge(ParseTokenUsageEvent([]byte(`{"usage":{"output_tokens":0}}`)))
	require.True(t, acc.HasOutputToken)
	require.Equal(t, int64(0), acc.OutputToken)
	require.Equal(t, int64(5), acc.TotalToken)
	require.False(t, acc.totalTokenExplicit)
}

func TestParseTokenUsageBodyAcrossCRLFEvents(t *testing.T) {
	body := []byte("data: {\"model\":\"m\",\"usage\":{\"prompt_tokens\":1,\"prompt_tokens_details\":{\"cached_tokens\":2}}}\r\n\r\n" +
		"data: {\"usage\":{\"completion_tokens\":3,\"total_tokens\":4}}\r\n\r\n")
	parsed := ParseTokenUsage(body)

	require.Equal(t, "m", parsed.Model)
	require.Equal(t, int64(1), parsed.InputToken)
	require.Equal(t, int64(3), parsed.OutputToken)
	require.Equal(t, int64(4), parsed.TotalToken)
	require.Equal(t, map[string]int64{"cached_tokens": 2}, parsed.InputTokenDetails)
	require.False(t, parsed.HasOutputTokenDetails)
}

func TestParseTokenUsageWithoutUsageDoesNotAllocateDetails(t *testing.T) {
	body := []byte("data: {\"choices\":[{\"delta\":{\"content\":\"Hello\"}}]}\n\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\" world\"}}]}\n\n")
	parsed := ParseTokenUsage(body)
	require.Zero(t, parsed)
	require.Nil(t, parsed.InputTokenDetails)
	require.Nil(t, parsed.OutputTokenDetails)
}

func TestLegacyGetTokenUsagePreservesExistingSemantics(t *testing.T) {
	ctx := newStubHTTPContext()
	event := []byte(`data: {"model":"gpt-4o","usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}` + "\n\n")
	usage := GetTokenUsage(ctx, event)

	require.Equal(t, "gpt-4o", usage.Model)
	require.Equal(t, int64(10), usage.InputToken)
	require.Equal(t, int64(5), usage.OutputToken)
	require.Equal(t, int64(15), usage.TotalToken)
	require.NotNil(t, usage.InputTokenDetails)
	require.NotNil(t, usage.OutputTokenDetails)
	require.Empty(t, usage.InputTokenDetails)
	require.Empty(t, usage.OutputTokenDetails)
	require.Equal(t, "gpt-4o", ctx.attributes[CtxKeyModel])
	require.Equal(t, int64(15), ctx.attributes[CtxKeyTotalToken])
	require.Equal(t, map[string]int64{}, ctx.attributes[CtxKeyInputTokenDetails])

	emptyCtx := newStubHTTPContext()
	noUsage := GetTokenUsage(emptyCtx, []byte("data: {\"choices\":[]}\n\n"))
	require.Equal(t, TokenUsage{InputTokenDetails: map[string]int64{}, OutputTokenDetails: map[string]int64{}}, noUsage)
	require.Empty(t, emptyCtx.attributes)
}

func BenchmarkParseTokenUsageEventNoUsage(b *testing.B) {
	event := []byte(`data: {"choices":[{"delta":{"content":"Hello"}}]}` + "\n\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = ParseTokenUsageEvent(event)
	}
}

func BenchmarkParseTokenUsageEventOpenAI(b *testing.B) {
	event := []byte(`data: {"model":"gpt-4o","usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15,"prompt_tokens_details":{"cached_tokens":4},"completion_tokens_details":{"reasoning_tokens":2}}}` + "\n\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = ParseTokenUsageEvent(event)
	}
}

func BenchmarkGetTokenUsageNoUsage(b *testing.B) {
	ctx := newStubHTTPContext()
	body := []byte(`data: {"choices":[{"delta":{"content":"Hello"}}]}` + "\n\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = GetTokenUsage(ctx, body)
	}
}

func BenchmarkParseTokenUsageSSEBody(b *testing.B) {
	var body bytes.Buffer
	for i := 0; i < 64; i++ {
		body.WriteString("data: {\"choices\":[{\"delta\":{\"content\":\"chunk\"}}]}\n\n")
	}
	body.WriteString("data: {\"model\":\"gpt-4o\",\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":5,\"total_tokens\":15}}\n\n")
	payload := body.Bytes()

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = ParseTokenUsage(payload)
	}
}

func BenchmarkGetTokenUsageOpenAI(b *testing.B) {
	ctx := newStubHTTPContext()
	event := []byte(`data: {"model":"gpt-4o","usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15,"prompt_tokens_details":{"cached_tokens":4},"completion_tokens_details":{"reasoning_tokens":2}}}` + "\n\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = GetTokenUsage(ctx, event)
	}
}

func BenchmarkParseTokenUsageSSEBodyNoUsage(b *testing.B) {
	var body bytes.Buffer
	for i := 0; i < 64; i++ {
		body.WriteString("data: {\"choices\":[{\"delta\":{\"content\":\"chunk\"}}]}\n\n")
	}
	payload := body.Bytes()

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = ParseTokenUsage(payload)
	}
}
