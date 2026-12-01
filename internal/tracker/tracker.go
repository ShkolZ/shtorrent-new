package tracker

import (
	"context"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	"github.com/shkolz/shtorrent/internal/metainfo"
	"github.com/zeebo/bencode"
)

type Request struct {
	InfoHash   metainfo.InfoHash
	PeerId     [20]byte
	Port       uint16
	Uploaded   int64
	Downloaded int64
	Left       int64
}

type Response struct {
	Interval time.Duration
	Peers    []netip.AddrPort
}

type HTTPClient struct {
	url  string
	http *http.Client
}

func NewHTTP(announceURL string, c *http.Client) *HTTPClient {
	return &HTTPClient{announceURL, c}
}

func (h *HTTPClient) Announce(ctx context.Context, req Request) (Response, error) {

	query := fmt.Sprintf("?info_hash=%v&peer_id=%v&port=%v&uploaded=%v&downloaded=%v&left=%v",
		url.PathEscape(req.InfoHash.String()), url.PathEscape(string(req.PeerId[:])), req.Port, req.Uploaded, req.Downloaded, req.Left)
	reqUrl, err := url.JoinPath(h.url, query)
	if err != nil {
		return Response{}, err
	}

	res, err := h.http.Get(reqUrl)
	if err != nil {
		return Response{}, err
	}
	defer res.Body.Close()

	resMap := make(map[string]any)
	bencode.NewDecoder(res.Body).Decode(&resMap)

}
