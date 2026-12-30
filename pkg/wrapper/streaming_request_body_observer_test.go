package wrapper

import (
	"testing"

	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm/proxytest"
	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm/types"
	"github.com/stretchr/testify/require"
)

func TestStreamingRequestBodyObserverIsReadOnly(t *testing.T) {
	var observed [][]byte
	var lastFlags []bool

	vm := NewCommonVmCtx[struct{}]("streaming-request-observer-test",
		ProcessStreamingRequestBodyObserver(func(_ HttpContext, _ struct{}, chunk []byte, isLastChunk bool) {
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

	first := []byte(`{"messages":[{"role":"user","content":"hi"}]}`)
	second := []byte(`{"extra":"chunk"}`)
	require.Equal(t, types.ActionContinue, host.CallOnRequestBody(contextID, first, false))
	require.Equal(t, string(first), string(host.GetCurrentRequestBody(contextID)), "observer must not replace the first chunk")

	require.Equal(t, types.ActionContinue, host.CallOnRequestBody(contextID, second, true))
	require.Equal(t, string(second), string(host.GetCurrentRequestBody(contextID)), "observer must not replace the final chunk")

	require.Equal(t, [][]byte{first, second}, observed)
	require.Equal(t, []bool{false, true}, lastFlags)
}

func TestStreamingRequestBodyModifyingCallbackStillWritesBack(t *testing.T) {
	vm := NewCommonVmCtx[struct{}]("streaming-request-modify-test",
		ProcessStreamingRequestBody(func(_ HttpContext, _ struct{}, chunk []byte, _ bool) []byte {
			return append(append([]byte(nil), chunk...), '!')
		}),
	)
	host, reset := proxytest.NewHostEmulator(proxytest.NewEmulatorOption().WithVMContext(vm))
	defer reset()
	registerTestLogLevel(host)
	require.Equal(t, types.OnPluginStartStatusOK, host.StartPlugin())

	contextID := host.InitializeHttpContext()
	require.Equal(t, types.ActionContinue, host.CallOnRequestHeaders(contextID, [][2]string{{":authority", "default.test.com"}}, false))
	require.Equal(t, types.ActionContinue, host.CallOnRequestBody(contextID, []byte("original"), true))
	require.Equal(t, "original!", string(host.GetCurrentRequestBody(contextID)))
}

func TestStreamingRequestBodyObserverLastOptionWins(t *testing.T) {
	var observerCalled bool
	vm := NewCommonVmCtx[struct{}]("streaming-request-last-option-test",
		ProcessStreamingRequestBody(func(_ HttpContext, _ struct{}, chunk []byte, _ bool) []byte {
			return append(append([]byte(nil), chunk...), '!')
		}),
		ProcessStreamingRequestBodyObserver(func(_ HttpContext, _ struct{}, _ []byte, _ bool) {
			observerCalled = true
		}),
	)
	host, reset := proxytest.NewHostEmulator(proxytest.NewEmulatorOption().WithVMContext(vm))
	defer reset()
	registerTestLogLevel(host)
	require.Equal(t, types.OnPluginStartStatusOK, host.StartPlugin())

	contextID := host.InitializeHttpContext()
	require.Equal(t, types.ActionContinue, host.CallOnRequestHeaders(contextID, [][2]string{{":authority", "default.test.com"}}, false))
	require.Equal(t, types.ActionContinue, host.CallOnRequestBody(contextID, []byte("original"), true))
	require.True(t, observerCalled)
	require.Equal(t, "original", string(host.GetCurrentRequestBody(contextID)))
}

func TestStreamingRequestBodyModifyingCallbackAfterObserverWins(t *testing.T) {
	vm := NewCommonVmCtx[struct{}]("streaming-request-modify-last-test",
		ProcessStreamingRequestBodyObserver(func(_ HttpContext, _ struct{}, _ []byte, _ bool) {}),
		ProcessStreamingRequestBody(func(_ HttpContext, _ struct{}, chunk []byte, _ bool) []byte {
			return append(append([]byte(nil), chunk...), '!')
		}),
	)
	host, reset := proxytest.NewHostEmulator(proxytest.NewEmulatorOption().WithVMContext(vm))
	defer reset()
	registerTestLogLevel(host)
	require.Equal(t, types.OnPluginStartStatusOK, host.StartPlugin())

	contextID := host.InitializeHttpContext()
	require.Equal(t, types.ActionContinue, host.CallOnRequestHeaders(contextID, [][2]string{{":authority", "default.test.com"}}, false))
	require.Equal(t, types.ActionContinue, host.CallOnRequestBody(contextID, []byte("original"), true))
	require.Equal(t, "original!", string(host.GetCurrentRequestBody(contextID)), "modifying callback registered after the observer must write back again")
}
