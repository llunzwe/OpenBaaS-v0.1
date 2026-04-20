package framework

import (
	"testing"
)

func TestTransformer_JSONPath(t *testing.T) {
	tr := NewTransformer()
	tests := []struct {
		name    string
		data    map[string]interface{}
		path    string
		want    interface{}
		wantErr bool
	}{
		{
			name: "simple key",
			data: map[string]interface{}{"name": "Zimra"},
			path: "name",
			want: "Zimra",
		},
		{
			name: "nested key",
			data: map[string]interface{}{"user": map[string]interface{}{"id": 42}},
			path: "user.id",
			want: 42,
		},
		{
			name:    "missing key",
			data:    map[string]interface{}{"a": 1},
			path:    "b",
			wantErr: true,
		},
		{
			name:    "nil data",
			data:    nil,
			path:    "x",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tr.JSONPath(tt.data, tt.path)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTransformer_CoerceType(t *testing.T) {
	tr := NewTransformer()
	tests := []struct {
		name       string
		value      interface{}
		targetType string
		want       interface{}
		wantErr    bool
	}{
		{name: "int from float", value: 3.14, targetType: "int", want: 3},
		{name: "float from int", value: 7, targetType: "float", want: 7.0},
		{name: "bool from string", value: "true", targetType: "bool", want: true},
		{name: "string from int", value: 99, targetType: "string", want: "99"},
		{name: "bad int", value: "abc", targetType: "int", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tr.CoerceType(tt.value, tt.targetType)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
