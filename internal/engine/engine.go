package engine

type Engine struct {
	pieceChan chan Piece
}

func New() *Engine {
	return &Engine{}
}

func (e *Engine) Start() error {

}

func (e *Engine) Stop() error {

}
