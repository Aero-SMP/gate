//go:build unix

package gate

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-logr/logr"
	"go.uber.org/zap"
)

func startVerbosityToggle(ctx context.Context, log logr.Logger, level zap.AtomicLevel, normalVerbosity int) func() {
	ctx, cancel := context.WithCancel(ctx)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGUSR1)
	go func() {
		defer signal.Stop(signals)
		for {
			select {
			case <-ctx.Done():
				return
			case <-signals:
				enabled := togglePacketTrace(level, normalVerbosity)
				log.Info("packet trace verbosity changed", "enabled", enabled, "verbosity", map[bool]int{false: normalVerbosity, true: packetTraceVerbosity}[enabled])
			}
		}
	}()
	return cancel
}
