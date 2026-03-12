// Utils package contains all the utilities common throughout the app
package utils

const (
	// StatusOk - message for ok/200 status
	StatusOk = "Ok"

	// StatusError - message for errors
	StatusError = "Error"
)

// ErrorResponse defines the json format for an error
type ErrorResponse struct {
	// Status for the error
	Status string `json:"status"`

	// Message for the error
	Message string `json:"message"`
}

// GeneralError returns an ErrorResponse with respective error message passed
func GeneralError(err error) ErrorResponse {
	return ErrorResponse{
		Status:  StatusError,
		Message: err.Error(),
	}
}
