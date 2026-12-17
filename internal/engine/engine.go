package engine

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/shkolz/shtorrent/internal/metainfo"
	"github.com/shkolz/shtorrent/internal/tracker"
)

type Announcer interface {
	Announce(context.Context, tracker.Request) (tracker.Response, error)
}

type EventHandler interface {
	HandleEvent([]byte)
}

type Engine struct {
	ApiRequestChan  chan []byte
	ApiResponseChan chan []byte
	Handler         EventHandler
}

type Event struct {
	EventType   string `json:"event_type"`
	TorrentHash string `json:"torrent_hash"`
}

func New() *Engine {
	return &Engine{
		// ApiRequestChan:  reqChan,
		// ApiResponseChan: resChan,
	}
}

func (e *Engine) Run() error {
	// for {
	// 	eventJson := <-e.ApiRequestChan
	// 	e.Handler.HandleEvent(eventJson)
	// }
	return nil
}

// func (e *Engine) handleEvent(eventJson []byte) {
// 	decoder := json.NewDecoder(bytes.NewReader(eventJson))

// 	var event *Event
// 	if err := decoder.Decode(event); err != nil {
// 		errResponse(err)
// 		return
// 	}

// 	switch event.EventType {
// 	case "start":
// 		hash := []byte(event.TorrentHash)
// 		if err := e.start(metainfo.InfoHash(hash[:])); err != nil {
// 			e.errResponse(err)
// 			return
// 		}
// 	case "stop":
// 		hash := []byte(event.TorrentHash)
// 		if err := e.stop(metainfo.InfoHash(hash[:])); err != nil {
// 			e.errResponse(err)
// 			return
// 		}
// 	case "stats":
// 	case "startup":
// 	}

//		eventResponse(resJson)
//	}
func (e *Engine) Start() error {
	f, err := os.Open("/home/shkolz/Downloads/[Naruto-Kun.Hu] Tougen Anki - Nikko Kegon no Taki-hen 03 [1080p].mkv.torrent")
	if err != nil {
		log.Fatalln(err)
	}

	torrent, err := metainfo.Parse(f)
	if err != nil {
		log.Fatalln(err)
	}

	announcer := tracker.NewHTTP(torrent.Announce, http.DefaultClient)
	announcer.Announce(context.Background(), tracker.NewAnnounceRequest(torrent))
	return nil
}

func (e *Engine) Stop(torrentHash metainfo.InfoHash) error {
	return nil
}

// func (e *Engine) errResponse(err error) {
// 	json.Marshal(map[string]any{
// 		"status": StatusError,
// 		"error":  err.Error(),
// 	})

// }
