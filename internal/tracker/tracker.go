package tracker

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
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

func NewAnnounceRequest(torrent *metainfo.Torrent) Request {
	peerId := []byte("01234567890123456789")

	return Request{
		InfoHash:   torrent.InfoHash,
		PeerId:     [20]byte(peerId),
		Port:       42069,
		Uploaded:   0,
		Downloaded: 0,
		Left:       0,
	}
}

func escapeBytes(b []byte) string {
	const hexDigits = "0123456789ABCDEF"
	var sb strings.Builder
	for _, c := range b {
		if 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' ||
			c == '-' || c == '.' || c == '_' || c == '~' {
			sb.WriteByte(c)
		} else {
			sb.WriteByte('%')
			sb.WriteByte(hexDigits[c>>4])
			sb.WriteByte(hexDigits[c&0x0F])
		}
	}
	return sb.String()
}

func (h *HTTPClient) Announce(ctx context.Context, req Request) (Response, error) {
	query := fmt.Sprintf("info_hash=%v&peer_id=%v&port=%v&uploaded=%v&downloaded=%v&left=%v",
		escapeBytes(req.InfoHash[:]), url.PathEscape(string(req.PeerId[:])), req.Port, req.Uploaded, req.Downloaded, req.Left)
	reqUrl := fmt.Sprintf("%s?%s", h.url, query)

	timeoutCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	fmt.Println(reqUrl)

	reqWithTimeout, err := http.NewRequestWithContext(timeoutCtx, "GET", reqUrl, nil)
	if err != nil {
		log.Fatalln(err)
	}
	res, err := h.http.Do(reqWithTimeout)
	if err != nil {
		fmt.Println("timeout")
		return Response{}, err
	}
	defer res.Body.Close()

	resMap := make(map[string]any)
	bencode.NewDecoder(res.Body).Decode(&resMap)
	fmt.Println(string(resMap["peers"]))
	fmt.Println(resMap)

	return Response{}, nil
}
