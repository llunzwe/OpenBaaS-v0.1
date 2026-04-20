package framework

import (
	"testing"
	"time"
)

func TestValidator_SanitizeSQL(t *testing.T) {
	v := NewValidator(24 * time.Hour)
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "no quote", input: "SELECT * FROM users", want: "SELECT * FROM users"},
		{name: "single quote", input: "O'Reilly", want: "O''Reilly"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := v.SanitizeSQL(tt.input)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidator_MaskPII(t *testing.T) {
	v := NewValidator(24 * time.Hour)
	data := map[string]interface{}{"name": "John", "password": "secret123"}
	got := v.MaskPII(data, []string{"password"})
	if got["password"] != "***MASKED***" {
		t.Errorf("password = %v, want masked", got["password"])
	}
	if got["name"] != "John" {
		t.Errorf("name = %v, want John", got["name"])
	}
}

func TestValidator_DetectPII(t *testing.T) {
	v := NewValidator(24 * time.Hour)
	data := map[string]interface{}{"email": "a@b.com", "age": 30}
	found := v.DetectPII(data)
	if len(found) != 1 || found[0] != "email" {
		t.Errorf("found %v, want [email]", found)
	}
}

func TestValidator_PreventPathTraversal(t *testing.T) {
	v := NewValidator(24 * time.Hour)
	_, err := v.PreventPathTraversal("../../../etc/passwd")
	if err == nil {
		t.Error("expected error for path traversal")
	}
	got, err := v.PreventPathTraversal("safe/path/file.txt")
	if err != nil || got != "safe/path/file.txt" {
		t.Errorf("unexpected result %q, err %v", got, err)
	}
}
