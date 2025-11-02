package errors

import "testing"

func Test_NewError(t *testing.T) {
	err := NewError(404, "not_found", "Resource not found")
	if err.Status != 404 {
		t.Errorf("Expected status 404, got %d", err.Status)
	}
	if err.Code != "not_found" {
		t.Errorf("Expected code 'not_found', got '%s'", err.Code)
	}
	if err.Message != "Resource not found" {
		t.Errorf("Expected message 'Resource not found', got '%s'", err.Message)
	}

	if err.Error() != "Resource not found" {
		t.Errorf("Expected Error() to return 'Resource not found', got '%s'", err.Error())
	}
}
