//go:build !unix

package gate

import (
	"context"

	"github.com/go-logr/logr"
	"go.uber.org/zap"
)

func startVerbosityToggle(_ context.Context, _ logr.Logger, _ zap.AtomicLevel, _ int) func() {
	return func() {}
}
