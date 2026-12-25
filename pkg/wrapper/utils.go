package wrapper

import (
	"bytes"
	"encoding/json"

	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm"
	"github.com/tidwall/gjson"
)

func UnmarshalStr(marshalledJsonStr string) string {
	// e.g. "{\"field1\":\"value1\",\"field2\":\"value2\"}"
	var jsonStr string
	err := json.Unmarshal([]byte(marshalledJsonStr), &jsonStr)
	if err != nil {
		proxywasm.LogErrorf("failed to unmarshal json string, raw string is: %s, err is: %v", marshalledJsonStr, err)
		return ""
	}
	// e.g. {"field1":"value1","field2":"value2"}
	return jsonStr
}

func MarshalStr(raw string) string {
	// e.g. {"field1":"value1","field2":"value2"}
	marshalledRaw, err := json.Marshal(raw)
	if err != nil || len(marshalledRaw) < 2 {
		proxywasm.LogErrorf("failed to marshal json string, raw string is: %s", raw)
		return ""
	}
	// e.g. {\"field1\":\"value1\",\"field2\":\"value2\"}
	return string(marshalledRaw[1 : len(marshalledRaw)-1])
}

// unmarshalQuotedJSONString decodes a JSON string whose outer quotes have
// already been removed (for example, the escaped filter-state representation
// produced by MarshalStr).
func unmarshalQuotedJSONString(raw []byte) (string, error) {
	buf := make([]byte, 0, len(raw)+2)
	buf = append(buf, '"')
	buf = append(buf, raw...)
	buf = append(buf, '"')

	var jsonStr string
	err := json.Unmarshal(buf, &jsonStr)
	return jsonStr, err
}

func GetPluginFingerPrint() string {
	pluginName, _ := proxywasm.GetProperty([]string{"plugin_name"})
	return string(pluginName)
}

// GetValueFromBody returns a pointer to the first existing JSON path result.
//
// Deprecated: Prefer GetValueFromBodyResult to avoid heap-escaping *gjson.Result.
func GetValueFromBody(data []byte, paths []string) *gjson.Result {
	obj := GetValueFromBodyResult(data, paths)
	if !obj.Exists() {
		return nil
	}
	return &obj
}

// GetValueFromBodyResult returns the first existing JSON path result by value.
// The zero gjson.Result has Exists() == false.
func GetValueFromBodyResult(data []byte, paths []string) gjson.Result {
	for _, path := range paths {
		obj := gjson.GetBytes(data, path)
		if obj.Exists() {
			return obj
		}
	}
	return gjson.Result{}
}

// UnifySSEChunk normalizes CRLF and bare CR line endings to LF.
//
// The returned slice may alias data when data contains no CR; callers must
// treat the result as read-only. When normalization is required, a single new
// slice is allocated.
func UnifySSEChunk(data []byte) []byte {
	if bytes.IndexByte(data, '\r') < 0 {
		return data
	}

	out := make([]byte, 0, len(data))
	for i := 0; i < len(data); i++ {
		if data[i] != '\r' {
			out = append(out, data[i])
			continue
		}
		out = append(out, '\n')
		if i+1 < len(data) && data[i+1] == '\n' {
			i++
		}
	}
	return out
}
