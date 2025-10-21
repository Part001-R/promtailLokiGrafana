package main

import (
	"fmt"
	"log"
	"runtime"

	"github.com/Part001-R/service/internal/llayers/service"
	"go.uber.org/zap"
)

func main() {

	// Захват паники
	defer func() {
		if r := recover(); r != nil {
			pc, file, line, ok := runtime.Caller(1)
			if !ok {
				pc = 0
				file = "файл не определён"
				line = 0
			}

			log.Fatalf("%s", fmt.Sprintf("<%v>, <%v>, <%v>, <%v>, <%v>",
				zap.Any("reason", r),
				zap.Stack("stacktrace"),
				zap.String("function", runtime.FuncForPC(pc).Name()),
				zap.String("file", file),
				zap.Int("line", line),
			))

		}
	}()

	// Запуск
	if err := service.App(); err != nil {

	}
}
