package engine_test

import (
	"fmt"
	"testing"

	"github.com/shkolz/shtorrent/internal/engine"
)

// func TestErrResponse(t *testing.T) {
// 	tests :=
// }

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		argument string
	}{
		{"basic", "/home/shkolz/Downloads/0F36C10B9452115C303E9C6BA3208560C5D182F8.torrent"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			eng := engine.New()
			eng.Start()
			fmt.Println("finishd")
		})
	}
}
