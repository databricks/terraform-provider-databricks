module github.com/databricks/sdk-go/modelregistry

go 1.26.0

replace github.com/databricks/sdk-go/auth => ../auth

replace github.com/databricks/sdk-go/core => ../core

replace github.com/databricks/sdk-go/options => ../options

require (
	github.com/databricks/sdk-go/auth v0.0.0-00010101000000-000000000000
	github.com/databricks/sdk-go/core v0.0.0-00010101000000-000000000000
	github.com/databricks/sdk-go/options v0.0.0-00010101000000-000000000000
)

require (
	github.com/databricks/databricks-sdk-go v0.0.0-00010101000000-000000000000 // indirect
	github.com/google/go-querystring v1.1.0 // indirect
	github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c // indirect
	golang.org/x/exp v0.0.0-20240222234643-814bf88cf225 // indirect
	golang.org/x/mod v0.30.0 // indirect
	golang.org/x/oauth2 v0.34.0 // indirect
	golang.org/x/sys v0.39.0 // indirect
	golang.org/x/text v0.32.0 // indirect
	golang.org/x/time v0.5.0 // indirect
	gopkg.in/ini.v1 v1.67.0 // indirect
)

replace github.com/databricks/databricks-sdk-go => ../../databricks-sdk-go
