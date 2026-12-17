package handler

import (
	"bytes"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// Keep ordinary tool results and tool declarations on the zero-allocation path.
func mayContainCodexLegacyContext(body []byte) bool {
	if !service.JSONMayEscapePlainASCII(body) &&
		(!bytes.Contains(body, []byte("function_call_output")) || !bytes.Contains(body, []byte("agent"))) {
		return false
	}
	return service.ResponsesInputHasAgentFunctionCallOutput(body)
}
