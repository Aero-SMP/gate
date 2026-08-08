package pyroscopeutil

import (
	"fmt"
	"os"

	"github.com/grafana/pyroscope-go"
)

const defaultApplicationName = "gate"

// Init starts continuous profiling when PYROSCOPE_ENABLED is true.
func Init() (stop func() error, err error) {
	if os.Getenv("PYROSCOPE_ENABLED") != "true" {
		return func() error { return nil }, nil
	}

	serverAddress := os.Getenv("PYROSCOPE_SERVER_ADDRESS")
	if serverAddress == "" {
		return nil, fmt.Errorf("PYROSCOPE_SERVER_ADDRESS is required when profiling is enabled")
	}
	applicationName := os.Getenv("PYROSCOPE_APPLICATION_NAME")
	if applicationName == "" {
		applicationName = defaultApplicationName
	}

	profiler, err := pyroscope.Start(pyroscope.Config{
		ApplicationName: applicationName,
		ServerAddress:   serverAddress,
		Logger:          nil,
		Tags: map[string]string{
			"deployment_environment": os.Getenv("PYROSCOPE_DEPLOYMENT_ENVIRONMENT"),
			"service_instance_id":    os.Getenv("PYROSCOPE_SERVICE_INSTANCE_ID"),
		},
		ProfileTypes: []pyroscope.ProfileType{
			pyroscope.ProfileCPU,
			pyroscope.ProfileAllocObjects,
			pyroscope.ProfileAllocSpace,
			pyroscope.ProfileInuseObjects,
			pyroscope.ProfileInuseSpace,
			pyroscope.ProfileGoroutines,
		},
		// Avoid profiler-triggered stop-the-world collections on the proxy path.
		DisableGCRuns: true,
	})
	if err != nil {
		return nil, err
	}
	return profiler.Stop, nil
}
