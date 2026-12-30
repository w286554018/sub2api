package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestForwardUsesNormalizedReplayInput(t *testing.T) {
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"id":"resp_test","model":"gpt-5.6-sol","output":[],"usage":{"input_tokens":1,"output_tokens":1}}`)),
	}}
	svc := newOpenAIImageGenerationControlTestService(upstream)
	c, _ := newOpenAIImageGenerationControlTestContext(true, "codex_cli_rs/0.144.1")
	account := newOpenAIImageGenerationControlTestAccount()
	account.Extra = map[string]any{"openai_passthrough": true}
	body := []byte(`{"model":"gpt-5.6-sol","store":false,"parallel_tool_calls":true,"input":[
		{"type":"reasoning","id":"rs_previous","summary":[]},
		{"type":"message","id":"item_old","role":"user","content":"continue"}],"stream":false}`)
	_, err := svc.Forward(context.Background(), c, account, body)
	require.NoError(t, err)
	require.True(t, gjson.ValidBytes(upstream.lastBody))
	require.JSONEq(t, `[{"type":"message","role":"user","content":"continue"}]`, gjson.GetBytes(upstream.lastBody, "input").Raw)
	require.False(t, gjson.GetBytes(upstream.lastBody, "parallel_tool_calls").Exists())
	require.Equal(t, "false", gjson.GetBytes(upstream.lastBody, "stream").Raw)
}
