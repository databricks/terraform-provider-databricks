---
subcategory: "Unity Catalog"
---
# databricks_connection (Resource)

[API Documentation](https://docs.databricks.com/api/workspace/connections)

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

-> **Note** Write-Only argument `options_wo` is available to supply sensitive options (such as `password`, `client_secret`, private keys or certificates) without storing them in the Terraform state. Write-Only arguments are supported in HashiCorp Terraform 1.11.0 and later. [Learn more](https://developer.hashicorp.com/terraform/language/manage-sensitive-data/ephemeral#write-only-arguments).

Lakehouse Federation is the query federation platform for Databricks. Databricks uses Unity Catalog to manage query federation. To make a dataset available for read-only querying using Lakehouse Federation, you create the following:

- A connection, a securable object in Unity Catalog that specifies a path and credentials for accessing an external database system.
- A foreign [catalog](catalog.md)

This resource manages connections in Unity Catalog. Please note that an OAuth U2M connection that needs a user to sign in when it is created is not supported, as that sign-in requires user interaction. A connection whose users each sign in the first time they use it doesn't need that sign-in at creation, for example an `HTTP` connection with OAuth User-to-Machine Per User or Dynamic Client Registration, as [Connect to external HTTP services](https://docs.databricks.com/aws/en/query-federation/http) describes.

## Example Usage

Create a connection to a MySQL database

```hcl
resource "databricks_connection" "mysql" {
  name            = "mysql_connection"
  connection_type = "MYSQL"
  comment         = "this is a connection to mysql db"
  options = {
    host     = "test.mysql.database.azure.com"
    port     = "3306"
    user     = "user"
    password = "password"
  }
  properties = {
    purpose = "testing"
  }
}
```

Create a connection to a BigQuery database

```hcl
resource "databricks_connection" "bigquery" {
  name            = "bq_connection"
  connection_type = "BIGQUERY"
  comment         = "this is a connection to BQ"
  options = {
    GoogleServiceAccountKeyJson = jsonencode({
      "type" : "service_account",
      "project_id" : "PROJECT_ID",
      "private_key_id" : "KEY_ID",
      "private_key" : "PEM_ENCODED_PRIVATE_KEY",
      "client_email" : "SERVICE_ACCOUNT_EMAIL",
      "client_id" : "CLIENT_ID",
      "auth_uri" : "https://accounts.google.com/o/oauth2/auth",
      "token_uri" : "https://accounts.google.com/o/oauth2/token",
      "auth_provider_x509_cert_url" : "https://www.googleapis.com/oauth2/v1/certs",
      "client_x509_cert_url" : "https://www.googleapis.com/robot/v1/metadata/x509/SERVICE_ACCOUNT_EMAIL",
      "universe_domain" : "googleapis.com"
    })
  }
  properties = {
    purpose = "testing"
  }
}
```

Create a connection to builtin Hive Metastore

```hcl
resource "databricks_connection" "hms" {
  name            = "hms-builtin"
  connection_type = "HIVE_METASTORE"
  comment         = "This is a connection to builtin HMS"
  options = {
    builtin = "true"
  }
}
```

Create a HTTP connection with bearer token

```hcl
resource "databricks_connection" "http_bearer" {
  name            = "http_bearer"
  connection_type = "HTTP"
  comment         = "This is a connection to a HTTP service"
  options = {
    host         = "https://example.com"
    port         = "8433"
    base_path    = "/api/"
    bearer_token = "bearer_token"
  }
}
```

Create a HTTP connection with OAuth M2M

```hcl
resource "databricks_connection" "http_oauth" {
  name            = "http_oauth"
  connection_type = "HTTP"
  comment         = "This is a connection to a HTTP service"
  options = {
    host           = "https://example.com"
    port           = "8433"
    base_path      = "/api/"
    client_id      = "client_id"
    client_secret  = "client_secret"
    oauth_scope    = "channels:read channels:history chat:write"
    token_endpoint = "https://authorization-server.com/oauth/token"
  }
}
```

Create a PowerBI connection with OAuth M2M

```hcl
resource "databricks_connection" "pbi" {
  name            = "test-pbi"
  connection_type = "POWER_BI"
  options = {
    authorization_endpoint = "https://login.microsoftonline.com/{tenant}/oauth2/v2.0/authorize"
    client_id              = "client_id"
    client_secret          = "client_secret"
  }
}
```

Create a schema-level connection inside a Unity Catalog schema by setting `parent`

```hcl
resource "databricks_connection" "schema_scoped" {
  name            = "my_conn"
  connection_type = "HTTP"
  parent          = "schemas/main.default"
  comment         = "This is a schema-level connection"
  options = {
    host         = "https://example.com"
    port         = "8433"
    base_path    = "/api/"
    bearer_token = "bearer_token"
  }
}
```

Create a connection to a MySQL database without storing credentials in the Terraform state

```hcl
resource "databricks_connection" "mysql" {
  name            = "mysql_connection"
  connection_type = "MYSQL"
  options = {
    host = "test.mysql.database.azure.com"
    port = "3306"
  }
  options_wo = jsonencode({
    user     = var.mysql_user
    password = var.mysql_password
  })
  options_wo_version = 1
}
```

Create a Kafka connection using mTLS, with the client private key and other credentials read from an ephemeral resource, so they are never stored in the plan or state. For Kafka connections, see [Create a Kafka connection](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/kafka-connection)

```hcl
ephemeral "aws_secretsmanager_secret_version" "kafka" {
  secret_id = "kafka-mtls-client"
}

locals {
  kafka = jsondecode(ephemeral.aws_secretsmanager_secret_version.kafka.secret_string)
}

resource "databricks_connection" "kafka" {
  name            = "kafka_connection"
  connection_type = "KAFKA"
  options = {
    bootstrap_servers   = "broker1:9093,broker2:9093"
    schema_registry_url = "https://schema-registry.example.com"
  }
  options_wo = jsonencode({
    ssl_keystore_key               = local.kafka.client_private_key
    ssl_key_password               = local.kafka.client_private_key_passphrase
    ssl_keystore_certificate_chain = local.kafka.client_certificate_chain
    ssl_truststore_certificates    = local.kafka.ca_certificates
    schema_registry_api_key        = local.kafka.schema_registry_api_key
    schema_registry_api_secret     = local.kafka.schema_registry_api_secret
  })
  options_wo_version = 1
}
```

Create an SFTP connection with a write-only private key and passphrase. For SFTP connections, see [Ingest files from SFTP servers](https://docs.databricks.com/aws/en/ingestion/sftp)

```hcl
resource "databricks_connection" "sftp" {
  name            = "sftp_connection"
  connection_type = "SFTP"
  options = {
    host = "sftp.example.com"
    port = "22"
  }
  options_wo = jsonencode({
    user               = var.sftp_user
    pem_private_key    = var.sftp_private_key
    pem_key_passphrase = var.sftp_private_key_passphrase
  })
  options_wo_version = 1
}
```

Create a MySQL connection that reads its password from an existing Unity Catalog secret

```hcl
resource "databricks_connection" "mysql_with_secret" {
  name            = "mysql_connection"
  connection_type = "MYSQL"
  options = {
    host     = "test.mysql.database.azure.com"
    port     = "3306"
    user     = "user"
    password = "{{secrets/main.default.mysql_password}}"
  }
}
```

The connection creator and owner need the `READ_SECRET` privilege on every referenced secret.

Create a connection to Microsoft Fabric OneLake, as [Enable OneLake catalog federation](https://learn.microsoft.com/azure/databricks/query-federation/onelake) describes. `workspace` is the Fabric workspace ID, and `credential` is the name of a Unity Catalog [storage credential](storage_credential.md) that uses an Azure managed identity or an Azure service principal

```hcl
resource "databricks_storage_credential" "onelake" {
  name = "onelake_credential"
  azure_managed_identity {
    access_connector_id = var.access_connector_id
  }
}

resource "databricks_connection" "onelake" {
  name            = "onelake_connection"
  connection_type = "ONELAKE"
  options = {
    workspace  = "00000000-0000-0000-0000-000000000000"
    credential = databricks_storage_credential.onelake.name
  }
}
```

Create a SharePoint connection with OAuth M2M, using the client secret of a Microsoft Entra ID application, as [Configure OAuth M2M for SharePoint ingestion](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/sharepoint-source-setup-m2m) and [Create a SharePoint connection](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/sharepoint-connection) describe

```hcl
resource "databricks_connection" "sharepoint_m2m" {
  name            = "sharepoint_m2m"
  connection_type = "SHAREPOINT"
  options = {
    tenant_id = "00000000-0000-0000-0000-000000000000"
    client_id = "00000000-0000-0000-0000-000000000000"
    domain    = "https://example.sharepoint.com"
  }
  options_wo = jsonencode({
    client_secret = var.sharepoint_client_secret
  })
  options_wo_version = 1
}
```

Create a SharePoint connection with an OAuth refresh token, as [Configure manual token refresh authentication for Microsoft SharePoint ingestion](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/sharepoint-source-setup-refresh-token) and [Create a SharePoint connection](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/sharepoint-connection) describe

```hcl
resource "databricks_connection" "sharepoint_refresh_token" {
  name            = "sharepoint_refresh_token"
  connection_type = "SHAREPOINT"
  options = {
    tenant_id = "00000000-0000-0000-0000-000000000000"
    client_id = "00000000-0000-0000-0000-000000000000"
  }
  options_wo = jsonencode({
    client_secret = var.sharepoint_client_secret
    refresh_token = var.sharepoint_refresh_token
  })
  options_wo_version = 1
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) Name of the connection.
- `parent` - (Optional) Parent schema of a schema-level connection, in the format `schemas/{catalog}.{schema}`. When set, the connection is created inside that schema and its `full_name` becomes `{catalog}.{schema}.{name}`; when omitted, the connection is metastore-level. Change forces creation of a new resource.
- `connection_type` - (Required) The type of connection. Possible values include: `AWS_SECRETS_MANAGER`, `AZURE_KEY_VAULT`, `BIGQUERY`, `CONFLUENCE`, `DATABRICKS`, `DBT_PLATFORM`, `DYNAMICS365`, `GA4_RAW_DATA`, `GCP_SECRET_MANAGER`, `GITHUB`, `GLUE`, `GOOGLE_ADS`, `GOOGLE_CLOUD_LAKEHOUSE`, `HIVE_METASTORE`, `HTTP`, `HUBSPOT`, `JDBC`, `KAFKA`, `KINESIS`, `META_MARKETING`, `MYSQL`, `NETSUITE`, `ONELAKE`, `ORACLE`, `OUTLOOK`, `PALANTIR`, `POSTGRESQL`, `POWER_BI`, `REDSHIFT`, `SALESFORCE`, `SALESFORCE_DATA_CLOUD`, `SALESFORCE_DATA_CLOUD_FILE_SHARING`, `SERVICENOW`, `SFTP`, `SHAREPOINT`, `SMARTSHEET`, `SNOWFLAKE`, `SQLDW`, `SQLSERVER`, `TERADATA`, `TIKTOK_ADS`, `WORKDAY_DATA_CONNECT`, `WORKDAY_RAAS`, and `ZENDESK`. For the kinds of connections and the pages that describe each, see [Unity Catalog connections](https://docs.databricks.com/aws/en/connect/uc-connections). The `connection_type` field of [Create a connection](https://docs.databricks.com/api/uc-connections/v1/create-connection) in the REST API reference lists many of these values. These pages describe connections of some of the types: [AWS Secrets Manager secrets in Unity Catalog](https://docs.databricks.com/aws/en/security/secrets/external-secrets) for `AWS_SECRETS_MANAGER`, [Azure Key Vault secrets in Unity Catalog](https://learn.microsoft.com/azure/databricks/security/secrets/external-secrets) for `AZURE_KEY_VAULT`, [dbt platform task for jobs](https://docs.databricks.com/aws/en/jobs/tasks/dbt-platform) for `DBT_PLATFORM`, [Configure data source for Microsoft Dynamics 365 ingestion](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/d365-source-setup) for `DYNAMICS365`, [Google Cloud Secret Manager secrets in Unity Catalog](https://docs.databricks.com/gcp/en/security/secrets/external-secrets) for `GCP_SECRET_MANAGER`, [Google Ads connector](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/google-ads) for `GOOGLE_ADS`, [Enable Google Cloud Lakehouse catalog federation](https://docs.databricks.com/gcp/en/query-federation/google-cloud-lakehouse) for `GOOGLE_CLOUD_LAKEHOUSE`, [JDBC connection](https://docs.databricks.com/aws/en/connect/jdbc-connection) for `JDBC`, the Kinesis [Authentication](https://docs.databricks.com/aws/en/connect/streaming/kinesis/authentication) page for `KINESIS`, [Create a NetSuite connection](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/netsuite-connection) for `NETSUITE`, [Palantir Foundry catalog federation](https://docs.databricks.com/aws/en/query-federation/palantir-foundry) for `PALANTIR`, [Lakehouse Federation for Salesforce Data 360 File Sharing](https://docs.databricks.com/aws/en/query-federation/salesforce-data-cloud-file-sharing) for `SALESFORCE_DATA_CLOUD_FILE_SHARING`, [TikTok Ads connector](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/tiktok-ads) for `TIKTOK_ADS`, and [Workday Data Connect catalog federation](https://docs.databricks.com/aws/en/query-federation/workday-data-connect) for `WORKDAY_DATA_CONNECT`. This resource can't create a connection whose only authentication option is browser-based OAuth (U2M), such as a Google Ads or TikTok Ads connection. The note in [Create connections programmatically](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/#create-connections-programmatically) lists those connectors. Change forces creation of a new resource.
- `options` - (Required) A map of key-value properties attached to the securable. The keys it takes depend on the connection type and the authentication method, e.g. `host`, `port`, `user`, `password`, `authorization_endpoint`, `client_id`, `client_secret`, or `GoogleServiceAccountKeyJson`. A whole value in the form `{{secrets/<catalog>.<schema>.<secret>}}` references a Unity Catalog secret. For the options of each connector and authentication method, see that connector's page in the Databricks documentation, for example the pages that [Connect to external databases and catalogs](https://docs.databricks.com/aws/en/query-federation/) links for query and catalog federation, the pages that [Connect to managed ingestion sources](https://docs.databricks.com/aws/en/connect/managed-ingestion) and [Lakeflow Connect connector concepts](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/) link for Lakeflow Connect, [Connect to external HTTP services](https://docs.databricks.com/aws/en/query-federation/http) for `HTTP`, and [Create a Power BI connection in Unity Catalog for orchestration](https://learn.microsoft.com/azure/databricks/partners/bi/power-bi/uc-connect) for `POWER_BI`. This field is sensitive.
- `options_wo` - (Optional) Write-only, JSON-encoded map of credential options (use `jsonencode()`) that are merged into `options` when the connection is created or updated, but never stored in the Terraform state. Supported keys are `user`, `password`, `personalAccessToken`, `access_token`, `client_secret`, `pem_private_key`, `pem_key_passphrase`, `OAuthPvtKey`, `GoogleServiceAccountKeyJson`, `bearer_token`, `ssl_keystore_key`, `ssl_key_password`, `schema_registry_api_secret`, plus any key ending in `password`, `passphrase`, `secret`, `token`, `api_key`, `private_key`, `ssl_key`, `keystore_key`, `certificate`, `certificates` or `certificate_chain` (case-insensitive), e.g. `client_private_key`, `userProvidedServerCertificate` or `ssl_keystore_certificate_chain`. Other options, such as `host`, `token_endpoint` or `trustServerCertificate`, must be set in `options`. A key can't be set in both `options` and `options_wo`. Requires Terraform 1.11.0 or later and must be used together with `options_wo_version`.

  ~> Terraform can't detect changes made outside of Terraform to options set in `options_wo`, as their values aren't stored in the state. Changing `options_wo` alone doesn't show up in the plan either: increment `options_wo_version` to apply it.

  `options_wo` doesn't accept `service_account_json`, `client_certificate_pem` or `client_private_key_pem`, so set these keys in `options`, where Terraform stores their values in the state. To keep a SharePoint private key out of the state, set `client_private_key_pem` to a `{{secrets/...}}` reference, which [Create a SharePoint connection](https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/sharepoint-connection) allows. When the API response leaves out a credential key set in `options` that `options_wo` doesn't list by name above (from `user` to `schema_registry_api_secret`), such as `client_private_key_pem`, a plan after a refresh can show a change to `options`.
- `options_wo_version` - (Optional) Use together with `options_wo` to trigger an update. Increment this value (starting at 1) when an update to `options_wo` is required.
- `comment` - (Optional) User-provided free-form text description. Change forces creation of a new resource.
- `environment_settings` - (Optional) Connection environment settings. This block consists of the following fields:
  - `environment_version` - Environment version.
  - `java_dependencies` - List of Java dependencies.
- `owner` - (Optional) Username of current owner of the connection.
- `properties` - (Optional) A map of key-value properties attached to the securable. Change forces creation of a new resource.
- `read_only` - (Optional) If the connection is read only. Change forces creation of a new resource.
- `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  - `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

- `id` - ID of this connection, in the form `<metastore_id>|<full_name>`. For a metastore-level connection `full_name` is the connection `name`; for a schema-level connection (`parent` set) it is `<catalog>.<schema>.<name>`.
- `connection_id` - Unique identifier of the Connection.
- `created_at` - Time at which this connection was created, in epoch milliseconds.
- `created_by` - Username of connection creator.
- `credential_type` - The type of credential.
- `full_name` - Full name of connection.
- `metastore_id` - Unique identifier of parent metastore.
- `provisioning_info` - Status of an asynchronously provisioned resource. This block consists of the following fields:
  - `state` - The provisioning state of the resource. Possible values are: `ACTIVE`, `DEGRADED`, `DELETING`, `FAILED`, `PROVISIONING`, or `UPDATING`.
- `securable_type` - Securable type.
- `updated_at` - Time at which this connection was updated, in epoch milliseconds.
- `updated_by` - Username of user who last modified connection.
- `url` - URL of the remote data source, extracted from options.

## Import

This resource can be imported by `id`, which is `<metastore_id>|<full_name>`. For a metastore-level connection `full_name` is the connection name; for a schema-level connection it is `<catalog>.<schema>.<name>`:

```hcl
import {
  to = databricks_connection.this
  id = "<metastore_id>|<full_name>"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
terraform import databricks_connection.this "<metastore_id>|<full_name>"
```
