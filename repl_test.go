package main

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	tests := []struct {
		name string
		args string
		want []string
	}{
		{
			name: "simple input",
			args: "hello world",
			want: []string{"hello", "world"},
		},
		{
			name: "input with hanging whitespace",
			args: "  hello world  ",
			want: []string{"hello", "world"},
		},
		{
			name: "input with uppercase letters",
			args: "HELLO WORLD",
			want: []string{"hello", "world"},
		},
		{
			name: "input with mixed case and whitespace",
			args: "  HeLLo WoRLD  ",
			want: []string{"hello", "world"},
		},
		{
			name: "input with multiple spaces",
			args: "hello   world",
			want: []string{"hello", "world"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cleanInput(tt.args); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("cleanInput() = %v, want %v", got, tt.want)
			}
		})
	}
}
