package models

type Request struct {
	SessionID string
	Url       string
	Headers   map[string]string
	Method    string
	Body      []byte
	Timestamp int64
}
