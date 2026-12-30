package main

import (
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"

	"github.com/LaunchYay/steampipe-plugin-skiptherest/skiptherest"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{PluginFunc: skiptherest.Plugin})
}
