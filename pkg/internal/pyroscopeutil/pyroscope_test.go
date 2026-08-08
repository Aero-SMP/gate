package pyroscopeutil

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInitDisabled(t *testing.T) {
	t.Setenv("PYROSCOPE_ENABLED", "false")
	stop, err := Init()
	require.NoError(t, err)
	require.NoError(t, stop())
}

func TestInitRequiresServerAddress(t *testing.T) {
	t.Setenv("PYROSCOPE_ENABLED", "true")
	t.Setenv("PYROSCOPE_SERVER_ADDRESS", "")
	_, err := Init()
	require.EqualError(t, err, "PYROSCOPE_SERVER_ADDRESS is required when profiling is enabled")
}
