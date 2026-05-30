package worker

import (
	"log/slog"
	"runtime/debug"

	"github.com/angelsinghal/logsense/internal/metrics"
)

func RunWithRecovery(logger *slog.Logger, workerName string, fn func()) {
	if logger == nil {
		logger = slog.Default()
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			metrics.WorkerPanicsTotal.Add(1)
			logger.Error("worker panic recovered",
				"worker", workerName,
				"panic", recovered,
				"stack", string(debug.Stack()),
			)
		}
	}()

	fn()
}
