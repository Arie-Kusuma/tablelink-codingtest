package formatter

type Response struct {
	Status     string      `json:"status"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
	TraceID    string      `json:"traceId,omitempty"`
	StatusCode *int        `json:"statusCodeClient,omitempty"`
	ErrorList  interface{} `json:"errorList,omitempty"`
	Metadata   interface{} `json:"metadata,omitempty"`
}

func NewSuccessResponse(status Status, data interface{}) *Response {
	return &Response{
		Status:  status.String(),
		Message: "success",
		Data:    data,
	}
}

func NewCustomSuccessResponse(status, message Status, data interface{}) *Response {
	return &Response{
		Status:  status.String(),
		Message: message.String(),
		Data:    data,
	}
}

func NewSuccessResponseWithMetadata(status Status, data interface{}, metadata interface{}) *Response {
	return &Response{
		Status:   status.String(),
		Message:  "success",
		Data:     data,
		Metadata: metadata,
	}
}

func NewErrorResponse(status Status, message string, id string) *Response {
	return &Response{
		Status:  status.String(),
		Message: message,
		TraceID: id,
	}
}

func NewErrorResponseList(status Status, message string, id string, err interface{}) *Response {
	return &Response{
		Status:    status.String(),
		Message:   message,
		TraceID:   id,
		ErrorList: err,
	}
}
