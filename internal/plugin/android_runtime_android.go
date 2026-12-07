package plugin

import (
	"mygo-music/internal/androidhelpers"
	"sync"
)

var androidEnvironment struct {
	sync.Mutex
	value androidhelpers.Environment
}

func platformAndroidRuntime() (string, int, error) {
	androidEnvironment.Lock()
	defer androidEnvironment.Unlock()
	if androidEnvironment.value == nil {
		value, err := androidhelpers.NewEnvironment()
		if err != nil {
			return "", 0, err
		}
		androidEnvironment.value = value
	}
	info, err := androidEnvironment.value.Snapshot()
	return info.Directory, info.SDK, err
}
