package wrapper

import (
	"testing"

	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm/proxytest"
	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm/types"
	"github.com/stretchr/testify/require"
)

func TestStreamingResponseBodyObserverIsReadOnly(t *testing.T) {
	var observed [][]byte
	var lastFlags []bool

	vm := NewCommonVmCtx[struct{}]("streaming-response-observer-test",
		ProcessStreamingResponseBodyObserver(func(_ HttpContext, _ struct{}, chunk []byte, isLastChunk bool) {
			observed = append(observed, append([]byte(nil), chunk...))
			lastFlags = append(lastFlags, isLastChunk)
		}),
	)
	host, reset := proxytest.NewHostEmulator(proxytest.NewEmulatorOption().WithVMContext(vm))
	defer reset()
	registerTestLogLevel(host)
	require.Equal(t, types.OnPluginStartStatusOK, host.StartPlugin())

	contextID := host.InitializeHttpContext()
	require.Equal(t, types.ActionContinue, host.CallOnRequestHeaders(contextID, [][2]string{{":authority", "default.test.com"}}, false))
	require.Equal(t, types.ActionContinue, host.CallOnResponseHeaders(contextID, [][2]string{{":status", "200"}, {":content-type", "text/event-stream"}}, false))

	first := []byte("data: {\"choices\":[{\"delta\":{\"content\":\"a\"}}]}\n\n")
	second := []byte("data: [DONE]\n\n")
	require.Equal(t, types.ActionContinue, host.CallOnResponseBody(contextID, first, false))
	require.Equal(t, string(first), string(host.GetCurrentResponseBody(contextID)), "observer must not replace the first chunk")

	require.Equal(t, types.ActionContinue, host.CallOnResponseBody(contextID, second, true))
	require.Equal(t, string(second), string(host.GetCurrentResponseBody(contextID)), "observer must not replace the final chunk")

	require.Equal(t, [][]byte{first, second}, observed)
	require.Equal(t, []bool{false, true}, lastFlags)
}

func TestStreamingResponseBodyModifyingCallbackStillWritesBack(t *testing.T) {
	vm := NewCommonVmCtx[struct{}]("streaming-response-modify-test",
		ProcessStreamingResponseBody(func(_ HttpContext, _ struct{}, chunk []byte, _ bool) []byte {
			return append(append([]byte(nil), chunk...), '!')
		}),
	)
	host, reset := proxytest.NewHostEmulator(proxytest.NewEmulatorOption().WithVMContext(vm))
	defer reset()
	registerTestLogLevel(host)
	require.Equal(t, types.OnPluginStartStatusOK, host.StartPlugin())

	contextID := host.InitializeHttpContext()
	require.Equal(t, types.ActionContinue, host.CallOnRequestHeaders(contextID, [][2]string{{":authority", "default.test.com"}}, false))
	require.Equal(t, types.ActionContinue, host.CallOnResponseHeaders(contextID, [][2]string{{":status", "200"}}, false))
	require.Equal(t, types.ActionContinue, host.CallOnResponseBody(contextID, []byte("original"), true))
	require.Equal(t, "original!", string(host.GetCurrentResponseBody(contextID)))
}

func TestStreamingResponseBodyObserverLastOptionWins(t *testing.T) {
	var observerCalled bool
	vm := NewCommonVmCtx[struct{}]("streaming-response-last-option-test",
		ProcessStreamingResponseBody(func(_ HttpContext, _ struct{}, chunk []byte, _ bool) []byte {
			return append(append([]byte(nil), chunk...), '!')
		}),
		ProcessStreamingResponseBodyObserver(func(_ HttpContext, _ struct{}, _ []byte, _ bool) {
			observerCalled = true
		}),
	)
	host, reset := proxytest.NewHostEmulator(proxytest.NewEmulatorOption().WithVMContext(vm))
	defer reset()
	registerTestLogLevel(host)
	require.Equal(t, types.OnPluginStartStatusOK, host.StartPlugin())

	contextID := host.InitializeHttpContext()
	require.Equal(t, types.ActionContinue, host.CallOnRequestHeaders(contextID, [][2]string{{":authority", "default.test.com"}}, false))
	require.Equal(t, types.ActionContinue, host.CallOnResponseHeaders(contextID, [][2]string{{":status", "200"}}, false))
	require.Equal(t, types.ActionContinue, host.CallOnResponseBody(contextID, []byte("original"), true))
	require.True(t, observerCalled)
	require.Equal(t, "original", string(host.GetCurrentResponseBody(contextID)))
}
