package settings

import (
	"encoding/json"
	"fmt"
	"os"
)

const (
	settingsPath = "settings"
	settingsName = "settings.json"
)

type Settings struct {
	Env    string 	  `json:"env"`
	Server HttpServer `json:"server"`
	Db	   Db 		  `json:"db"`
}

type HttpServer struct {
	Host 					string 	`json:"host"`
	Port 					int    	`json:"port"`
	ShutdownTimeoutSecond 	int 	`json:"timeout_shutdown_second"`
}

type Db struct {
	Url               string `json:"url"`
	OpenConnection    int    `json:"open_conn"`
	MaxIdleConnection int    `json:"max_idle_conn"`
	MaxLifeTime       int    `json:"max_life_time"`
	StartDelay        int    `json:"start_delay"`
}

func Load(env string) (*Settings, error) {
	var set Settings
	path := fmt.Sprintf("%s/%s_%s", settingsPath, env, settingsName)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrLoadSettings, err)
	}

	if err := json.Unmarshal(data, &set); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrParseFile, err)
	}

	return &set, nil
}