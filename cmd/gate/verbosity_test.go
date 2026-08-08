package gate

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestTogglePacketTrace(t *testing.T) {
	level := zap.NewAtomicLevelAt(zapcore.InfoLevel)

	require.True(t, togglePacketTrace(level, 0))
	require.Equal(t, zapcore.Level(-packetTraceVerbosity), level.Level())

	require.False(t, togglePacketTrace(level, 0))
	require.Equal(t, zapcore.InfoLevel, level.Level())
}
