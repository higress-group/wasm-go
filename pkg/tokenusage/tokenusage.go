// Copyright (c) 2022 Alibaba Group Holding Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package tokenusage

import (
	"bytes"

	"github.com/higress-group/wasm-go/pkg/wrapper"
	"github.com/tidwall/gjson"
)

const (
	CtxKeyInputToken         = "input_token"
	CtxKeyInputTokenDetails  = "input_token_details"
	CtxKeyOutputToken        = "output_token"
	CtxKeyOutputTokenDetails = "output_token_details"
	CtxKeyTotalToken         = "total_token"
	CtxKeyModel              = "model"
	CtxKeyRequestModel       = "request_model"
	CtxKeyChatId             = "chat_id"

	ModelEmpty   = ""
	ModelUnknown = "unknown"

	ChatIdPathOpenAIChatCompletions = "id"
	ChatIdPathOpenAIResponses       = "response.id"
	ChatIdPathGemini                = "responseId"
	ChatIdPathAnthropicMessages     = "message.id"

	ModelPathOpenAIChatCompletions = "model"
	ModelPathOpenAIBatches         = "body.model"
	ModelPathOpenAIResponses       = "response.model"
	ModelPathAnthropicMessages     = "message.model"
	ModelPathGeminiGenerateContent = "modelVersion"

	UsageInputTokensPathOpenAIChatCompletions = "usage.prompt_tokens"
	UsageInputTokensPathOpenAIImages          = "usage.input_tokens"
	UsageInputTokensPathOpenAIResponses       = "response.usage.input_tokens"
	UsageInputTokensPathGemini                = "usageMetadata.promptTokenCount"
	UsageInputTokensPathAnthropicMessages     = "message.usage.input_tokens"

	UsageCacheCreationInputTokensPathAnthropicMessages = "usage.cache_creation_input_tokens"
	UsageCacheReadInputTokensPathAnthropicMessages     = "usage.cache_read_input_tokens"

	UsageInputTokensDetailsPathOpenAIChatCompletions = "usage.prompt_tokens_details"
	UsageInputTokensDetailsPathOpenAIResponses       = "response.usage.input_tokens_details"
	UsageInputTokensDetailsPathDoubao                = "usage.input_tokens_details"
	UsageInputTokensDetailsPathGemini                = "usageMetadata.promptTokensDetails"

	UsageOutputTokensPathOpenAIChatCompletions = "usage.completion_tokens"
	UsageOutputTokensPathOpenAIImages          = "usage.output_tokens"
	UsageOutputTokensPathOpenAIResponses       = "response.usage.output_tokens"
	UsageOutputTokensPathGemini                = "usageMetadata.candidatesTokenCount"
	UsageOutputTokensPathAnthropicMessages     = "message.usage.output_tokens"

	UsageMetadataThoughtsTokenCountPathGemini      = "usageMetadata.thoughtsTokenCount"
	UsageMetadataCachedContentTokenCountPathGemini = "usageMetadata.cachedContentTokenCount"
	UsageMetadataToolUsePromptTokenCountPathGemini = "usageMetadata.toolUsePromptTokenCount"
	UsageGeneratedImagesPathDoubao                 = "usage.generated_images"

	UsageOutputTokensDetailsPathOpenAIChatCompletions = "usage.completion_tokens_details"
	UsageOutputTokensDetailsPathOpenAIResponses       = "response.usage.output_tokens_details"
	UsageOutputTokensDetailsPathDoubao                = "usage.output_tokens_details"
	UsageOutputTokensDetailsPathGemini                = "usageMetadata.candidatesTokensDetails"

	UsageTotalTokensPathOpenAIChatCompletions = "usage.total_tokens"
	UsageTotalTokensPathOpenAIResponses       = "response.usage.total_tokens"
	UsageTotalTokensPathGemini                = "usageMetadata.totalTokenCount"

	InputTokenDetailsKeyAnthropicMessagesUsageCacheCreationInputTokens = "cache_creation_input_tokens"
	InputTokenDetailsKeyAnthropicMessagesUsageCacheReadInputTokens     = "cache_read_input_tokens"
	InputTokenDetailsKeyGeminiCachedContentTokenCount                  = "cached_content_token_count"
	InputTokenDetailsKeyGeminiToolUsePromptTokenCount                  = "tool_use_prompt_token_count"

	OutputTokenDetailsKeyDoubaoGeneratedImages    = "generated_images"
	OutputTokenDetailsKeyGeminiThoughtsTokenCount = "thoughts_token_count"

	ctxKeyDeltaSSEMessage = "delta_sse_message"
	ctxKeyDeltaBeginning  = "delta_beginning"
)

type TokenUsage struct {
	InputToken         int64
	InputTokenDetails  map[string]int64
	OutputTokenDetails map[string]int64
	OutputToken        int64
	TotalToken         int64
	Model              string

	// Anthropic Messages
	AnthropicCacheCreationInputToken int64
	AnthropicCacheReadInputToken     int64
}

var (
	modelPaths = []string{
		ModelPathOpenAIChatCompletions,
		ModelPathOpenAIBatches,
		ModelPathOpenAIResponses,
		ModelPathAnthropicMessages,
		ModelPathGeminiGenerateContent,
	}
	inputTokenPaths = []string{
		UsageInputTokensPathOpenAIChatCompletions,
		UsageInputTokensPathOpenAIImages,
		UsageInputTokensPathOpenAIResponses,
		UsageInputTokensPathGemini,
		UsageInputTokensPathAnthropicMessages,
	}
	outputTokenPaths = []string{
		UsageOutputTokensPathOpenAIChatCompletions,
		UsageOutputTokensPathOpenAIImages,
		UsageOutputTokensPathOpenAIResponses,
		UsageOutputTokensPathGemini,
		UsageOutputTokensPathAnthropicMessages,
	}
	inputDetailsPaths = []string{
		UsageInputTokensDetailsPathOpenAIChatCompletions,
		UsageInputTokensDetailsPathOpenAIResponses,
		UsageInputTokensDetailsPathDoubao,
		UsageInputTokensDetailsPathGemini,
	}
	outputDetailsPaths = []string{
		UsageOutputTokensDetailsPathOpenAIChatCompletions,
		UsageOutputTokensDetailsPathOpenAIResponses,
		UsageOutputTokensDetailsPathDoubao,
		UsageOutputTokensDetailsPathGemini,
	}
	totalTokenPaths = []string{
		UsageTotalTokensPathOpenAIChatCompletions,
		UsageTotalTokensPathOpenAIResponses,
		UsageTotalTokensPathGemini,
	}
	chatIDPaths = []string{
		ChatIdPathOpenAIChatCompletions,
		ChatIdPathOpenAIResponses,
		ChatIdPathGemini,
		ChatIdPathAnthropicMessages,
	}
	geminiCachedContentPaths    = []string{UsageMetadataCachedContentTokenCountPathGemini}
	geminiToolUsePromptPaths    = []string{UsageMetadataToolUsePromptTokenCountPathGemini}
	anthropicCacheCreationPaths = []string{UsageCacheCreationInputTokensPathAnthropicMessages}
	anthropicCacheReadPaths     = []string{UsageCacheReadInputTokensPathAnthropicMessages}
	geminiThoughtsPaths         = []string{UsageMetadataThoughtsTokenCountPathGemini}
	doubaoGeneratedImagesPaths  = []string{UsageGeneratedImagesPathDoubao}

	sseEventSeparator       = []byte("\n\n")
	usageMarker             = []byte(`"usage"`)
	usageMetadataMarker     = []byte(`"usageMetadata"`)
	responseCompletedMarker = []byte(`"response.completed"`)
)

// ParsedTokenUsage is a presence-aware token usage result.
//
// Presence flags distinguish fields that are absent from fields that are
// present with a zero or empty value. Merge applies a later event without
// overwriting fields that the event did not carry; a present details map
// replaces the previously accumulated map.
type ParsedTokenUsage struct {
	TokenUsage
	HasModel                            bool
	HasInputToken                       bool
	HasOutputToken                      bool
	HasTotalToken                       bool
	HasInputTokenDetails                bool
	HasOutputTokenDetails               bool
	HasAnthropicCacheCreationInputToken bool
	HasAnthropicCacheReadInputToken     bool

	totalTokenExplicit bool
}

func GetTokenUsage(ctx wrapper.HttpContext, body []byte) TokenUsage {
	chunks := bytes.SplitSeq(wrapper.UnifySSEChunk(body), sseEventSeparator)
	u := TokenUsage{
		InputTokenDetails:  make(map[string]int64),
		OutputTokenDetails: make(map[string]int64),
	}
	for chunk := range chunks {
		// the feature strings are used to identify the usage data, like:
		// {"model":"gpt2","usage":{"prompt_tokens":1,"completion_tokens":1}}

		// openai/v1/responses
		chunk = mergeLargeResponseAPIChunks(ctx, chunk)

		if !hasUsageFields(chunk) {
			continue
		}

		ExtractModel(ctx, chunk, &u)
		ExtractInputTokens(ctx, chunk, &u)
		ExtractOutputTokens(ctx, chunk, &u)
		ExtractInputTokenDetails(ctx, chunk, &u)
		ExtractOutputTokenDetails(ctx, chunk, &u)
		ExtractTotalTokens(ctx, chunk, &u)
	}
	return u
}

func mergeLargeResponseAPIChunks(ctx wrapper.HttpContext, chunk []byte) []byte {
	if bytes.Contains(chunk, responseCompletedMarker) && !bytes.Contains(chunk, usageMarker) {
		ctx.SetContext(ctxKeyDeltaBeginning, true)
	}

	if ctx.GetBoolContext(ctxKeyDeltaBeginning, false) {
		// end of streaming
		if len(bytes.TrimSpace(chunk)) == 0 {
			ctx.SetContext(ctxKeyDeltaBeginning, false)
			chunk = ctx.GetByteSliceContext(ctxKeyDeltaSSEMessage, chunk)
			ctx.SetContext(ctxKeyDeltaSSEMessage, nil)
		} else {
			deltaMessage := ctx.GetByteSliceContext(ctxKeyDeltaSSEMessage, []byte{})
			deltaMessage = append(deltaMessage, chunk...)
			ctx.SetContext(ctxKeyDeltaSSEMessage, deltaMessage)
		}
	}

	return chunk
}

func hasUsageFields(data []byte) bool {
	return bytes.Contains(data, usageMarker) || bytes.Contains(data, usageMetadataMarker)
}

func initDetails(details *map[string]int64) map[string]int64 {
	if *details == nil {
		*details = make(map[string]int64)
	}
	return *details
}

func ExtractModel(ctx wrapper.HttpContext, body []byte, u *TokenUsage) {
	if model := wrapper.GetValueFromBodyResult(body, modelPaths); model.Exists() {
		u.Model = model.String()
	} else if model, ok := ctx.GetUserAttribute(CtxKeyModel).(string); ok && model != ModelEmpty && model != ModelUnknown { // anthropic messages
		u.Model = model
	} else if model := ctx.GetStringContext(CtxKeyRequestModel, ModelEmpty); model != ModelEmpty { // Openai Image Generate
		u.Model = model
	} else {
		u.Model = ModelUnknown
	}
	ctx.SetUserAttribute(CtxKeyModel, u.Model)
}

func ExtractInputTokens(ctx wrapper.HttpContext, body []byte, u *TokenUsage) {
	if inputToken := wrapper.GetValueFromBodyResult(body, inputTokenPaths); inputToken.Exists() {
		u.InputToken = inputToken.Int()
	} else {
		inputToken, ok := ctx.GetUserAttribute(CtxKeyInputToken).(int64) // anthropic messages
		if ok && inputToken > 0 {
			u.InputToken = inputToken
		}
	}
	ctx.SetUserAttribute(CtxKeyInputToken, u.InputToken)
}

func ExtractOutputTokens(ctx wrapper.HttpContext, body []byte, u *TokenUsage) {
	if outputToken := wrapper.GetValueFromBodyResult(body, outputTokenPaths); outputToken.Exists() {
		u.OutputToken = outputToken.Int()
	} else {
		outputToken, ok := ctx.GetUserAttribute(CtxKeyOutputToken).(int64)
		if ok && outputToken > 0 {
			u.OutputToken = outputToken
		}
	}
	ctx.SetUserAttribute(CtxKeyOutputToken, u.OutputToken)
}

func ExtractInputTokenDetails(ctx wrapper.HttpContext, body []byte, u *TokenUsage) {
	details := initDetails(&u.InputTokenDetails)
	if inputTokenDetails := wrapper.GetValueFromBodyResult(body, inputDetailsPaths); inputTokenDetails.Exists() && inputTokenDetails.IsObject() {
		inputTokenDetails.ForEach(func(key, value gjson.Result) bool {
			details[key.String()] = value.Int()
			return true
		})
	}

	// Gemini GenerateContent
	if geminiCachedContentTokenCount := wrapper.GetValueFromBodyResult(body, geminiCachedContentPaths); geminiCachedContentTokenCount.Exists() {
		details[InputTokenDetailsKeyGeminiCachedContentTokenCount] = geminiCachedContentTokenCount.Int()
	}
	if geminiToolUsePromptTokenCount := wrapper.GetValueFromBodyResult(body, geminiToolUsePromptPaths); geminiToolUsePromptTokenCount.Exists() {
		details[InputTokenDetailsKeyGeminiToolUsePromptTokenCount] = geminiToolUsePromptTokenCount.Int()
	}

	// Anthropic Messages
	if cacheCreationInputToken := wrapper.GetValueFromBodyResult(body, anthropicCacheCreationPaths); cacheCreationInputToken.Exists() {
		u.AnthropicCacheCreationInputToken = cacheCreationInputToken.Int()
		details[InputTokenDetailsKeyAnthropicMessagesUsageCacheCreationInputTokens] = cacheCreationInputToken.Int()
	}
	if cacheReadInputToken := wrapper.GetValueFromBodyResult(body, anthropicCacheReadPaths); cacheReadInputToken.Exists() {
		u.AnthropicCacheReadInputToken = cacheReadInputToken.Int()
		details[InputTokenDetailsKeyAnthropicMessagesUsageCacheReadInputTokens] = cacheReadInputToken.Int()
	}
	ctx.SetUserAttribute(CtxKeyInputTokenDetails, u.InputTokenDetails)
}

func ExtractOutputTokenDetails(ctx wrapper.HttpContext, body []byte, u *TokenUsage) {
	details := initDetails(&u.OutputTokenDetails)
	if outputTokenDetails := wrapper.GetValueFromBodyResult(body, outputDetailsPaths); outputTokenDetails.Exists() && outputTokenDetails.IsObject() {
		outputTokenDetails.ForEach(func(key, value gjson.Result) bool {
			details[key.String()] = value.Int()
			return true
		})
	}
	// Gemini GenerateContent
	if geminiThoughtsTokenCount := wrapper.GetValueFromBodyResult(body, geminiThoughtsPaths); geminiThoughtsTokenCount.Exists() {
		details[OutputTokenDetailsKeyGeminiThoughtsTokenCount] = geminiThoughtsTokenCount.Int()
	}
	// Doubao Image Generate
	if doubaoGeneratedImages := wrapper.GetValueFromBodyResult(body, doubaoGeneratedImagesPaths); doubaoGeneratedImages.Exists() {
		details[OutputTokenDetailsKeyDoubaoGeneratedImages] = doubaoGeneratedImages.Int()
	}
	ctx.SetUserAttribute(CtxKeyOutputTokenDetails, u.OutputTokenDetails)
}

func ExtractTotalTokens(ctx wrapper.HttpContext, body []byte, u *TokenUsage) {
	if totalToken := wrapper.GetValueFromBodyResult(body, totalTokenPaths); totalToken.Exists() {
		u.TotalToken = totalToken.Int()
	} else {
		u.TotalToken = u.InputToken + u.OutputToken + u.AnthropicCacheCreationInputToken + u.AnthropicCacheReadInputToken
	}
	ctx.SetUserAttribute(CtxKeyTotalToken, u.TotalToken)
}

func ExtractChatId(ctx wrapper.HttpContext, body []byte) {
	if chatID := wrapper.GetValueFromBodyResult(body, chatIDPaths); chatID.Exists() {
		ctx.SetUserAttribute(CtxKeyChatId, chatID.String())
	}
}

// ParseTokenUsageEvent parses one complete JSON or SSE event without mutating
// any HTTP context. Events that do not carry a usage field return a zero value
// with no map allocations.
func ParseTokenUsageEvent(event []byte) ParsedTokenUsage {
	var parsed ParsedTokenUsage
	if !hasUsageFields(event) {
		return parsed
	}

	if model := wrapper.GetValueFromBodyResult(event, modelPaths); model.Exists() {
		parsed.Model = model.String()
		parsed.HasModel = true
	}
	if inputToken := wrapper.GetValueFromBodyResult(event, inputTokenPaths); inputToken.Exists() {
		parsed.InputToken = inputToken.Int()
		parsed.HasInputToken = true
	}
	if outputToken := wrapper.GetValueFromBodyResult(event, outputTokenPaths); outputToken.Exists() {
		parsed.OutputToken = outputToken.Int()
		parsed.HasOutputToken = true
	}

	if inputTokenDetails := wrapper.GetValueFromBodyResult(event, inputDetailsPaths); inputTokenDetails.Exists() && inputTokenDetails.IsObject() {
		details := initDetails(&parsed.InputTokenDetails)
		inputTokenDetails.ForEach(func(key, value gjson.Result) bool {
			details[key.String()] = value.Int()
			return true
		})
		parsed.HasInputTokenDetails = true
	}
	if geminiCachedContentTokenCount := wrapper.GetValueFromBodyResult(event, geminiCachedContentPaths); geminiCachedContentTokenCount.Exists() {
		initDetails(&parsed.InputTokenDetails)[InputTokenDetailsKeyGeminiCachedContentTokenCount] = geminiCachedContentTokenCount.Int()
		parsed.HasInputTokenDetails = true
	}
	if geminiToolUsePromptTokenCount := wrapper.GetValueFromBodyResult(event, geminiToolUsePromptPaths); geminiToolUsePromptTokenCount.Exists() {
		initDetails(&parsed.InputTokenDetails)[InputTokenDetailsKeyGeminiToolUsePromptTokenCount] = geminiToolUsePromptTokenCount.Int()
		parsed.HasInputTokenDetails = true
	}
	if cacheCreationInputToken := wrapper.GetValueFromBodyResult(event, anthropicCacheCreationPaths); cacheCreationInputToken.Exists() {
		parsed.AnthropicCacheCreationInputToken = cacheCreationInputToken.Int()
		parsed.HasAnthropicCacheCreationInputToken = true
		initDetails(&parsed.InputTokenDetails)[InputTokenDetailsKeyAnthropicMessagesUsageCacheCreationInputTokens] = cacheCreationInputToken.Int()
		parsed.HasInputTokenDetails = true
	}
	if cacheReadInputToken := wrapper.GetValueFromBodyResult(event, anthropicCacheReadPaths); cacheReadInputToken.Exists() {
		parsed.AnthropicCacheReadInputToken = cacheReadInputToken.Int()
		parsed.HasAnthropicCacheReadInputToken = true
		initDetails(&parsed.InputTokenDetails)[InputTokenDetailsKeyAnthropicMessagesUsageCacheReadInputTokens] = cacheReadInputToken.Int()
		parsed.HasInputTokenDetails = true
	}

	if outputTokenDetails := wrapper.GetValueFromBodyResult(event, outputDetailsPaths); outputTokenDetails.Exists() && outputTokenDetails.IsObject() {
		details := initDetails(&parsed.OutputTokenDetails)
		outputTokenDetails.ForEach(func(key, value gjson.Result) bool {
			details[key.String()] = value.Int()
			return true
		})
		parsed.HasOutputTokenDetails = true
	}
	if geminiThoughtsTokenCount := wrapper.GetValueFromBodyResult(event, geminiThoughtsPaths); geminiThoughtsTokenCount.Exists() {
		initDetails(&parsed.OutputTokenDetails)[OutputTokenDetailsKeyGeminiThoughtsTokenCount] = geminiThoughtsTokenCount.Int()
		parsed.HasOutputTokenDetails = true
	}
	if doubaoGeneratedImages := wrapper.GetValueFromBodyResult(event, doubaoGeneratedImagesPaths); doubaoGeneratedImages.Exists() {
		initDetails(&parsed.OutputTokenDetails)[OutputTokenDetailsKeyDoubaoGeneratedImages] = doubaoGeneratedImages.Int()
		parsed.HasOutputTokenDetails = true
	}

	if totalToken := wrapper.GetValueFromBodyResult(event, totalTokenPaths); totalToken.Exists() {
		parsed.TotalToken = totalToken.Int()
		parsed.HasTotalToken = true
		parsed.totalTokenExplicit = true
	} else if parsed.HasInputToken || parsed.HasOutputToken || parsed.HasAnthropicCacheCreationInputToken || parsed.HasAnthropicCacheReadInputToken {
		parsed.TotalToken = parsed.InputToken + parsed.OutputToken + parsed.AnthropicCacheCreationInputToken + parsed.AnthropicCacheReadInputToken
		parsed.HasTotalToken = true
	}
	return parsed
}

// Merge applies next on top of u. Absent fields retain their accumulated
// values; present details maps replace the accumulated map rather than summing.
func (u *ParsedTokenUsage) Merge(next ParsedTokenUsage) {
	if next.HasModel && (next.Model != "" || !u.HasModel) {
		u.Model = next.Model
		u.HasModel = true
	}
	if next.HasInputToken {
		u.InputToken = next.InputToken
		u.HasInputToken = true
	}
	if next.HasOutputToken {
		u.OutputToken = next.OutputToken
		u.HasOutputToken = true
	}
	if next.HasAnthropicCacheCreationInputToken {
		u.AnthropicCacheCreationInputToken = next.AnthropicCacheCreationInputToken
		u.HasAnthropicCacheCreationInputToken = true
	}
	if next.HasAnthropicCacheReadInputToken {
		u.AnthropicCacheReadInputToken = next.AnthropicCacheReadInputToken
		u.HasAnthropicCacheReadInputToken = true
	}
	if next.HasInputTokenDetails {
		if next.InputTokenDetails == nil {
			u.InputTokenDetails = make(map[string]int64)
		} else {
			u.InputTokenDetails = next.InputTokenDetails
		}
		u.HasInputTokenDetails = true
	}
	if next.HasOutputTokenDetails {
		if next.OutputTokenDetails == nil {
			u.OutputTokenDetails = make(map[string]int64)
		} else {
			u.OutputTokenDetails = next.OutputTokenDetails
		}
		u.HasOutputTokenDetails = true
	}

	switch {
	case next.HasTotalToken && next.totalTokenExplicit:
		u.TotalToken = next.TotalToken
		u.HasTotalToken = true
		u.totalTokenExplicit = true
	case next.HasInputToken || next.HasOutputToken || next.HasAnthropicCacheCreationInputToken || next.HasAnthropicCacheReadInputToken:
		u.TotalToken = u.InputToken + u.OutputToken + u.AnthropicCacheCreationInputToken + u.AnthropicCacheReadInputToken
		u.HasTotalToken = true
		u.totalTokenExplicit = false
	case next.HasTotalToken:
		u.TotalToken = next.TotalToken
		u.HasTotalToken = true
		u.totalTokenExplicit = false
	}
}

// ParseTokenUsage parses a complete JSON body or an SSE body containing one or
// more complete events without mutating any HTTP context. Callers that receive
// partial events should frame them first and feed the complete events to
// ParseTokenUsageEvent.
func ParseTokenUsage(body []byte) ParsedTokenUsage {
	var parsed ParsedTokenUsage
	for chunk := range bytes.SplitSeq(wrapper.UnifySSEChunk(body), sseEventSeparator) {
		parsed.Merge(ParseTokenUsageEvent(chunk))
	}
	return parsed
}
