package wrapper

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func legacyMarshalStr(raw string) string {
	helper := map[string]string{"placeholder": raw}
	marshalledHelper, _ := json.Marshal(helper)
	marshalledRaw := gjson.GetBytes(marshalledHelper, "placeholder").Raw
	if len(marshalledRaw) < 2 {
		return ""
	}
	return marshalledRaw[1 : len(marshalledRaw)-1]
}

func TestMarshalStrMatchesLegacy(t *testing.T) {
	values := []string{
		"",
		"plain text",
		`{"field1":"value1","field2":2}`,
		"quote \" backslash \\ slash /",
		"line1\nline2\r\t",
		"<>&",
		"?? ??",
		"control \x00\x01\x1f",
	}
	for _, value := range values {
		got := MarshalStr(value)
		require.Equal(t, legacyMarshalStr(value), got, "input %q", value)
	}
}

func TestUnmarshalQuotedJSONString(t *testing.T) {
	values := []string{
		"",
		"plain text",
		`{"field1":"value1","field2":2}`,
		"quote \" backslash \\ slash /",
		"line1\nline2\r\t",
		"<>&",
		"?? ??",
	}
	for _, value := range values {
		escaped := MarshalStr(value)
		got, err := unmarshalQuotedJSONString([]byte(escaped))
		require.NoError(t, err, "input %q", value)
		require.Equal(t, value, got, "input %q", value)

		quoted := `"` + escaped + `"`
		require.Equal(t, value, UnmarshalStr(quoted), "input %q", value)
	}
}

func TestUnifySSEChunk(t *testing.T) {
	cases := []struct {
		name        string
		input       string
		want        string
		sameBacking bool
	}{
		{name: "empty", input: "", want: "", sameBacking: true},
		{name: "lf unchanged", input: "data: {}\n\n", want: "data: {}\n\n", sameBacking: true},
		{name: "crlf", input: "a\r\nb\r\n", want: "a\nb\n"},
		{name: "bare cr", input: "a\rb\r", want: "a\nb\n"},
		{name: "mixed endings", input: "a\r\nb\rc\n\r\n", want: "a\nb\nc\n\n"},
		{name: "cr cr lf", input: "\r\r\n", want: "\n\n"},
		{name: "crlf cr lf", input: "\r\n\r\n", want: "\n\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := []byte(tc.input)
			got := UnifySSEChunk(input)
			require.Equal(t, tc.want, string(got))

			// Reference behavior of the previous two-pass ReplaceAll implementation.
			ref := bytes.ReplaceAll(bytes.ReplaceAll([]byte(tc.input), []byte("\r\n"), []byte("\n")), []byte("\r"), []byte("\n"))
			require.Equal(t, string(ref), string(got))

			if tc.sameBacking && len(input) > 0 {
				require.Equal(t, &input[0], &got[0], "no-CR input should be returned without copying")
			}
		})
	}
}

func TestGetValueFromBodyResult(t *testing.T) {
	body := []byte(`{"a":null,"b":{"c":1},"d":"value"}`)

	nullResult := GetValueFromBodyResult(body, []string{"missing", "a"})
	require.True(t, nullResult.Exists())
	require.Equal(t, "null", nullResult.Raw)

	nested := GetValueFromBodyResult(body, []string{"missing", "b.c"})
	require.True(t, nested.Exists())
	require.Equal(t, int64(1), nested.Int())

	missing := GetValueFromBodyResult(body, []string{"missing", "also.missing"})
	require.False(t, missing.Exists())

	// Keep the legacy pointer-returning API compatible.
	legacyNull := GetValueFromBody(body, []string{"a"})
	require.NotNil(t, legacyNull)
	require.Equal(t, "null", legacyNull.Raw)
	require.Nil(t, GetValueFromBody(body, []string{"missing"}))
}

func BenchmarkUnifySSEChunkNoCR(b *testing.B) {
	chunk := []byte("data: " + strings.Repeat("x", 4096) + "\n\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		got := UnifySSEChunk(chunk)
		if len(got) != len(chunk) {
			b.Fatal("unexpected length")
		}
	}
}

func BenchmarkUnifySSEChunkCRLF(b *testing.B) {
	chunk := []byte("data: " + strings.Repeat("x", 4096) + "\r\n\r\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		got := UnifySSEChunk(chunk)
		if len(got) != len(chunk)-2 {
			b.Fatal("unexpected length")
		}
	}
}

func BenchmarkMarshalStr(b *testing.B) {
	raw := string(bytes.Repeat([]byte("x"), 4096)) + `"quoted"`
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if MarshalStr(raw) == "" {
			b.Fatal("unexpected empty result")
		}
	}
}

func BenchmarkGetValueFromBodyResult(b *testing.B) {
	body := []byte(`{"response":{"usage":{"input_tokens":10,"output_tokens":20,"total_tokens":30}}}`)
	paths := []string{"usage.prompt_tokens", "response.usage.input_tokens"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if result := GetValueFromBodyResult(body, paths); !result.Exists() {
			b.Fatal("missing result")
		}
	}
}

func BenchmarkUnifySSEChunkNoCRLegacy(b *testing.B) {
	chunk := []byte("data: " + strings.Repeat("x", 4096) + "\n\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		got := bytes.ReplaceAll(bytes.ReplaceAll(chunk, []byte("\r\n"), []byte("\n")), []byte("\r"), []byte("\n"))
		if len(got) != len(chunk) {
			b.Fatal("unexpected length")
		}
	}
}

func BenchmarkMarshalStrLegacy(b *testing.B) {
	raw := string(bytes.Repeat([]byte("x"), 4096)) + `"quoted"`
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if legacyMarshalStr(raw) == "" {
			b.Fatal("unexpected empty result")
		}
	}
}
