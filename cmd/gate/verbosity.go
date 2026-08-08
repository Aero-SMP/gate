package gate

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const packetTraceVerbosity = 2

func togglePacketTrace(level zap.AtomicLevel, normalVerbosity int) bool {
	traceLevel := zapcore.Level(-packetTraceVerbosity)
	if level.Level() == traceLevel {
		level.SetLevel(zapcore.Level(-normalVerbosity))
		return false
	}
	level.SetLevel(traceLevel)
	return true
}
