package wrapper

import (
	"encoding/json"
	"testing"

	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm/proxytest"
	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm/types"
	"github.com/stretchr/testify/require"
)

func registerTestLogLevel(host proxytest.HostEmulator) {
	host.RegisterForeignFunction("get_log_level", func([]byte) []byte { return make([]byte, 4) })
}

func readEscapedPropertyMap(t *testing.T, host proxytest.HostEmulator, key string) map[string]interface{} {
	t.Helper()
	raw, err := host.GetProperty([]string{key})
	require.NoError(t, err)
	require.NotEmpty(t, raw)

	decoded, err := unmarshalQuotedJSONString(raw)
	require.NoError(t, err)

	var attributes map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(decoded), &attributes))
	return attributes
}

func runUserAttributeLogScenario(t *testing.T, withCache bool) map[string]interface{} {
	t.Helper()

	var callbackErrors []error
	writeLog := func(ctx HttpContext) {
		callbackErrors = append(callbackErrors, ctx.WriteUserAttributeToLogWithKey(AILogKey))
	}

	options := []CtxOption[struct{}]{
		ProcessRequestHeaders(func(ctx HttpContext, _ struct{}) types.Action {
			ctx.SetUserAttribute("a", 1)
			writeLog(ctx)
			return types.ActionContinue
		}),
		ProcessResponseHeaders(func(ctx HttpContext, _ struct{}) types.Action {
			// No user-attribute change: the cached option must skip this write.
			writeLog(ctx)

			// A real change must invalidate the cached state and write again.
			ctx.SetUserAttribute("b", 2)
			writeLog(ctx)
			return types.ActionContinue
		}),
	}
	if withCache {
		options = append(options, WithUserAttributeLogCache[struct{}]())
	}

	vm := NewCommonVmCtx[struct{}]("user-attribute-log-cache-test", options...)
	host, reset := proxytest.NewHostEmulator(proxytest.NewEmulatorOption().WithVMContext(vm))
	defer reset()
	registerTestLogLevel(host)
	require.Equal(t, types.OnPluginStartStatusOK, host.StartPlugin())

	initial := MarshalStr(`{"base":"keep"}`)
	require.NoError(t, host.SetProperty([]string{AILogKey}, []byte(initial)))

	contextID := host.InitializeHttpContext()
	require.Equal(t, types.ActionContinue, host.CallOnRequestHeaders(contextID, [][2]string{{":authority", "default.test.com"}}, false))

	// Simulate another filter updating the shared key after our first write.
	external := MarshalStr(`{"base":"keep","external":true}`)
	require.NoError(t, host.SetProperty([]string{AILogKey}, []byte(external)))

	require.Equal(t, types.ActionContinue, host.CallOnResponseHeaders(contextID, [][2]string{{":status", "200"}}, false))
	for _, err := range callbackErrors {
		require.NoError(t, err)
	}

	return readEscapedPropertyMap(t, host, AILogKey)
}

func TestWriteUserAttributeToLogWithKeyDefaultMergesExternalState(t *testing.T) {
	got := runUserAttributeLogScenario(t, false)
	require.Equal(t, map[string]interface{}{
		"a":        float64(1),
		"b":        float64(2),
		"base":     "keep",
		"external": true,
	}, got)
}

func TestWriteUserAttributeToLogWithKeyCachedIsolatesSharedKey(t *testing.T) {
	got := runUserAttributeLogScenario(t, true)
	require.Equal(t, map[string]interface{}{
		"a":    float64(1),
		"b":    float64(2),
		"base": "keep",
	}, got)
}

func TestWriteUserAttributeToLogWithKeyHandlesEmptyExistingProperty(t *testing.T) {
	vm := NewCommonVmCtx[struct{}]("user-attribute-log-empty-test",
		WithUserAttributeLogCache[struct{}](),
		ProcessRequestHeaders(func(ctx HttpContext, _ struct{}) types.Action {
			ctx.SetUserAttribute("a", 1)
			if err := ctx.WriteUserAttributeToLogWithKey(AILogKey); err != nil {
				t.Errorf("write failed: %v", err)
			}
			if err := ctx.WriteUserAttributeToLogWithKey(AILogKey); err != nil {
				t.Errorf("second cached write failed: %v", err)
			}
			return types.ActionContinue
		}),
	)
	host, reset := proxytest.NewHostEmulator(proxytest.NewEmulatorOption().WithVMContext(vm))
	defer reset()
	registerTestLogLevel(host)
	require.Equal(t, types.OnPluginStartStatusOK, host.StartPlugin())

	contextID := host.InitializeHttpContext()
	require.Equal(t, types.ActionContinue, host.CallOnRequestHeaders(contextID, [][2]string{{":authority", "default.test.com"}}, false))
	require.Equal(t, map[string]interface{}{"a": float64(1)}, readEscapedPropertyMap(t, host, AILogKey))
}
