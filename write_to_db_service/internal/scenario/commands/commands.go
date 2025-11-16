package commands

type WriteToDbCommands struct {
	WriteToDb WriteToDbCommandsCmdHandler
}

func NewWriteToDbCommands(writeToDb WriteToDbCommandsCmdHandler) *WriteToDbCommands {
	return &WriteToDbCommands{WriteToDb: writeToDb}
}

type WriteToDbCommand struct {
	SessionID string
	Url       string
	Headers   map[string]string
	Method    string
	Body      []byte
	Timestamp int64
}

func NewWriteToDbCommand(sessionID, url string, headers map[string]string, method string, body []byte, timestamp int64) *WriteToDbCommand {
	return &WriteToDbCommand{
		SessionID: sessionID,
		Url:       url,
		Headers:   headers,
		Method:    method,
		Body:      body,
		Timestamp: timestamp,
	}
}
