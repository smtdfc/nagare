module github.com/smtdfc/nagare/cli

go 1.27.4

require (
	github.com/smtdfc/nagare/pkgs/plugin/builder v0.0.0
	github.com/smtdfc/nagare/pkgs/security v0.0.0-20261115224324-89c7489f2a4b
	github.com/spf13/cobra v1.10.2
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/danieljoos/wincred v1.2.3 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/smtdfc/nagare/pkgs/helpers v0.0.0-20261115224324-89c7489f2a4b // indirect
	github.com/smtdfc/nagare/pkgs/paths v0.0.0-20261115224324-89c7489f2a4b // indirect
	github.com/smtdfc/nagare/pkgs/plugin/metadata v0.0.0-20261115224324-89c7489f2a4b // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/zalando/go-keyring v0.2.8 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/sys v0.49.0 // indirect
)

replace github.com/smtdfc/nagare/pkgs/plugin/builder => ../pkgs/plugin/builder
