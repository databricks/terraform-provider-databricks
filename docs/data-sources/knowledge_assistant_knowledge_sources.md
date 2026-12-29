---
subcategory: "Agent Bricks"
---
# databricks_knowledge_assistant_knowledge_sources Data Source
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/knowledgeassistants)



## Example Usage


## Arguments
The following arguments are supported:
* `parent` (string, required) - Parent resource to list from.
  Format: knowledge-assistants/{knowledge_assistant_id}
* `page_size` (integer, optional) - The maximum number of knowledge sources to return.
  If unspecified, at most 100 knowledge sources will be returned.
  The maximum value is 100; values above 100 will be coerced to 100
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.


## Attributes
This data source exports a single attribute, `knowledge_sources`. It is a list of resources, each with the following attributes:
* `create_time` (string) - Timestamp when this knowledge source was created
* `description` (string) - Description of the knowledge source.
  Required when creating a Knowledge Source.
  When updating a Knowledge Source, optional unless included in update_mask
* `display_name` (string) - Human-readable display name of the knowledge source.
  Required when creating a Knowledge Source.
  When updating a Knowledge Source, optional unless included in update_mask
* `file_table` (FileTableSpec) - Specification for a Unity Catalog table that contains file content
* `files` (FilesSpec) - Specification for a Unity Catalog volume path that contains files
* `id` (string) - The ID of the knowledge source. It is the last segment of `name`
* `index` (IndexSpec) - Specification for a Vector Search index source
* `knowledge_cutoff_time` (string) - The ingestion cutoff: the timestamp through which content in this knowledge source has
  been ingested. The server sets this field as ingestion progresses; it is not the time
  the source was created
* `name` (string) - Full resource name:
  knowledge-assistants/{knowledge_assistant_id}/knowledge-sources/{knowledge_source_id}
* `source_type` (string) - The type of the source: "index", "files", or "file_table".
  It must match the spec field that is set in the same request.
  Required when creating a Knowledge Source.
  When updating a Knowledge Source, this field is ignored
* `state` (string) - The ingestion state of the knowledge source.
  The server sets this field as it ingests the source's content. Possible values are: `FAILED_UPDATE`, `UPDATED`, `UPDATING`

### FileTableSpec
* `file_col` (string) - The name of the column containing BINARY file content to be indexed
* `table_name` (string) - Full UC name of the table, in the format of {CATALOG}.{SCHEMA}.{TABLE_NAME}

### FilesSpec
* `path` (string) - A UC volume path that includes a list of files

### IndexSpec
* `doc_uri_col` (string) - The column that specifies a link or reference to where the information came from
* `index_name` (string) - Full UC name of the vector search index, in the format of {CATALOG}.{SCHEMA}.{INDEX_NAME}
* `text_col` (string) - The column that includes the document text for retrieval