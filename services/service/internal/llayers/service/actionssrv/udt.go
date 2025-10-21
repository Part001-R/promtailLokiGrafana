package actionssrv

import "github.com/Part001-R/service/internal/llayers/adapter/postgres/actionspg"

type ServiceConf struct {
	AdptPG actionspg.Postgres
}

type AddNewMessage interface {
	AddNewMessage(nm NewMessage) error
}

type Service interface {
	AddNewMessage
}

func NewInstService(adptPG actionspg.Postgres) Service {
	return &ServiceConf{
		AdptPG: adptPG,
	}
}
