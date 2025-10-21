package service

import "os"

type CheckReasonStop struct {
	ChCntrollerErr chan error // остановка контроллера
	SigSys         chan os.Signal
}
