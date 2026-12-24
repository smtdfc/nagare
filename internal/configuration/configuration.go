package configuration

import (
	"os"
	"path/filepath"
	"runtime"
)

type Configuration struct {
	DataDir             string
	Port                string
	Host                string
	AllowOrigins        []string
	AgentPoolSize       int
	IPCSocket           string
	EnableToolPromotion bool
}

var DefaultConfiguration = Configuration{}

func init() {
	var userHomeDir, _ = os.UserHomeDir()
	DefaultConfiguration.DataDir = filepath.Join(userHomeDir, ".nagare")
	DefaultConfiguration.Host = "127.0.0.1"
	DefaultConfiguration.Port = "9832"
	DefaultConfiguration.AllowOrigins = []string{"*"}
	DefaultConfiguration.AgentPoolSize = 20
	if runtime.GOOS == "windows" {
		DefaultConfiguration.IPCSocket = `\\.\pipe\nagare`
	} else {
		DefaultConfiguration.IPCSocket = filepath.Join(DefaultConfiguration.DataDir, "nagare.sock")
	}

}
