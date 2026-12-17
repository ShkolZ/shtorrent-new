package api

import (
	"context"

	"github.com/shkolz/shtorrent/internal/metainfo"
)

type Controller interface {
	Start(ctx context.Context, ih metainfo.InfoHash) error
	Stop(ctx context.Context, ih metainfo.InfoHash) error
	Stats(ih metainfo.InfoHash) (engine.Stats, error)
}

type Request struct {
	Type        string `json:"type"`
	TorrentHash string `json:"torrent_hash"`
}

type Response struct {
}
