package errors

type Error struct {
	Status  int
	Message string
	Code    string
}

func NewError(status int, code string, message string) Error {
	return Error{
		Status:  status,
		Message: message,
		Code:    code,
	}
}

func (e *Error) Error() string {
	return e.Message
}
