package metainfo_test

import (
	"os"
	"testing"

	"github.com/shkolz/shtorrent/internal/metainfo"
)

func TestParse(t *testing.T) {
	f, err := os.OpenFile("testdata/debian-13.2.0-arm64-netinst.iso.torrent", os.O_RDONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		torrent *os.File
		want    struct {
			InfoHash  string
			NumPieces int
		}
	}{
		{name: "debian", torrent: f, want: struct {
			InfoHash  string
			NumPieces int
		}{
			"c24defaa5209b5730b09cc5c33f7b8b8e567c6b1",
			2946,
		},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := metainfo.Parse(test.torrent)
			if err != nil {
				t.Error(err)
			}
			if got.InfoHash.String() != test.want.InfoHash {
				t.Errorf("Name: %v, got: %v, want: %v", test.name, got, test.want)
			}
			if got.NumPieces() != test.want.NumPieces {
				t.Errorf("Name: %v, got: %v, want: %v", test.name, got.NumPieces(), test.want.NumPieces)
			}
		})
	}

}
