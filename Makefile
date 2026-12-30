STEAMPIPE_INSTALL_DIR ?= ~/.steampipe
BUILD_TAGS = netgo

install:
	go build -o $(STEAMPIPE_INSTALL_DIR)/plugins/hub.steampipe.io/plugins/launchyay/skiptherest@latest/steampipe-plugin-skiptherest.plugin -tags "${BUILD_TAGS}" *.go
