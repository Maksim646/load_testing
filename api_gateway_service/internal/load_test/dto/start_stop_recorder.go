package dto

import (
	"fmt"
)

var (
	SessionAlreadyExistsError = fmt.Errorf("session already exists")
	SessionNotExistsError     = fmt.Errorf("session not exists")

	FailedToStartProxyError = fmt.Errorf("failed to start proxy")

	RecorderStopped = "recorder stopped"

	SessionIdRequiredError = fmt.Errorf("session_id required")

	StopRecorderCtx = "recorder.stopRecorder"
)

type RecorderSession struct {
	SessionID string
	Host      string
	Port      int
}

type StartRecorderResponseDto struct {
	SessionID string
}

type StopRecorderRequestDto struct {
	SessionID string `json:"session_id" example:"sess-abc123"`
}
