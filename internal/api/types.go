package api

type StartExecutionRequest struct {
	Chain          string `json:"chain"`
	Input          any    `json:"input"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

type StartExecutionResponse struct {
	ExecutionID string `json:"execution_id"`
	Status      string `json:"status"`
}

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type RuleValidateRequest struct {
	Content string `json:"content"`
}

type RulePublishRequest struct {
	Content    string `json:"content"`
	Author     string `json:"author"`
	ChangeNote string `json:"change_note"`
}
