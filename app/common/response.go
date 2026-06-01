package common

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

var ()

var (
	SUCCESS     = Response{Code: 200, Message: "success"}
	BAD_REQUEST = Response{Code: 400, Message: "Bad Request"}
)
