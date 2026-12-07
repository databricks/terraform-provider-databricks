module github.com/databricks/sdk-go/core

go 1.26.0

require (
	github.com/google/go-cmp v0.7.0
	gopkg.in/ini.v1 v1.67.0
)

require github.com/stretchr/testify v1.11.1 // indirect

replace github.com/databricks/databricks-sdk-go => ../../databricks-sdk-go
