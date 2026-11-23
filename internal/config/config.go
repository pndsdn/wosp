package config

import "os"

type config struct {
	home              string
	WospWorkspacesDir string
}

func (c config) initConfig() config {
	var home, err = os.UserHomeDir()
	if err != nil {
		os.Exit(1)
	}

	c.home = home
	c.WospWorkspacesDir = c.home + "/.workspaces/"

	return c
}

func Init() config {
	conf := config{}
	return conf.initConfig()
}
