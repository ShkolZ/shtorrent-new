package metainfo

import (
	"crypto/sha1"
	"encoding/hex"
	"io"

	"github.com/zeebo/bencode"
)

type wireInfo struct {
	Name        string `bencode:"name"`
	Length      int    `bencode:"length"`
	PieceLength int    `bencode:"piece length"`
	Pieces      []byte `bencode:"pieces"`
}

type torrent struct {
	Announce string             `bencode:"announce"`
	RawInfo  bencode.RawMessage `bencode:"info"`
}

type InfoHash [20]byte

func (h *InfoHash) String() string {
	return hex.EncodeToString(h[:])
}

type Torrent struct {
	Name        string
	Announce    string
	Length      int
	PieceLength int
	InfoHash    InfoHash
}

func (t *Torrent) NumPieces() int {
	if t.Length%t.PieceLength > 0 {
		return (t.Length / t.PieceLength) + 1
	}
	return t.Length / t.PieceLength
}

func (t *Torrent) PieceSize(i int) int {
	if i == t.NumPieces()-1 {
		res := t.Length % t.PieceLength
		if res == 0 {
			return t.PieceLength
		}
		return res
	}
	return t.PieceLength
}

func Parse(r io.Reader) (*Torrent, error) {
	torrent := &torrent{}
	err := bencode.NewDecoder(r).Decode(torrent)
	if err != nil {
		return nil, err
	}

	hash := sha1.Sum(torrent.RawInfo)

	info := &wireInfo{}
	err = bencode.DecodeBytes(torrent.RawInfo, info)
	if err != nil {
		return nil, err
	}

	return &Torrent{
		Name:        info.Name,
		Announce:    torrent.Announce,
		Length:      info.Length,
		PieceLength: info.PieceLength,
		InfoHash:    hash,
	}, nil
}
