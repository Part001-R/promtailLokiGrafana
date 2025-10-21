package handler

import "github.com/Part001-R/service/internal/llayers/service/actionssrv"

// Для приёма сообщения по HTTP
type NewMessageHTTPRx struct {
	Source  string `json:"source"`  // отправитель сообщения
	Message string `json:"message"` // сообщения
}

// Принятое сообщение по HTTP с сформированный номером
type NewMessageRx struct {
	Numb    string // YYYYMMDDHHMMSSsss
	Source  string
	Message string
}

type Controller struct {
	Service actionssrv.Service
}

func NewInstController(service actionssrv.Service) *Controller {
	return &Controller{
		Service: service,
	}
}
