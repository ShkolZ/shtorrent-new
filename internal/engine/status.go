package engine

type status string

const (
	StatusStarting status = "starting"
	StatusStopping status = "stopping"
	StatusStopped  status = "stopped"
	StatusError    status = "error"
)
