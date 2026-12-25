// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
/*
These generated types are for terraform plugin framework to interact with the terraform state conveniently.

These types follow the same structure as the types in go-sdk.
The only difference is that the primitive types are no longer using the go-native types, but with tfsdk types.
Plus the json tags get converted into tfsdk tags.
We use go-native types for lists and maps intentionally for the ease for converting these types into the go-sdk types.
*/

package lakewatch_tf

import (
	"context"
	"reflect"

	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// Per-catalog alert-related config. Singleton. Name format:
// `catalogs/{catalog}/alertConfig`.
type AlertConfig struct {
	// Window for collating Signals into security alerts. Duration string —
	// compact day/hour/minute/second components, e.g. `1d`, `12h` (see
	// `Schedule.at_least_every` in common.proto for the grammar). Reads return
	// the value as supplied. When unset or empty, the window is `1h`; the
	// window in effect is reported in
	// `effective_default_security_alert_collation_window`.
	DefaultSecurityAlertCollationWindow types.String `tfsdk:"default_security_alert_collation_window"`
	// Window for collating SystemEvents into system alerts. Duration string —
	// compact day/hour/minute/second components, e.g. `1d`, `12h` (see
	// `Schedule.at_least_every` in common.proto for the grammar). Reads return
	// the value as supplied. When unset or empty, the window is `1d`; the
	// window in effect is reported in
	// `effective_default_system_alert_collation_window`.
	DefaultSystemAlertCollationWindow types.String `tfsdk:"default_system_alert_collation_window"`
	// The security alert collation window in effect:
	// `default_security_alert_collation_window` when set, otherwise `1h`.
	EffectiveDefaultSecurityAlertCollationWindow types.String `tfsdk:"effective_default_security_alert_collation_window"`
	// The system alert collation window in effect:
	// `default_system_alert_collation_window` when set, otherwise `1d`.
	EffectiveDefaultSystemAlertCollationWindow types.String `tfsdk:"effective_default_system_alert_collation_window"`
	// Opaque entity tag for optimistic concurrency. Returned on every read;
	// pass it back as the Update request's `etag` to make the update
	// conditional on the resource being unchanged.
	Etag types.String `tfsdk:"etag"`

	Name types.String `tfsdk:"name"`
	// Export destination for security alerts. When unset, export is off and
	// reads return `{"enabled": false}`.
	SecurityAlertExportConfig types.Object `tfsdk:"security_alert_export_config"`
	// Export destination for system alerts. When unset, export is off and reads
	// return `{"enabled": false}`.
	SystemAlertExportConfig types.Object `tfsdk:"system_alert_export_config"`

	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`

	UpdatedBy types.Object `tfsdk:"updated_by"`
	// Monotonic version, bumped on each update. Informational; use `etag` for
	// optimistic concurrency.
	Version types.Int64 `tfsdk:"version"`
}

func (to *AlertConfig) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AlertConfig) {
	if !from.SecurityAlertExportConfig.IsNull() && !from.SecurityAlertExportConfig.IsUnknown() {
		if toSecurityAlertExportConfig, ok := to.GetSecurityAlertExportConfig(ctx); ok {
			if fromSecurityAlertExportConfig, ok := from.GetSecurityAlertExportConfig(ctx); ok {
				// Recursively sync the fields of SecurityAlertExportConfig
				toSecurityAlertExportConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromSecurityAlertExportConfig)
				to.SetSecurityAlertExportConfig(ctx, toSecurityAlertExportConfig)
			}
		}
	}
	if !from.SystemAlertExportConfig.IsNull() && !from.SystemAlertExportConfig.IsUnknown() {
		if toSystemAlertExportConfig, ok := to.GetSystemAlertExportConfig(ctx); ok {
			if fromSystemAlertExportConfig, ok := from.GetSystemAlertExportConfig(ctx); ok {
				// Recursively sync the fields of SystemAlertExportConfig
				toSystemAlertExportConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromSystemAlertExportConfig)
				to.SetSystemAlertExportConfig(ctx, toSystemAlertExportConfig)
			}
		}
	}
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				// Recursively sync the fields of UpdatedBy
				toUpdatedBy.SyncFieldsDuringCreateOrUpdate(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
}

func (to *AlertConfig) SyncFieldsDuringRead(ctx context.Context, from AlertConfig) {
	if !from.SecurityAlertExportConfig.IsNull() && !from.SecurityAlertExportConfig.IsUnknown() {
		if toSecurityAlertExportConfig, ok := to.GetSecurityAlertExportConfig(ctx); ok {
			if fromSecurityAlertExportConfig, ok := from.GetSecurityAlertExportConfig(ctx); ok {
				toSecurityAlertExportConfig.SyncFieldsDuringRead(ctx, fromSecurityAlertExportConfig)
				to.SetSecurityAlertExportConfig(ctx, toSecurityAlertExportConfig)
			}
		}
	}
	if !from.SystemAlertExportConfig.IsNull() && !from.SystemAlertExportConfig.IsUnknown() {
		if toSystemAlertExportConfig, ok := to.GetSystemAlertExportConfig(ctx); ok {
			if fromSystemAlertExportConfig, ok := from.GetSystemAlertExportConfig(ctx); ok {
				toSystemAlertExportConfig.SyncFieldsDuringRead(ctx, fromSystemAlertExportConfig)
				to.SetSystemAlertExportConfig(ctx, toSystemAlertExportConfig)
			}
		}
	}
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				toUpdatedBy.SyncFieldsDuringRead(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
}

func (m AlertConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["default_security_alert_collation_window"] = attrs["default_security_alert_collation_window"].SetOptional()
	attrs["default_system_alert_collation_window"] = attrs["default_system_alert_collation_window"].SetOptional()
	attrs["effective_default_security_alert_collation_window"] = attrs["effective_default_security_alert_collation_window"].SetComputed()
	attrs["effective_default_system_alert_collation_window"] = attrs["effective_default_system_alert_collation_window"].SetComputed()
	attrs["etag"] = attrs["etag"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["security_alert_export_config"] = attrs["security_alert_export_config"].SetOptional()
	attrs["system_alert_export_config"] = attrs["system_alert_export_config"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()
	attrs["version"] = attrs["version"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AlertConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AlertConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"security_alert_export_config": reflect.TypeFor[ExportConfig](),
		"system_alert_export_config":   reflect.TypeFor[ExportConfig](),
		"updated_by":                   reflect.TypeFor[Principal](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AlertConfig
// only implements ToObjectValue() and Type().
func (m AlertConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"default_security_alert_collation_window":           m.DefaultSecurityAlertCollationWindow,
			"default_system_alert_collation_window":             m.DefaultSystemAlertCollationWindow,
			"effective_default_security_alert_collation_window": m.EffectiveDefaultSecurityAlertCollationWindow,
			"effective_default_system_alert_collation_window":   m.EffectiveDefaultSystemAlertCollationWindow,
			"etag":                         m.Etag,
			"name":                         m.Name,
			"security_alert_export_config": m.SecurityAlertExportConfig,
			"system_alert_export_config":   m.SystemAlertExportConfig,
			"update_time":                  m.UpdateTime,
			"updated_by":                   m.UpdatedBy,
			"version":                      m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AlertConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"default_security_alert_collation_window":           types.StringType,
			"default_system_alert_collation_window":             types.StringType,
			"effective_default_security_alert_collation_window": types.StringType,
			"effective_default_system_alert_collation_window":   types.StringType,
			"etag":                         types.StringType,
			"name":                         types.StringType,
			"security_alert_export_config": ExportConfig{}.Type(ctx),
			"system_alert_export_config":   ExportConfig{}.Type(ctx),
			"update_time":                  timetypes.RFC3339{}.Type(ctx),
			"updated_by":                   Principal{}.Type(ctx),
			"version":                      types.Int64Type,
		},
	}
}

// GetSecurityAlertExportConfig returns the value of the SecurityAlertExportConfig field in AlertConfig as
// a ExportConfig value.
// If the field is unknown or null, the boolean return value is false.
func (m *AlertConfig) GetSecurityAlertExportConfig(ctx context.Context) (ExportConfig, bool) {
	var e ExportConfig
	if m.SecurityAlertExportConfig.IsNull() || m.SecurityAlertExportConfig.IsUnknown() {
		return e, false
	}
	var v ExportConfig
	d := m.SecurityAlertExportConfig.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSecurityAlertExportConfig sets the value of the SecurityAlertExportConfig field in AlertConfig.
func (m *AlertConfig) SetSecurityAlertExportConfig(ctx context.Context, v ExportConfig) {
	vs := v.ToObjectValue(ctx)
	m.SecurityAlertExportConfig = vs
}

// GetSystemAlertExportConfig returns the value of the SystemAlertExportConfig field in AlertConfig as
// a ExportConfig value.
// If the field is unknown or null, the boolean return value is false.
func (m *AlertConfig) GetSystemAlertExportConfig(ctx context.Context) (ExportConfig, bool) {
	var e ExportConfig
	if m.SystemAlertExportConfig.IsNull() || m.SystemAlertExportConfig.IsUnknown() {
		return e, false
	}
	var v ExportConfig
	d := m.SystemAlertExportConfig.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSystemAlertExportConfig sets the value of the SystemAlertExportConfig field in AlertConfig.
func (m *AlertConfig) SetSystemAlertExportConfig(ctx context.Context, v ExportConfig) {
	vs := v.ToObjectValue(ctx)
	m.SystemAlertExportConfig = vs
}

// GetUpdatedBy returns the value of the UpdatedBy field in AlertConfig as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *AlertConfig) GetUpdatedBy(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.UpdatedBy.IsNull() || m.UpdatedBy.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.UpdatedBy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetUpdatedBy sets the value of the UpdatedBy field in AlertConfig.
func (m *AlertConfig) SetUpdatedBy(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.UpdatedBy = vs
}

// Ingests files from cloud storage with Auto Loader. Mutually exclusive with
// `unity_catalog_connection` and `existing_table`.
type AutoLoader struct {
	// Name of the workspace secret scope that holds the AWS access key ID and
	// secret access key, under the keys `awsAccessKeyId` and
	// `awsSecretAccessKey`.
	AwsSecretScope types.String `tfsdk:"aws_secret_scope"`
	// Whether ingestion started with the files already present at `location`.
	// Populated on get, create, and update responses.
	EffectiveIncludeExistingFiles types.Bool `tfsdk:"effective_include_existing_files"`
	// The table that the raw data is written to: `raw_table` in the
	// datasource's catalog and schema, under their current Unity Catalog names.
	// Populated on get, create, and update responses.
	EffectiveRawTable types.Object `tfsdk:"effective_raw_table"`
	// How to unwrap a transport envelope around the source records before
	// parsing. Supported only for the JSON and JSONL formats. If unset, each
	// source record is treated as one event.
	Envelope types.Object `tfsdk:"envelope"`
	// File format of the source files. Required.
	Format types.String `tfsdk:"format"`
	// Format-specific parsing options, passed to Auto Loader. Supported for the
	// CSV, JSON, JSONL, and XML formats, each of which accepts a fixed set of
	// options. The XML format requires the `rowTag` option.
	FormatOptions types.Map `tfsdk:"format_options"`
	// Whether to ingest the files already present at `location` when ingestion
	// first starts. Set true to ingest the existing files and then every new
	// file. Set false, or leave unset, to ingest only files that arrive after
	// the datasource starts. Defaults to false. Cannot be changed after
	// creation. Reads return the value as supplied; the setting in effect is
	// reported in `effective_include_existing_files`.
	IncludeExistingFiles types.Bool `tfsdk:"include_existing_files"`
	// URI of the source files: a path in a Unity Catalog volume or external
	// location, or a cloud storage URL such as an Amazon S3 path. Required,
	// including when new files are discovered through `queue_url`. Cannot be
	// changed after creation.
	Location types.String `tfsdk:"location"`
	// Hive-style partition columns to derive from the source file paths. If
	// unset, no partition columns are derived.
	OverridePartitionColumns types.List `tfsdk:"override_partition_columns"`
	// URL of a customer-managed Amazon SQS queue that receives file-arrival
	// notifications. Set it to discover new files through the queue. If unset,
	// new files are discovered through the file events of the source's Unity
	// Catalog external location when it has them configured, and by directory
	// listing otherwise. Cannot be changed after creation.
	QueueUrl types.String `tfsdk:"queue_url"`
	// Table that stores the raw data before parsers schematize it. Lakewatch
	// manages this table. Do not write to it or alter it. When
	// `status.ingestion_pipeline` is set, this is the pipeline's streaming
	// table. Every Auto Loader datasource writes its raw rows to this table
	// before any parser reads them. The table must be in the datasource's
	// catalog and schema; an omitted `catalog_name` or `schema_name` defaults
	// to them. Cannot be changed after creation. Reads return the value as
	// supplied; the table the data is written to is reported in
	// `effective_raw_table`.
	RawTable types.Object `tfsdk:"raw_table"`
	// Name of the Unity Catalog service credential to use.
	ServiceCredentials types.String `tfsdk:"service_credentials"`
}

func (to *AutoLoader) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AutoLoader) {
	if !from.EffectiveRawTable.IsNull() && !from.EffectiveRawTable.IsUnknown() {
		if toEffectiveRawTable, ok := to.GetEffectiveRawTable(ctx); ok {
			if fromEffectiveRawTable, ok := from.GetEffectiveRawTable(ctx); ok {
				// Recursively sync the fields of EffectiveRawTable
				toEffectiveRawTable.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveRawTable)
				to.SetEffectiveRawTable(ctx, toEffectiveRawTable)
			}
		}
	}
	if !from.Envelope.IsNull() && !from.Envelope.IsUnknown() {
		if toEnvelope, ok := to.GetEnvelope(ctx); ok {
			if fromEnvelope, ok := from.GetEnvelope(ctx); ok {
				// Recursively sync the fields of Envelope
				toEnvelope.SyncFieldsDuringCreateOrUpdate(ctx, fromEnvelope)
				to.SetEnvelope(ctx, toEnvelope)
			}
		}
	}
	if !from.FormatOptions.IsNull() && !from.FormatOptions.IsUnknown() && to.FormatOptions.IsNull() && len(from.FormatOptions.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for FormatOptions, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.FormatOptions = from.FormatOptions
	}
	if !from.OverridePartitionColumns.IsNull() && !from.OverridePartitionColumns.IsUnknown() && to.OverridePartitionColumns.IsNull() && len(from.OverridePartitionColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for OverridePartitionColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.OverridePartitionColumns = from.OverridePartitionColumns
	}
	if !from.RawTable.IsNull() && !from.RawTable.IsUnknown() {
		if toRawTable, ok := to.GetRawTable(ctx); ok {
			if fromRawTable, ok := from.GetRawTable(ctx); ok {
				// Recursively sync the fields of RawTable
				toRawTable.SyncFieldsDuringCreateOrUpdate(ctx, fromRawTable)
				to.SetRawTable(ctx, toRawTable)
			}
		}
	}
}

func (to *AutoLoader) SyncFieldsDuringRead(ctx context.Context, from AutoLoader) {
	if !from.EffectiveRawTable.IsNull() && !from.EffectiveRawTable.IsUnknown() {
		if toEffectiveRawTable, ok := to.GetEffectiveRawTable(ctx); ok {
			if fromEffectiveRawTable, ok := from.GetEffectiveRawTable(ctx); ok {
				toEffectiveRawTable.SyncFieldsDuringRead(ctx, fromEffectiveRawTable)
				to.SetEffectiveRawTable(ctx, toEffectiveRawTable)
			}
		}
	}
	if !from.Envelope.IsNull() && !from.Envelope.IsUnknown() {
		if toEnvelope, ok := to.GetEnvelope(ctx); ok {
			if fromEnvelope, ok := from.GetEnvelope(ctx); ok {
				toEnvelope.SyncFieldsDuringRead(ctx, fromEnvelope)
				to.SetEnvelope(ctx, toEnvelope)
			}
		}
	}
	if !from.FormatOptions.IsNull() && !from.FormatOptions.IsUnknown() && to.FormatOptions.IsNull() && len(from.FormatOptions.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for FormatOptions, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.FormatOptions = from.FormatOptions
	}
	if !from.OverridePartitionColumns.IsNull() && !from.OverridePartitionColumns.IsUnknown() && to.OverridePartitionColumns.IsNull() && len(from.OverridePartitionColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for OverridePartitionColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.OverridePartitionColumns = from.OverridePartitionColumns
	}
	if !from.RawTable.IsNull() && !from.RawTable.IsUnknown() {
		if toRawTable, ok := to.GetRawTable(ctx); ok {
			if fromRawTable, ok := from.GetRawTable(ctx); ok {
				toRawTable.SyncFieldsDuringRead(ctx, fromRawTable)
				to.SetRawTable(ctx, toRawTable)
			}
		}
	}
}

func (m AutoLoader) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["aws_secret_scope"] = attrs["aws_secret_scope"].SetOptional()
	attrs["effective_include_existing_files"] = attrs["effective_include_existing_files"].SetComputed()
	attrs["effective_raw_table"] = attrs["effective_raw_table"].SetComputed()
	attrs["envelope"] = attrs["envelope"].SetOptional()
	attrs["format"] = attrs["format"].SetRequired()
	attrs["format_options"] = attrs["format_options"].SetOptional()
	attrs["include_existing_files"] = attrs["include_existing_files"].SetOptional()
	attrs["location"] = attrs["location"].SetRequired()
	attrs["override_partition_columns"] = attrs["override_partition_columns"].SetOptional()
	attrs["queue_url"] = attrs["queue_url"].SetOptional()
	attrs["raw_table"] = attrs["raw_table"].SetRequired()
	attrs["service_credentials"] = attrs["service_credentials"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AutoLoader.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AutoLoader) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"effective_raw_table":        reflect.TypeFor[TableName](),
		"envelope":                   reflect.TypeFor[Envelope](),
		"format_options":             reflect.TypeFor[types.String](),
		"override_partition_columns": reflect.TypeFor[types.String](),
		"raw_table":                  reflect.TypeFor[TableName](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AutoLoader
// only implements ToObjectValue() and Type().
func (m AutoLoader) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"aws_secret_scope":                 m.AwsSecretScope,
			"effective_include_existing_files": m.EffectiveIncludeExistingFiles,
			"effective_raw_table":              m.EffectiveRawTable,
			"envelope":                         m.Envelope,
			"format":                           m.Format,
			"format_options":                   m.FormatOptions,
			"include_existing_files":           m.IncludeExistingFiles,
			"location":                         m.Location,
			"override_partition_columns":       m.OverridePartitionColumns,
			"queue_url":                        m.QueueUrl,
			"raw_table":                        m.RawTable,
			"service_credentials":              m.ServiceCredentials,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AutoLoader) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"aws_secret_scope":                 types.StringType,
			"effective_include_existing_files": types.BoolType,
			"effective_raw_table":              TableName{}.Type(ctx),
			"envelope":                         Envelope{}.Type(ctx),
			"format":                           types.StringType,
			"format_options": basetypes.MapType{
				ElemType: types.StringType,
			},
			"include_existing_files": types.BoolType,
			"location":               types.StringType,
			"override_partition_columns": basetypes.ListType{
				ElemType: types.StringType,
			},
			"queue_url":           types.StringType,
			"raw_table":           TableName{}.Type(ctx),
			"service_credentials": types.StringType,
		},
	}
}

// GetEffectiveRawTable returns the value of the EffectiveRawTable field in AutoLoader as
// a TableName value.
// If the field is unknown or null, the boolean return value is false.
func (m *AutoLoader) GetEffectiveRawTable(ctx context.Context) (TableName, bool) {
	var e TableName
	if m.EffectiveRawTable.IsNull() || m.EffectiveRawTable.IsUnknown() {
		return e, false
	}
	var v TableName
	d := m.EffectiveRawTable.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveRawTable sets the value of the EffectiveRawTable field in AutoLoader.
func (m *AutoLoader) SetEffectiveRawTable(ctx context.Context, v TableName) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveRawTable = vs
}

// GetEnvelope returns the value of the Envelope field in AutoLoader as
// a Envelope value.
// If the field is unknown or null, the boolean return value is false.
func (m *AutoLoader) GetEnvelope(ctx context.Context) (Envelope, bool) {
	var e Envelope
	if m.Envelope.IsNull() || m.Envelope.IsUnknown() {
		return e, false
	}
	var v Envelope
	d := m.Envelope.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEnvelope sets the value of the Envelope field in AutoLoader.
func (m *AutoLoader) SetEnvelope(ctx context.Context, v Envelope) {
	vs := v.ToObjectValue(ctx)
	m.Envelope = vs
}

// GetFormatOptions returns the value of the FormatOptions field in AutoLoader as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *AutoLoader) GetFormatOptions(ctx context.Context) (map[string]types.String, bool) {
	if m.FormatOptions.IsNull() || m.FormatOptions.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.FormatOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFormatOptions sets the value of the FormatOptions field in AutoLoader.
func (m *AutoLoader) SetFormatOptions(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["format_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FormatOptions = types.MapValueMust(t, vs)
}

// GetOverridePartitionColumns returns the value of the OverridePartitionColumns field in AutoLoader as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *AutoLoader) GetOverridePartitionColumns(ctx context.Context) ([]types.String, bool) {
	if m.OverridePartitionColumns.IsNull() || m.OverridePartitionColumns.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.OverridePartitionColumns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOverridePartitionColumns sets the value of the OverridePartitionColumns field in AutoLoader.
func (m *AutoLoader) SetOverridePartitionColumns(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["override_partition_columns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.OverridePartitionColumns = types.ListValueMust(t, vs)
}

// GetRawTable returns the value of the RawTable field in AutoLoader as
// a TableName value.
// If the field is unknown or null, the boolean return value is false.
func (m *AutoLoader) GetRawTable(ctx context.Context) (TableName, bool) {
	var e TableName
	if m.RawTable.IsNull() || m.RawTable.IsUnknown() {
		return e, false
	}
	var v TableName
	d := m.RawTable.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRawTable sets the value of the RawTable field in AutoLoader.
func (m *AutoLoader) SetRawTable(ctx context.Context, v TableName) {
	vs := v.ToObjectValue(ctx)
	m.RawTable = vs
}

// A Databricks-authored parser, shared by every customer.
//
// Same container-plus-versions shape as the custom `Parser`, and addressed the
// same way, by UUID. Built-ins are global rather than catalog-scoped, so they
// carry no owning catalog or schema.
type BuiltinParser struct {
	// Newest published version number.
	LatestVersion types.Int64 `tfsdk:"latest_version"`
	// Resource name. Format: `builtin-parsers/{parser_id}`.
	Name types.String `tfsdk:"name"`
	// The parser's UUID, authored into the built-in's published definition
	// rather than minted per customer, so every workspace addresses the same
	// built-in by the same id. It is the leaf of `name`.
	ParserId types.String `tfsdk:"parser_id"`
	// The built-in's own leaf name, as published in content-marketplace. Stable
	// and human-readable, which is what a UI shows; `name` addresses the
	// resource by id.
	ParserName types.String `tfsdk:"parser_name"`
	// Key/value tags describing this parser, e.g. `cloud_provider=aws` or
	// `log_source=cloudtrail`. A parser may carry up to 32. Filterable on list.
	Tags types.List `tfsdk:"tags"`
}

func (to *BuiltinParser) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BuiltinParser) {
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() {
		if toTags, ok := to.GetTags(ctx); ok {
			if fromTags, ok := from.GetTags(ctx); ok {
				// Recursively sync the fields of each Tags element by position.
				for i := range toTags {
					if i < len(fromTags) {
						toTags[i].SyncFieldsDuringCreateOrUpdate(ctx, fromTags[i])
					}
				}
				to.SetTags(ctx, toTags)
			}
		}
	}
}

func (to *BuiltinParser) SyncFieldsDuringRead(ctx context.Context, from BuiltinParser) {
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() {
		if toTags, ok := to.GetTags(ctx); ok {
			if fromTags, ok := from.GetTags(ctx); ok {
				for i := range toTags {
					if i < len(fromTags) {
						toTags[i].SyncFieldsDuringRead(ctx, fromTags[i])
					}
				}
				to.SetTags(ctx, toTags)
			}
		}
	}
}

func (m BuiltinParser) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["latest_version"] = attrs["latest_version"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["parser_id"] = attrs["parser_id"].SetComputed()
	attrs["parser_name"] = attrs["parser_name"].SetComputed()
	attrs["tags"] = attrs["tags"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BuiltinParser.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BuiltinParser) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tags": reflect.TypeFor[ParserTag](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BuiltinParser
// only implements ToObjectValue() and Type().
func (m BuiltinParser) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"latest_version": m.LatestVersion,
			"name":           m.Name,
			"parser_id":      m.ParserId,
			"parser_name":    m.ParserName,
			"tags":           m.Tags,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BuiltinParser) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"latest_version": types.Int64Type,
			"name":           types.StringType,
			"parser_id":      types.StringType,
			"parser_name":    types.StringType,
			"tags": basetypes.ListType{
				ElemType: ParserTag{}.Type(ctx),
			},
		},
	}
}

// GetTags returns the value of the Tags field in BuiltinParser as
// a slice of ParserTag values.
// If the field is unknown or null, the boolean return value is false.
func (m *BuiltinParser) GetTags(ctx context.Context) ([]ParserTag, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v []ParserTag
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in BuiltinParser.
func (m *BuiltinParser) SetTags(ctx context.Context, v []ParserTag) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.ListValueMust(t, vs)
}

// One published version of a built-in parser, carrying the spec.
//
// The content pipeline owns versioning, so unlike the custom version there is
// no authoring principal and no append timestamp here.
type BuiltinParserVersion struct {
	// Free-form description of this parser, authored by Databricks.
	Description types.String `tfsdk:"description"`
	// Resource name. Format: `builtin-parsers/{parser_id}/versions/{version}`.
	Name types.String `tfsdk:"name"`
	// The parent built-in's published leaf name, copied from the container on
	// read. Denormalized so a caller that needs identity alongside the spec
	// reads the version alone rather than the container as well. Populated by
	// `GetBuiltinParserVersion`; List omits it, as List omits `spec`.
	ParserName types.String `tfsdk:"parser_name"`
	// The parser spec: the field definitions for this log source, as a YAML
	// document. Read-only; built-in specs are authored by Databricks, so no
	// client-facing size cap is enforced here.
	Spec types.String `tfsdk:"spec"`
	// The parent built-in's tags, copied from the container on read. Rendering
	// reads these for connector-specific details, such as the source table a
	// Lakeflow Connect parser reads.
	Tags types.List `tfsdk:"tags"`
	// Version number.
	Version types.Int64 `tfsdk:"version"`
}

func (to *BuiltinParserVersion) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BuiltinParserVersion) {
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() {
		if toTags, ok := to.GetTags(ctx); ok {
			if fromTags, ok := from.GetTags(ctx); ok {
				// Recursively sync the fields of each Tags element by position.
				for i := range toTags {
					if i < len(fromTags) {
						toTags[i].SyncFieldsDuringCreateOrUpdate(ctx, fromTags[i])
					}
				}
				to.SetTags(ctx, toTags)
			}
		}
	}
}

func (to *BuiltinParserVersion) SyncFieldsDuringRead(ctx context.Context, from BuiltinParserVersion) {
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() {
		if toTags, ok := to.GetTags(ctx); ok {
			if fromTags, ok := from.GetTags(ctx); ok {
				for i := range toTags {
					if i < len(fromTags) {
						toTags[i].SyncFieldsDuringRead(ctx, fromTags[i])
					}
				}
				to.SetTags(ctx, toTags)
			}
		}
	}
}

func (m BuiltinParserVersion) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["description"] = attrs["description"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["parser_name"] = attrs["parser_name"].SetComputed()
	attrs["spec"] = attrs["spec"].SetComputed()
	attrs["tags"] = attrs["tags"].SetComputed()
	attrs["version"] = attrs["version"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BuiltinParserVersion.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BuiltinParserVersion) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tags": reflect.TypeFor[ParserTag](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BuiltinParserVersion
// only implements ToObjectValue() and Type().
func (m BuiltinParserVersion) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"description": m.Description,
			"name":        m.Name,
			"parser_name": m.ParserName,
			"spec":        m.Spec,
			"tags":        m.Tags,
			"version":     m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BuiltinParserVersion) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"description": types.StringType,
			"name":        types.StringType,
			"parser_name": types.StringType,
			"spec":        types.StringType,
			"tags": basetypes.ListType{
				ElemType: ParserTag{}.Type(ctx),
			},
			"version": types.Int64Type,
		},
	}
}

// GetTags returns the value of the Tags field in BuiltinParserVersion as
// a slice of ParserTag values.
// If the field is unknown or null, the boolean return value is false.
func (m *BuiltinParserVersion) GetTags(ctx context.Context) ([]ParserTag, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v []ParserTag
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in BuiltinParserVersion.
func (m *BuiltinParserVersion) SetTags(ctx context.Context, v []ParserTag) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.ListValueMust(t, vs)
}

// Unwraps an AWS CloudWatch Logs delivery envelope: each element of `logEvents`
// becomes its own row, with the element's `message` parsed as the event body.
type CloudWatchLogsEnvelope struct {
	// Whether to keep the envelope's `owner`, `logGroup`, and `logStream`
	// values in the `data.lw_header` field of each unwrapped row whose message
	// is a JSON object. A message that is any other JSON value is kept without
	// the field. Must be set explicitly to `true` or `false`.
	HeaderRetention types.Bool `tfsdk:"header_retention"`
}

func (to *CloudWatchLogsEnvelope) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CloudWatchLogsEnvelope) {
}

func (to *CloudWatchLogsEnvelope) SyncFieldsDuringRead(ctx context.Context, from CloudWatchLogsEnvelope) {
}

func (m CloudWatchLogsEnvelope) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["header_retention"] = attrs["header_retention"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CloudWatchLogsEnvelope.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CloudWatchLogsEnvelope) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CloudWatchLogsEnvelope
// only implements ToObjectValue() and Type().
func (m CloudWatchLogsEnvelope) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"header_retention": m.HeaderRetention,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CloudWatchLogsEnvelope) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"header_retention": types.BoolType,
		},
	}
}

// Catch-all per-catalog config — settings that don't belong to any one
// resource family. Singleton. Name format: `catalogs/{catalog}/commonConfig`.
type CommonConfig struct {
	// Opaque entity tag for optimistic concurrency. Returned on every read;
	// pass it back as the Update request's `etag` to make the update
	// conditional on the resource being unchanged.
	Etag types.String `tfsdk:"etag"`

	Name types.String `tfsdk:"name"`
	// Whether users may grant permissions on individual resources rather than
	// only at the Folder level.
	PerResourcePermissionsEnabled types.Bool `tfsdk:"per_resource_permissions_enabled"`

	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`

	UpdatedBy types.Object `tfsdk:"updated_by"`
	// Monotonic version, bumped on each update. Informational; use `etag` for
	// optimistic concurrency.
	Version types.Int64 `tfsdk:"version"`
}

func (to *CommonConfig) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CommonConfig) {
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				// Recursively sync the fields of UpdatedBy
				toUpdatedBy.SyncFieldsDuringCreateOrUpdate(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
}

func (to *CommonConfig) SyncFieldsDuringRead(ctx context.Context, from CommonConfig) {
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				toUpdatedBy.SyncFieldsDuringRead(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
}

func (m CommonConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["etag"] = attrs["etag"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["per_resource_permissions_enabled"] = attrs["per_resource_permissions_enabled"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()
	attrs["version"] = attrs["version"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CommonConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CommonConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"updated_by": reflect.TypeFor[Principal](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CommonConfig
// only implements ToObjectValue() and Type().
func (m CommonConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"etag":                             m.Etag,
			"name":                             m.Name,
			"per_resource_permissions_enabled": m.PerResourcePermissionsEnabled,
			"update_time":                      m.UpdateTime,
			"updated_by":                       m.UpdatedBy,
			"version":                          m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CommonConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"etag":                             types.StringType,
			"name":                             types.StringType,
			"per_resource_permissions_enabled": types.BoolType,
			"update_time":                      timetypes.RFC3339{}.Type(ctx),
			"updated_by":                       Principal{}.Type(ctx),
			"version":                          types.Int64Type,
		},
	}
}

// GetUpdatedBy returns the value of the UpdatedBy field in CommonConfig as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *CommonConfig) GetUpdatedBy(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.UpdatedBy.IsNull() || m.UpdatedBy.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.UpdatedBy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetUpdatedBy sets the value of the UpdatedBy field in CommonConfig.
func (m *CommonConfig) SetUpdatedBy(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.UpdatedBy = vs
}

// A rule in the Content Library. List omits `template`, while
// GetContentLibraryRule always returns it.
type ContentLibraryRule struct {
	// The immutable UUID identifies the authored rule.
	ContentResourceId types.String `tfsdk:"content_resource_id"`
	// Name shown in the library.
	DisplayName types.String `tfsdk:"display_name"`
	// MITRE ATT&CK tactics. An independent flattened list, not paired with
	// technique IDs; use `template.mitre` for the authored groupings.
	MitreTactics types.List `tfsdk:"mitre_tactics"`
	// MITRE ATT&CK technique IDs, such as `T1078`. They are flattened
	// independently of `mitre_tactics`.
	MitreTechniqueIds types.List `tfsdk:"mitre_technique_ids"`
	// Published MITRE ATT&CK technique names. The list is flattened
	// independently from the authored mappings and is not paired by position
	// with `mitre_technique_ids`. Names can be present without IDs. Empty when
	// the publisher indexed no technique names.
	MitreTechniques types.List `tfsdk:"mitre_techniques"`
	// Resource name. Format: `content-library/rules/{content_resource_id}`.
	Name types.String `tfsdk:"name"`
	// Parser IDs the rule uses. Flat union of the parser IDs in
	// `template.table_parameters`.
	ParserIds types.List `tfsdk:"parser_ids"`
	// The rule's authored name in the Content Library. A rule created from it
	// may have a different name.
	Resource types.String `tfsdk:"resource"`
	// How the rule runs: on a schedule or on a stream. List includes this field
	// but omits `template.streaming`.
	RuleType types.String `tfsdk:"rule_type"`
	// Free-form severity label. Unset when no severity is provided.
	Severity types.String `tfsdk:"severity"`
	// Template for creating a rule. List omits it; GetContentLibraryRule always
	// returns it.
	Template types.Object `tfsdk:"template"`
}

func (to *ContentLibraryRule) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ContentLibraryRule) {
	if !from.MitreTactics.IsNull() && !from.MitreTactics.IsUnknown() && to.MitreTactics.IsNull() && len(from.MitreTactics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MitreTactics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MitreTactics = from.MitreTactics
	}
	if !from.MitreTechniqueIds.IsNull() && !from.MitreTechniqueIds.IsUnknown() && to.MitreTechniqueIds.IsNull() && len(from.MitreTechniqueIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MitreTechniqueIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MitreTechniqueIds = from.MitreTechniqueIds
	}
	if !from.MitreTechniques.IsNull() && !from.MitreTechniques.IsUnknown() && to.MitreTechniques.IsNull() && len(from.MitreTechniques.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MitreTechniques, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MitreTechniques = from.MitreTechniques
	}
	if !from.ParserIds.IsNull() && !from.ParserIds.IsUnknown() && to.ParserIds.IsNull() && len(from.ParserIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ParserIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ParserIds = from.ParserIds
	}
	if !from.Template.IsNull() && !from.Template.IsUnknown() {
		if toTemplate, ok := to.GetTemplate(ctx); ok {
			if fromTemplate, ok := from.GetTemplate(ctx); ok {
				// Recursively sync the fields of Template
				toTemplate.SyncFieldsDuringCreateOrUpdate(ctx, fromTemplate)
				to.SetTemplate(ctx, toTemplate)
			}
		}
	}
}

func (to *ContentLibraryRule) SyncFieldsDuringRead(ctx context.Context, from ContentLibraryRule) {
	if !from.MitreTactics.IsNull() && !from.MitreTactics.IsUnknown() && to.MitreTactics.IsNull() && len(from.MitreTactics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MitreTactics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MitreTactics = from.MitreTactics
	}
	if !from.MitreTechniqueIds.IsNull() && !from.MitreTechniqueIds.IsUnknown() && to.MitreTechniqueIds.IsNull() && len(from.MitreTechniqueIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MitreTechniqueIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MitreTechniqueIds = from.MitreTechniqueIds
	}
	if !from.MitreTechniques.IsNull() && !from.MitreTechniques.IsUnknown() && to.MitreTechniques.IsNull() && len(from.MitreTechniques.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MitreTechniques, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MitreTechniques = from.MitreTechniques
	}
	if !from.ParserIds.IsNull() && !from.ParserIds.IsUnknown() && to.ParserIds.IsNull() && len(from.ParserIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ParserIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ParserIds = from.ParserIds
	}
	if !from.Template.IsNull() && !from.Template.IsUnknown() {
		if toTemplate, ok := to.GetTemplate(ctx); ok {
			if fromTemplate, ok := from.GetTemplate(ctx); ok {
				toTemplate.SyncFieldsDuringRead(ctx, fromTemplate)
				to.SetTemplate(ctx, toTemplate)
			}
		}
	}
}

func (m ContentLibraryRule) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["content_resource_id"] = attrs["content_resource_id"].SetComputed()
	attrs["display_name"] = attrs["display_name"].SetComputed()
	attrs["mitre_tactics"] = attrs["mitre_tactics"].SetComputed()
	attrs["mitre_technique_ids"] = attrs["mitre_technique_ids"].SetComputed()
	attrs["mitre_techniques"] = attrs["mitre_techniques"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["parser_ids"] = attrs["parser_ids"].SetComputed()
	attrs["resource"] = attrs["resource"].SetComputed()
	attrs["resource"] = attrs["resource"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["rule_type"] = attrs["rule_type"].SetComputed()
	attrs["severity"] = attrs["severity"].SetComputed()
	attrs["template"] = attrs["template"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ContentLibraryRule.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ContentLibraryRule) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"mitre_tactics":       reflect.TypeFor[types.String](),
		"mitre_technique_ids": reflect.TypeFor[types.String](),
		"mitre_techniques":    reflect.TypeFor[types.String](),
		"parser_ids":          reflect.TypeFor[types.String](),
		"template":            reflect.TypeFor[ContentLibraryRuleTemplate](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ContentLibraryRule
// only implements ToObjectValue() and Type().
func (m ContentLibraryRule) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"content_resource_id": m.ContentResourceId,
			"display_name":        m.DisplayName,
			"mitre_tactics":       m.MitreTactics,
			"mitre_technique_ids": m.MitreTechniqueIds,
			"mitre_techniques":    m.MitreTechniques,
			"name":                m.Name,
			"parser_ids":          m.ParserIds,
			"resource":            m.Resource,
			"rule_type":           m.RuleType,
			"severity":            m.Severity,
			"template":            m.Template,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ContentLibraryRule) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"content_resource_id": types.StringType,
			"display_name":        types.StringType,
			"mitre_tactics": basetypes.ListType{
				ElemType: types.StringType,
			},
			"mitre_technique_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"mitre_techniques": basetypes.ListType{
				ElemType: types.StringType,
			},
			"name": types.StringType,
			"parser_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"resource":  types.StringType,
			"rule_type": types.StringType,
			"severity":  types.StringType,
			"template":  ContentLibraryRuleTemplate{}.Type(ctx),
		},
	}
}

// GetMitreTactics returns the value of the MitreTactics field in ContentLibraryRule as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRule) GetMitreTactics(ctx context.Context) ([]types.String, bool) {
	if m.MitreTactics.IsNull() || m.MitreTactics.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.MitreTactics.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMitreTactics sets the value of the MitreTactics field in ContentLibraryRule.
func (m *ContentLibraryRule) SetMitreTactics(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["mitre_tactics"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.MitreTactics = types.ListValueMust(t, vs)
}

// GetMitreTechniqueIds returns the value of the MitreTechniqueIds field in ContentLibraryRule as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRule) GetMitreTechniqueIds(ctx context.Context) ([]types.String, bool) {
	if m.MitreTechniqueIds.IsNull() || m.MitreTechniqueIds.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.MitreTechniqueIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMitreTechniqueIds sets the value of the MitreTechniqueIds field in ContentLibraryRule.
func (m *ContentLibraryRule) SetMitreTechniqueIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["mitre_technique_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.MitreTechniqueIds = types.ListValueMust(t, vs)
}

// GetMitreTechniques returns the value of the MitreTechniques field in ContentLibraryRule as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRule) GetMitreTechniques(ctx context.Context) ([]types.String, bool) {
	if m.MitreTechniques.IsNull() || m.MitreTechniques.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.MitreTechniques.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMitreTechniques sets the value of the MitreTechniques field in ContentLibraryRule.
func (m *ContentLibraryRule) SetMitreTechniques(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["mitre_techniques"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.MitreTechniques = types.ListValueMust(t, vs)
}

// GetParserIds returns the value of the ParserIds field in ContentLibraryRule as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRule) GetParserIds(ctx context.Context) ([]types.String, bool) {
	if m.ParserIds.IsNull() || m.ParserIds.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ParserIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParserIds sets the value of the ParserIds field in ContentLibraryRule.
func (m *ContentLibraryRule) SetParserIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parser_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ParserIds = types.ListValueMust(t, vs)
}

// GetTemplate returns the value of the Template field in ContentLibraryRule as
// a ContentLibraryRuleTemplate value.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRule) GetTemplate(ctx context.Context) (ContentLibraryRuleTemplate, bool) {
	var e ContentLibraryRuleTemplate
	if m.Template.IsNull() || m.Template.IsUnknown() {
		return e, false
	}
	var v ContentLibraryRuleTemplate
	d := m.Template.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTemplate sets the value of the Template field in ContentLibraryRule.
func (m *ContentLibraryRule) SetTemplate(ctx context.Context, v ContentLibraryRuleTemplate) {
	vs := v.ToObjectValue(ctx)
	m.Template = vs
}

// Fields for creating a rule from a Content Library rule. The rule name and
// severity are in `ContentLibraryRule.resource` and
// `ContentLibraryRule.severity`, respectively. Queries may contain
// `{{table.<name>}}` placeholders.
type ContentLibraryRuleTemplate struct {
	// Free-form key/value annotations carried from the authored rule.
	Annotations types.Map `tfsdk:"annotations"`
	// Scheduled detection (also known as batch detection) input.
	Batch types.Object `tfsdk:"batch"`
	// Default Unity Catalog catalog of the authored rule. When unset, a client
	// can supply it when creating a rule.
	CatalogName types.String `tfsdk:"catalog_name"`
	// Free-form rule category.
	Category types.String `tfsdk:"category"`
	// Signal deduplication mode.
	Deduplication types.String `tfsdk:"deduplication"`
	// Time window for deduplication, such as `1h`, `24h`, `7d`, or `automatic`.
	DeduplicationTimeWindow types.String `tfsdk:"deduplication_time_window"`
	// Free-form description.
	Description types.String `tfsdk:"description"`
	// Signal quality for this rule.
	Fidelity types.String `tfsdk:"fidelity"`
	// Up to 64 MITRE ATT&CK mappings, as authored. Each mapping groups a tactic
	// with its technique and sub-technique, which the flattened `mitre_tactics`
	// and `mitre_technique_ids` lists on `ContentLibraryRule` do not keep.
	Mitre types.List `tfsdk:"mitre"`
	// Long-form description of what this rule detects.
	Objective types.String `tfsdk:"objective"`
	// What to record in each signal.
	Output types.Object `tfsdk:"output"`
	// Ordered reference URLs carried from the authored rule metadata: at most
	// three, of up to 512 characters each.
	References types.List `tfsdk:"references"`
	// Long-form operational guidance carried from the authored rule metadata,
	// of up to 4096 characters. Supports Markdown; analysts and the
	// investigation agent follow it when triaging this rule's alerts.
	Runbook types.String `tfsdk:"runbook"`
	// When the rule executes. Set for scheduled rules. A streaming rule carries
	// only `enabled`, and an omitted schedule means enabled.
	Schedule types.Object `tfsdk:"schedule"`
	// Default Unity Catalog schema of the authored rule. When unset, a client
	// can supply it when creating a rule.
	SchemaName types.String `tfsdk:"schema_name"`
	// Native streaming rule input: one source table filtered by one stateless
	// row predicate.
	Streaming types.Object `tfsdk:"streaming"`
	// If set, the authored rule ships muted: its signals do not open new alerts
	// until the given time. A far-future time marks a signal-only or
	// experimental rule. To keep a created rule muted, a client must send this
	// value to CreateRule.
	SuppressUntilTime timetypes.RFC3339 `tfsdk:"suppress_until_time"`
	// Batch-SQL table parameters this rule declares, keyed by placeholder name.
	TableParameters types.Map `tfsdk:"table_parameters"`
	// Time-range configuration for scheduled detections. If unset, the
	// execution time range is extended by a fixed `15m` lookback.
	Timerange types.Object `tfsdk:"timerange"`
}

func (to *ContentLibraryRuleTemplate) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ContentLibraryRuleTemplate) {
	if !from.Annotations.IsNull() && !from.Annotations.IsUnknown() && to.Annotations.IsNull() && len(from.Annotations.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Annotations, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Annotations = from.Annotations
	}
	if !from.Batch.IsNull() && !from.Batch.IsUnknown() {
		if toBatch, ok := to.GetBatch(ctx); ok {
			if fromBatch, ok := from.GetBatch(ctx); ok {
				// Recursively sync the fields of Batch
				toBatch.SyncFieldsDuringCreateOrUpdate(ctx, fromBatch)
				to.SetBatch(ctx, toBatch)
			}
		}
	}
	if !from.Mitre.IsNull() && !from.Mitre.IsUnknown() && to.Mitre.IsNull() && len(from.Mitre.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Mitre, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Mitre = from.Mitre
	}
	if !from.Mitre.IsNull() && !from.Mitre.IsUnknown() {
		if toMitre, ok := to.GetMitre(ctx); ok {
			if fromMitre, ok := from.GetMitre(ctx); ok {
				// Recursively sync the fields of each Mitre element by position.
				for i := range toMitre {
					if i < len(fromMitre) {
						toMitre[i].SyncFieldsDuringCreateOrUpdate(ctx, fromMitre[i])
					}
				}
				to.SetMitre(ctx, toMitre)
			}
		}
	}
	if !from.Output.IsNull() && !from.Output.IsUnknown() {
		if toOutput, ok := to.GetOutput(ctx); ok {
			if fromOutput, ok := from.GetOutput(ctx); ok {
				// Recursively sync the fields of Output
				toOutput.SyncFieldsDuringCreateOrUpdate(ctx, fromOutput)
				to.SetOutput(ctx, toOutput)
			}
		}
	}
	if !from.References.IsNull() && !from.References.IsUnknown() && to.References.IsNull() && len(from.References.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for References, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.References = from.References
	}
	if !from.Schedule.IsNull() && !from.Schedule.IsUnknown() {
		if toSchedule, ok := to.GetSchedule(ctx); ok {
			if fromSchedule, ok := from.GetSchedule(ctx); ok {
				// Recursively sync the fields of Schedule
				toSchedule.SyncFieldsDuringCreateOrUpdate(ctx, fromSchedule)
				to.SetSchedule(ctx, toSchedule)
			}
		}
	}
	if !from.Streaming.IsNull() && !from.Streaming.IsUnknown() {
		if toStreaming, ok := to.GetStreaming(ctx); ok {
			if fromStreaming, ok := from.GetStreaming(ctx); ok {
				// Recursively sync the fields of Streaming
				toStreaming.SyncFieldsDuringCreateOrUpdate(ctx, fromStreaming)
				to.SetStreaming(ctx, toStreaming)
			}
		}
	}
	if !from.TableParameters.IsNull() && !from.TableParameters.IsUnknown() && to.TableParameters.IsNull() && len(from.TableParameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for TableParameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.TableParameters = from.TableParameters
	}
	if !from.TableParameters.IsNull() && !from.TableParameters.IsUnknown() {
		if toTableParameters, ok := to.GetTableParameters(ctx); ok {
			if fromTableParameters, ok := from.GetTableParameters(ctx); ok {
				for key, entry := range toTableParameters {
					if prior, ok := fromTableParameters[key]; ok {
						entry.SyncFieldsDuringCreateOrUpdate(ctx, prior)
						toTableParameters[key] = entry
					}
				}
				to.SetTableParameters(ctx, toTableParameters)
			}
		}
	}
	if !from.Timerange.IsNull() && !from.Timerange.IsUnknown() {
		if toTimerange, ok := to.GetTimerange(ctx); ok {
			if fromTimerange, ok := from.GetTimerange(ctx); ok {
				// Recursively sync the fields of Timerange
				toTimerange.SyncFieldsDuringCreateOrUpdate(ctx, fromTimerange)
				to.SetTimerange(ctx, toTimerange)
			}
		}
	}
}

func (to *ContentLibraryRuleTemplate) SyncFieldsDuringRead(ctx context.Context, from ContentLibraryRuleTemplate) {
	if !from.Annotations.IsNull() && !from.Annotations.IsUnknown() && to.Annotations.IsNull() && len(from.Annotations.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Annotations, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Annotations = from.Annotations
	}
	if !from.Batch.IsNull() && !from.Batch.IsUnknown() {
		if toBatch, ok := to.GetBatch(ctx); ok {
			if fromBatch, ok := from.GetBatch(ctx); ok {
				toBatch.SyncFieldsDuringRead(ctx, fromBatch)
				to.SetBatch(ctx, toBatch)
			}
		}
	}
	if !from.Mitre.IsNull() && !from.Mitre.IsUnknown() && to.Mitre.IsNull() && len(from.Mitre.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Mitre, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Mitre = from.Mitre
	}
	if !from.Mitre.IsNull() && !from.Mitre.IsUnknown() {
		if toMitre, ok := to.GetMitre(ctx); ok {
			if fromMitre, ok := from.GetMitre(ctx); ok {
				for i := range toMitre {
					if i < len(fromMitre) {
						toMitre[i].SyncFieldsDuringRead(ctx, fromMitre[i])
					}
				}
				to.SetMitre(ctx, toMitre)
			}
		}
	}
	if !from.Output.IsNull() && !from.Output.IsUnknown() {
		if toOutput, ok := to.GetOutput(ctx); ok {
			if fromOutput, ok := from.GetOutput(ctx); ok {
				toOutput.SyncFieldsDuringRead(ctx, fromOutput)
				to.SetOutput(ctx, toOutput)
			}
		}
	}
	if !from.References.IsNull() && !from.References.IsUnknown() && to.References.IsNull() && len(from.References.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for References, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.References = from.References
	}
	if !from.Schedule.IsNull() && !from.Schedule.IsUnknown() {
		if toSchedule, ok := to.GetSchedule(ctx); ok {
			if fromSchedule, ok := from.GetSchedule(ctx); ok {
				toSchedule.SyncFieldsDuringRead(ctx, fromSchedule)
				to.SetSchedule(ctx, toSchedule)
			}
		}
	}
	if !from.Streaming.IsNull() && !from.Streaming.IsUnknown() {
		if toStreaming, ok := to.GetStreaming(ctx); ok {
			if fromStreaming, ok := from.GetStreaming(ctx); ok {
				toStreaming.SyncFieldsDuringRead(ctx, fromStreaming)
				to.SetStreaming(ctx, toStreaming)
			}
		}
	}
	if !from.TableParameters.IsNull() && !from.TableParameters.IsUnknown() && to.TableParameters.IsNull() && len(from.TableParameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for TableParameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.TableParameters = from.TableParameters
	}
	if !from.TableParameters.IsNull() && !from.TableParameters.IsUnknown() {
		if toTableParameters, ok := to.GetTableParameters(ctx); ok {
			if fromTableParameters, ok := from.GetTableParameters(ctx); ok {
				for key, entry := range toTableParameters {
					if prior, ok := fromTableParameters[key]; ok {
						entry.SyncFieldsDuringRead(ctx, prior)
						toTableParameters[key] = entry
					}
				}
				to.SetTableParameters(ctx, toTableParameters)
			}
		}
	}
	if !from.Timerange.IsNull() && !from.Timerange.IsUnknown() {
		if toTimerange, ok := to.GetTimerange(ctx); ok {
			if fromTimerange, ok := from.GetTimerange(ctx); ok {
				toTimerange.SyncFieldsDuringRead(ctx, fromTimerange)
				to.SetTimerange(ctx, toTimerange)
			}
		}
	}
}

func (m ContentLibraryRuleTemplate) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["annotations"] = attrs["annotations"].SetComputed()
	attrs["batch"] = attrs["batch"].SetComputed()
	attrs["catalog_name"] = attrs["catalog_name"].SetComputed()
	attrs["category"] = attrs["category"].SetComputed()
	attrs["deduplication"] = attrs["deduplication"].SetComputed()
	attrs["deduplication_time_window"] = attrs["deduplication_time_window"].SetComputed()
	attrs["description"] = attrs["description"].SetComputed()
	attrs["fidelity"] = attrs["fidelity"].SetComputed()
	attrs["mitre"] = attrs["mitre"].SetComputed()
	attrs["objective"] = attrs["objective"].SetComputed()
	attrs["output"] = attrs["output"].SetComputed()
	attrs["references"] = attrs["references"].SetComputed()
	attrs["runbook"] = attrs["runbook"].SetComputed()
	attrs["schedule"] = attrs["schedule"].SetComputed()
	attrs["schema_name"] = attrs["schema_name"].SetComputed()
	attrs["streaming"] = attrs["streaming"].SetComputed()
	attrs["suppress_until_time"] = attrs["suppress_until_time"].SetComputed()
	attrs["table_parameters"] = attrs["table_parameters"].SetComputed()
	attrs["timerange"] = attrs["timerange"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ContentLibraryRuleTemplate.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ContentLibraryRuleTemplate) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"annotations":      reflect.TypeFor[types.String](),
		"batch":            reflect.TypeFor[RuleInputBatch](),
		"mitre":            reflect.TypeFor[RuleMitreMapping](),
		"output":           reflect.TypeFor[RuleOutput](),
		"references":       reflect.TypeFor[types.String](),
		"schedule":         reflect.TypeFor[RuleSchedule](),
		"streaming":        reflect.TypeFor[RuleInputStreaming](),
		"table_parameters": reflect.TypeFor[ContentLibraryTableParameter](),
		"timerange":        reflect.TypeFor[RuleTimeRange](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ContentLibraryRuleTemplate
// only implements ToObjectValue() and Type().
func (m ContentLibraryRuleTemplate) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"annotations":               m.Annotations,
			"batch":                     m.Batch,
			"catalog_name":              m.CatalogName,
			"category":                  m.Category,
			"deduplication":             m.Deduplication,
			"deduplication_time_window": m.DeduplicationTimeWindow,
			"description":               m.Description,
			"fidelity":                  m.Fidelity,
			"mitre":                     m.Mitre,
			"objective":                 m.Objective,
			"output":                    m.Output,
			"references":                m.References,
			"runbook":                   m.Runbook,
			"schedule":                  m.Schedule,
			"schema_name":               m.SchemaName,
			"streaming":                 m.Streaming,
			"suppress_until_time":       m.SuppressUntilTime,
			"table_parameters":          m.TableParameters,
			"timerange":                 m.Timerange,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ContentLibraryRuleTemplate) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"annotations": basetypes.MapType{
				ElemType: types.StringType,
			},
			"batch":                     RuleInputBatch{}.Type(ctx),
			"catalog_name":              types.StringType,
			"category":                  types.StringType,
			"deduplication":             types.StringType,
			"deduplication_time_window": types.StringType,
			"description":               types.StringType,
			"fidelity":                  types.StringType,
			"mitre": basetypes.ListType{
				ElemType: RuleMitreMapping{}.Type(ctx),
			},
			"objective": types.StringType,
			"output":    RuleOutput{}.Type(ctx),
			"references": basetypes.ListType{
				ElemType: types.StringType,
			},
			"runbook":             types.StringType,
			"schedule":            RuleSchedule{}.Type(ctx),
			"schema_name":         types.StringType,
			"streaming":           RuleInputStreaming{}.Type(ctx),
			"suppress_until_time": timetypes.RFC3339{}.Type(ctx),
			"table_parameters": basetypes.MapType{
				ElemType: ContentLibraryTableParameter{}.Type(ctx),
			},
			"timerange": RuleTimeRange{}.Type(ctx),
		},
	}
}

// GetAnnotations returns the value of the Annotations field in ContentLibraryRuleTemplate as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRuleTemplate) GetAnnotations(ctx context.Context) (map[string]types.String, bool) {
	if m.Annotations.IsNull() || m.Annotations.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Annotations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAnnotations sets the value of the Annotations field in ContentLibraryRuleTemplate.
func (m *ContentLibraryRuleTemplate) SetAnnotations(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["annotations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Annotations = types.MapValueMust(t, vs)
}

// GetBatch returns the value of the Batch field in ContentLibraryRuleTemplate as
// a RuleInputBatch value.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRuleTemplate) GetBatch(ctx context.Context) (RuleInputBatch, bool) {
	var e RuleInputBatch
	if m.Batch.IsNull() || m.Batch.IsUnknown() {
		return e, false
	}
	var v RuleInputBatch
	d := m.Batch.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBatch sets the value of the Batch field in ContentLibraryRuleTemplate.
func (m *ContentLibraryRuleTemplate) SetBatch(ctx context.Context, v RuleInputBatch) {
	vs := v.ToObjectValue(ctx)
	m.Batch = vs
}

// GetMitre returns the value of the Mitre field in ContentLibraryRuleTemplate as
// a slice of RuleMitreMapping values.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRuleTemplate) GetMitre(ctx context.Context) ([]RuleMitreMapping, bool) {
	if m.Mitre.IsNull() || m.Mitre.IsUnknown() {
		return nil, false
	}
	var v []RuleMitreMapping
	d := m.Mitre.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMitre sets the value of the Mitre field in ContentLibraryRuleTemplate.
func (m *ContentLibraryRuleTemplate) SetMitre(ctx context.Context, v []RuleMitreMapping) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["mitre"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Mitre = types.ListValueMust(t, vs)
}

// GetOutput returns the value of the Output field in ContentLibraryRuleTemplate as
// a RuleOutput value.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRuleTemplate) GetOutput(ctx context.Context) (RuleOutput, bool) {
	var e RuleOutput
	if m.Output.IsNull() || m.Output.IsUnknown() {
		return e, false
	}
	var v RuleOutput
	d := m.Output.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOutput sets the value of the Output field in ContentLibraryRuleTemplate.
func (m *ContentLibraryRuleTemplate) SetOutput(ctx context.Context, v RuleOutput) {
	vs := v.ToObjectValue(ctx)
	m.Output = vs
}

// GetReferences returns the value of the References field in ContentLibraryRuleTemplate as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRuleTemplate) GetReferences(ctx context.Context) ([]types.String, bool) {
	if m.References.IsNull() || m.References.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.References.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetReferences sets the value of the References field in ContentLibraryRuleTemplate.
func (m *ContentLibraryRuleTemplate) SetReferences(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["references"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.References = types.ListValueMust(t, vs)
}

// GetSchedule returns the value of the Schedule field in ContentLibraryRuleTemplate as
// a RuleSchedule value.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRuleTemplate) GetSchedule(ctx context.Context) (RuleSchedule, bool) {
	var e RuleSchedule
	if m.Schedule.IsNull() || m.Schedule.IsUnknown() {
		return e, false
	}
	var v RuleSchedule
	d := m.Schedule.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSchedule sets the value of the Schedule field in ContentLibraryRuleTemplate.
func (m *ContentLibraryRuleTemplate) SetSchedule(ctx context.Context, v RuleSchedule) {
	vs := v.ToObjectValue(ctx)
	m.Schedule = vs
}

// GetStreaming returns the value of the Streaming field in ContentLibraryRuleTemplate as
// a RuleInputStreaming value.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRuleTemplate) GetStreaming(ctx context.Context) (RuleInputStreaming, bool) {
	var e RuleInputStreaming
	if m.Streaming.IsNull() || m.Streaming.IsUnknown() {
		return e, false
	}
	var v RuleInputStreaming
	d := m.Streaming.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetStreaming sets the value of the Streaming field in ContentLibraryRuleTemplate.
func (m *ContentLibraryRuleTemplate) SetStreaming(ctx context.Context, v RuleInputStreaming) {
	vs := v.ToObjectValue(ctx)
	m.Streaming = vs
}

// GetTableParameters returns the value of the TableParameters field in ContentLibraryRuleTemplate as
// a map of string to ContentLibraryTableParameter values.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRuleTemplate) GetTableParameters(ctx context.Context) (map[string]ContentLibraryTableParameter, bool) {
	if m.TableParameters.IsNull() || m.TableParameters.IsUnknown() {
		return nil, false
	}
	var v map[string]ContentLibraryTableParameter
	d := m.TableParameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTableParameters sets the value of the TableParameters field in ContentLibraryRuleTemplate.
func (m *ContentLibraryRuleTemplate) SetTableParameters(ctx context.Context, v map[string]ContentLibraryTableParameter) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e.ToObjectValue(ctx)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["table_parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TableParameters = types.MapValueMust(t, vs)
}

// GetTimerange returns the value of the Timerange field in ContentLibraryRuleTemplate as
// a RuleTimeRange value.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryRuleTemplate) GetTimerange(ctx context.Context) (RuleTimeRange, bool) {
	var e RuleTimeRange
	if m.Timerange.IsNull() || m.Timerange.IsUnknown() {
		return e, false
	}
	var v RuleTimeRange
	d := m.Timerange.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTimerange sets the value of the Timerange field in ContentLibraryRuleTemplate.
func (m *ContentLibraryRuleTemplate) SetTimerange(ctx context.Context, v RuleTimeRange) {
	vs := v.ToObjectValue(ctx)
	m.Timerange = vs
}

// One table placeholder a library rule declares.
type ContentLibraryTableParameter struct {
	// Friendly label for the placeholder.
	DisplayName types.String `tfsdk:"display_name"`
	// Parser IDs whose tables may satisfy this placeholder. Always non-empty.
	ParserIds types.List `tfsdk:"parser_ids"`
}

func (to *ContentLibraryTableParameter) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ContentLibraryTableParameter) {
	if !from.ParserIds.IsNull() && !from.ParserIds.IsUnknown() && to.ParserIds.IsNull() && len(from.ParserIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ParserIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ParserIds = from.ParserIds
	}
}

func (to *ContentLibraryTableParameter) SyncFieldsDuringRead(ctx context.Context, from ContentLibraryTableParameter) {
	if !from.ParserIds.IsNull() && !from.ParserIds.IsUnknown() && to.ParserIds.IsNull() && len(from.ParserIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ParserIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ParserIds = from.ParserIds
	}
}

func (m ContentLibraryTableParameter) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["display_name"] = attrs["display_name"].SetComputed()
	attrs["parser_ids"] = attrs["parser_ids"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ContentLibraryTableParameter.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ContentLibraryTableParameter) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"parser_ids": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ContentLibraryTableParameter
// only implements ToObjectValue() and Type().
func (m ContentLibraryTableParameter) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"display_name": m.DisplayName,
			"parser_ids":   m.ParserIds,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ContentLibraryTableParameter) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"display_name": types.StringType,
			"parser_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetParserIds returns the value of the ParserIds field in ContentLibraryTableParameter as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ContentLibraryTableParameter) GetParserIds(ctx context.Context) ([]types.String, bool) {
	if m.ParserIds.IsNull() || m.ParserIds.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ParserIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParserIds sets the value of the ParserIds field in ContentLibraryTableParameter.
func (m *ContentLibraryTableParameter) SetParserIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parser_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ParserIds = types.ListValueMust(t, vs)
}

// Reference to the ContentPack (and pack version) a resource was originally
// installed from.
type ContentPackReference struct {
	// UUID of the content pack.
	Uuid types.String `tfsdk:"uuid"`
	// Pack version the resource was installed from.
	Version types.String `tfsdk:"version"`
}

func (to *ContentPackReference) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ContentPackReference) {
}

func (to *ContentPackReference) SyncFieldsDuringRead(ctx context.Context, from ContentPackReference) {
}

func (m ContentPackReference) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["uuid"] = attrs["uuid"].SetComputed()
	attrs["version"] = attrs["version"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ContentPackReference.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ContentPackReference) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ContentPackReference
// only implements ToObjectValue() and Type().
func (m ContentPackReference) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"uuid":    m.Uuid,
			"version": m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ContentPackReference) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"uuid":    types.StringType,
			"version": types.StringType,
		},
	}
}

type CreateDatasourceRequest struct {
	Datasource types.Object `tfsdk:"datasource"`
}

func (to *CreateDatasourceRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateDatasourceRequest) {
	if !from.Datasource.IsNull() && !from.Datasource.IsUnknown() {
		if toDatasource, ok := to.GetDatasource(ctx); ok {
			if fromDatasource, ok := from.GetDatasource(ctx); ok {
				// Recursively sync the fields of Datasource
				toDatasource.SyncFieldsDuringCreateOrUpdate(ctx, fromDatasource)
				to.SetDatasource(ctx, toDatasource)
			}
		}
	}
}

func (to *CreateDatasourceRequest) SyncFieldsDuringRead(ctx context.Context, from CreateDatasourceRequest) {
	if !from.Datasource.IsNull() && !from.Datasource.IsUnknown() {
		if toDatasource, ok := to.GetDatasource(ctx); ok {
			if fromDatasource, ok := from.GetDatasource(ctx); ok {
				toDatasource.SyncFieldsDuringRead(ctx, fromDatasource)
				to.SetDatasource(ctx, toDatasource)
			}
		}
	}
}

func (m CreateDatasourceRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["datasource"] = attrs["datasource"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateDatasourceRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateDatasourceRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"datasource": reflect.TypeFor[Datasource](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateDatasourceRequest
// only implements ToObjectValue() and Type().
func (m CreateDatasourceRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"datasource": m.Datasource,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateDatasourceRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"datasource": Datasource{}.Type(ctx),
		},
	}
}

// GetDatasource returns the value of the Datasource field in CreateDatasourceRequest as
// a Datasource value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateDatasourceRequest) GetDatasource(ctx context.Context) (Datasource, bool) {
	var e Datasource
	if m.Datasource.IsNull() || m.Datasource.IsUnknown() {
		return e, false
	}
	var v Datasource
	d := m.Datasource.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDatasource sets the value of the Datasource field in CreateDatasourceRequest.
func (m *CreateDatasourceRequest) SetDatasource(ctx context.Context, v Datasource) {
	vs := v.ToObjectValue(ctx)
	m.Datasource = vs
}

type CreateParserRequest struct {
	// The parser to create. `spec` and `description` become version 1.
	Parser types.Object `tfsdk:"parser"`
}

func (to *CreateParserRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateParserRequest) {
	if !from.Parser.IsNull() && !from.Parser.IsUnknown() {
		if toParser, ok := to.GetParser(ctx); ok {
			if fromParser, ok := from.GetParser(ctx); ok {
				// Recursively sync the fields of Parser
				toParser.SyncFieldsDuringCreateOrUpdate(ctx, fromParser)
				to.SetParser(ctx, toParser)
			}
		}
	}
}

func (to *CreateParserRequest) SyncFieldsDuringRead(ctx context.Context, from CreateParserRequest) {
	if !from.Parser.IsNull() && !from.Parser.IsUnknown() {
		if toParser, ok := to.GetParser(ctx); ok {
			if fromParser, ok := from.GetParser(ctx); ok {
				toParser.SyncFieldsDuringRead(ctx, fromParser)
				to.SetParser(ctx, toParser)
			}
		}
	}
}

func (m CreateParserRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parser"] = attrs["parser"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateParserRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateParserRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"parser": reflect.TypeFor[Parser](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateParserRequest
// only implements ToObjectValue() and Type().
func (m CreateParserRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"parser": m.Parser,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateParserRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"parser": Parser{}.Type(ctx),
		},
	}
}

// GetParser returns the value of the Parser field in CreateParserRequest as
// a Parser value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateParserRequest) GetParser(ctx context.Context) (Parser, bool) {
	var e Parser
	if m.Parser.IsNull() || m.Parser.IsUnknown() {
		return e, false
	}
	var v Parser
	d := m.Parser.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParser sets the value of the Parser field in CreateParserRequest.
func (m *CreateParserRequest) SetParser(ctx context.Context, v Parser) {
	vs := v.ToObjectValue(ctx)
	m.Parser = vs
}

type CreateParserVersionRequest struct {
	// Resource name of the parser to append a version to. Format:
	// `parsers/{parser_id}`.
	Parent types.String `tfsdk:"-"`
	// The version to append.
	ParserVersion types.Object `tfsdk:"parser_version"`
}

func (to *CreateParserVersionRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateParserVersionRequest) {
	if !from.ParserVersion.IsNull() && !from.ParserVersion.IsUnknown() {
		if toParserVersion, ok := to.GetParserVersion(ctx); ok {
			if fromParserVersion, ok := from.GetParserVersion(ctx); ok {
				// Recursively sync the fields of ParserVersion
				toParserVersion.SyncFieldsDuringCreateOrUpdate(ctx, fromParserVersion)
				to.SetParserVersion(ctx, toParserVersion)
			}
		}
	}
}

func (to *CreateParserVersionRequest) SyncFieldsDuringRead(ctx context.Context, from CreateParserVersionRequest) {
	if !from.ParserVersion.IsNull() && !from.ParserVersion.IsUnknown() {
		if toParserVersion, ok := to.GetParserVersion(ctx); ok {
			if fromParserVersion, ok := from.GetParserVersion(ctx); ok {
				toParserVersion.SyncFieldsDuringRead(ctx, fromParserVersion)
				to.SetParserVersion(ctx, toParserVersion)
			}
		}
	}
}

func (m CreateParserVersionRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parser_version"] = attrs["parser_version"].SetRequired()
	attrs["parent"] = attrs["parent"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateParserVersionRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateParserVersionRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"parser_version": reflect.TypeFor[ParserVersion](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateParserVersionRequest
// only implements ToObjectValue() and Type().
func (m CreateParserVersionRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"parent":         m.Parent,
			"parser_version": m.ParserVersion,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateParserVersionRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"parent":         types.StringType,
			"parser_version": ParserVersion{}.Type(ctx),
		},
	}
}

// GetParserVersion returns the value of the ParserVersion field in CreateParserVersionRequest as
// a ParserVersion value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateParserVersionRequest) GetParserVersion(ctx context.Context) (ParserVersion, bool) {
	var e ParserVersion
	if m.ParserVersion.IsNull() || m.ParserVersion.IsUnknown() {
		return e, false
	}
	var v ParserVersion
	d := m.ParserVersion.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParserVersion sets the value of the ParserVersion field in CreateParserVersionRequest.
func (m *CreateParserVersionRequest) SetParserVersion(ctx context.Context, v ParserVersion) {
	vs := v.ToObjectValue(ctx)
	m.ParserVersion = vs
}

type CreateRuleRequest struct {
	// The rule to create. Server-assigned fields (`name`, `rule_id`,
	// timestamps, `etag`, …) are ignored on the request.
	Rule types.Object `tfsdk:"rule"`
}

func (to *CreateRuleRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateRuleRequest) {
	if !from.Rule.IsNull() && !from.Rule.IsUnknown() {
		if toRule, ok := to.GetRule(ctx); ok {
			if fromRule, ok := from.GetRule(ctx); ok {
				// Recursively sync the fields of Rule
				toRule.SyncFieldsDuringCreateOrUpdate(ctx, fromRule)
				to.SetRule(ctx, toRule)
			}
		}
	}
}

func (to *CreateRuleRequest) SyncFieldsDuringRead(ctx context.Context, from CreateRuleRequest) {
	if !from.Rule.IsNull() && !from.Rule.IsUnknown() {
		if toRule, ok := to.GetRule(ctx); ok {
			if fromRule, ok := from.GetRule(ctx); ok {
				toRule.SyncFieldsDuringRead(ctx, fromRule)
				to.SetRule(ctx, toRule)
			}
		}
	}
}

func (m CreateRuleRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["rule"] = attrs["rule"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateRuleRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateRuleRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"rule": reflect.TypeFor[Rule](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateRuleRequest
// only implements ToObjectValue() and Type().
func (m CreateRuleRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"rule": m.Rule,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateRuleRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"rule": Rule{}.Type(ctx),
		},
	}
}

// GetRule returns the value of the Rule field in CreateRuleRequest as
// a Rule value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateRuleRequest) GetRule(ctx context.Context) (Rule, bool) {
	var e Rule
	if m.Rule.IsNull() || m.Rule.IsUnknown() {
		return e, false
	}
	var v Rule
	d := m.Rule.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRule sets the value of the Rule field in CreateRuleRequest.
func (m *CreateRuleRequest) SetRule(ctx context.Context, v Rule) {
	vs := v.ToObjectValue(ctx)
	m.Rule = vs
}

// Promotes the object in a Cribl event's `_raw` field to the event body.
type CriblEnvelope struct {
	// Whether to retain every field outside `_raw` under `data.lw_header`. The
	// event in `_raw` remains at the root. When retained, this header replaces
	// an existing `lw_header` field in that event. Must be set explicitly.
	HeaderRetention types.Bool `tfsdk:"header_retention"`
	// Format-specific configuration for `_raw`. Must be specified explicitly.
	InputFormat types.Object `tfsdk:"input_format"`
}

func (to *CriblEnvelope) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CriblEnvelope) {
	if !from.InputFormat.IsNull() && !from.InputFormat.IsUnknown() {
		if toInputFormat, ok := to.GetInputFormat(ctx); ok {
			if fromInputFormat, ok := from.GetInputFormat(ctx); ok {
				// Recursively sync the fields of InputFormat
				toInputFormat.SyncFieldsDuringCreateOrUpdate(ctx, fromInputFormat)
				to.SetInputFormat(ctx, toInputFormat)
			}
		}
	}
}

func (to *CriblEnvelope) SyncFieldsDuringRead(ctx context.Context, from CriblEnvelope) {
	if !from.InputFormat.IsNull() && !from.InputFormat.IsUnknown() {
		if toInputFormat, ok := to.GetInputFormat(ctx); ok {
			if fromInputFormat, ok := from.GetInputFormat(ctx); ok {
				toInputFormat.SyncFieldsDuringRead(ctx, fromInputFormat)
				to.SetInputFormat(ctx, toInputFormat)
			}
		}
	}
}

func (m CriblEnvelope) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["header_retention"] = attrs["header_retention"].SetOptional()
	attrs["input_format"] = attrs["input_format"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CriblEnvelope.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CriblEnvelope) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"input_format": reflect.TypeFor[CriblEnvelopeInputFormat](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CriblEnvelope
// only implements ToObjectValue() and Type().
func (m CriblEnvelope) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"header_retention": m.HeaderRetention,
			"input_format":     m.InputFormat,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CriblEnvelope) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"header_retention": types.BoolType,
			"input_format":     CriblEnvelopeInputFormat{}.Type(ctx),
		},
	}
}

// GetInputFormat returns the value of the InputFormat field in CriblEnvelope as
// a CriblEnvelopeInputFormat value.
// If the field is unknown or null, the boolean return value is false.
func (m *CriblEnvelope) GetInputFormat(ctx context.Context) (CriblEnvelopeInputFormat, bool) {
	var e CriblEnvelopeInputFormat
	if m.InputFormat.IsNull() || m.InputFormat.IsUnknown() {
		return e, false
	}
	var v CriblEnvelopeInputFormat
	d := m.InputFormat.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetInputFormat sets the value of the InputFormat field in CriblEnvelope.
func (m *CriblEnvelope) SetInputFormat(ctx context.Context, v CriblEnvelopeInputFormat) {
	vs := v.ToObjectValue(ctx)
	m.InputFormat = vs
}

// Format of the event held in `_raw`. Exactly one variant must be set.
type CriblEnvelopeInputFormat struct {
	// `_raw` is a single CSV row with from_csv options.
	Csv types.Object `tfsdk:"csv"`
	// `_raw` is already a JSON object.
	JsonObject types.Object `tfsdk:"json_object"`
	// `_raw` is a string containing an encoded JSON object.
	JsonString types.Object `tfsdk:"json_string"`
	// `_raw` is a single XML event with XML-specific options.
	Xml types.Object `tfsdk:"xml"`
}

func (to *CriblEnvelopeInputFormat) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CriblEnvelopeInputFormat) {
	if !from.Csv.IsNull() && !from.Csv.IsUnknown() {
		if toCsv, ok := to.GetCsv(ctx); ok {
			if fromCsv, ok := from.GetCsv(ctx); ok {
				// Recursively sync the fields of Csv
				toCsv.SyncFieldsDuringCreateOrUpdate(ctx, fromCsv)
				to.SetCsv(ctx, toCsv)
			}
		}
	}
	if !from.JsonObject.IsNull() && !from.JsonObject.IsUnknown() {
		if toJsonObject, ok := to.GetJsonObject(ctx); ok {
			if fromJsonObject, ok := from.GetJsonObject(ctx); ok {
				// Recursively sync the fields of JsonObject
				toJsonObject.SyncFieldsDuringCreateOrUpdate(ctx, fromJsonObject)
				to.SetJsonObject(ctx, toJsonObject)
			}
		}
	}
	if !from.JsonString.IsNull() && !from.JsonString.IsUnknown() {
		if toJsonString, ok := to.GetJsonString(ctx); ok {
			if fromJsonString, ok := from.GetJsonString(ctx); ok {
				// Recursively sync the fields of JsonString
				toJsonString.SyncFieldsDuringCreateOrUpdate(ctx, fromJsonString)
				to.SetJsonString(ctx, toJsonString)
			}
		}
	}
	if !from.Xml.IsNull() && !from.Xml.IsUnknown() {
		if toXml, ok := to.GetXml(ctx); ok {
			if fromXml, ok := from.GetXml(ctx); ok {
				// Recursively sync the fields of Xml
				toXml.SyncFieldsDuringCreateOrUpdate(ctx, fromXml)
				to.SetXml(ctx, toXml)
			}
		}
	}
}

func (to *CriblEnvelopeInputFormat) SyncFieldsDuringRead(ctx context.Context, from CriblEnvelopeInputFormat) {
	if !from.Csv.IsNull() && !from.Csv.IsUnknown() {
		if toCsv, ok := to.GetCsv(ctx); ok {
			if fromCsv, ok := from.GetCsv(ctx); ok {
				toCsv.SyncFieldsDuringRead(ctx, fromCsv)
				to.SetCsv(ctx, toCsv)
			}
		}
	}
	if !from.JsonObject.IsNull() && !from.JsonObject.IsUnknown() {
		if toJsonObject, ok := to.GetJsonObject(ctx); ok {
			if fromJsonObject, ok := from.GetJsonObject(ctx); ok {
				toJsonObject.SyncFieldsDuringRead(ctx, fromJsonObject)
				to.SetJsonObject(ctx, toJsonObject)
			}
		}
	}
	if !from.JsonString.IsNull() && !from.JsonString.IsUnknown() {
		if toJsonString, ok := to.GetJsonString(ctx); ok {
			if fromJsonString, ok := from.GetJsonString(ctx); ok {
				toJsonString.SyncFieldsDuringRead(ctx, fromJsonString)
				to.SetJsonString(ctx, toJsonString)
			}
		}
	}
	if !from.Xml.IsNull() && !from.Xml.IsUnknown() {
		if toXml, ok := to.GetXml(ctx); ok {
			if fromXml, ok := from.GetXml(ctx); ok {
				toXml.SyncFieldsDuringRead(ctx, fromXml)
				to.SetXml(ctx, toXml)
			}
		}
	}
}

func (m CriblEnvelopeInputFormat) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["csv"] = attrs["csv"].SetOptional()
	attrs["json_object"] = attrs["json_object"].SetOptional()
	attrs["json_string"] = attrs["json_string"].SetOptional()
	attrs["xml"] = attrs["xml"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CriblEnvelopeInputFormat.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CriblEnvelopeInputFormat) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"csv":         reflect.TypeFor[CriblEnvelopeInputFormatCsv](),
		"json_object": reflect.TypeFor[CriblEnvelopeInputFormatJsonObject](),
		"json_string": reflect.TypeFor[CriblEnvelopeInputFormatJsonString](),
		"xml":         reflect.TypeFor[CriblEnvelopeInputFormatXml](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CriblEnvelopeInputFormat
// only implements ToObjectValue() and Type().
func (m CriblEnvelopeInputFormat) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"csv":         m.Csv,
			"json_object": m.JsonObject,
			"json_string": m.JsonString,
			"xml":         m.Xml,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CriblEnvelopeInputFormat) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"csv":         CriblEnvelopeInputFormatCsv{}.Type(ctx),
			"json_object": CriblEnvelopeInputFormatJsonObject{}.Type(ctx),
			"json_string": CriblEnvelopeInputFormatJsonString{}.Type(ctx),
			"xml":         CriblEnvelopeInputFormatXml{}.Type(ctx),
		},
	}
}

// GetCsv returns the value of the Csv field in CriblEnvelopeInputFormat as
// a CriblEnvelopeInputFormatCsv value.
// If the field is unknown or null, the boolean return value is false.
func (m *CriblEnvelopeInputFormat) GetCsv(ctx context.Context) (CriblEnvelopeInputFormatCsv, bool) {
	var e CriblEnvelopeInputFormatCsv
	if m.Csv.IsNull() || m.Csv.IsUnknown() {
		return e, false
	}
	var v CriblEnvelopeInputFormatCsv
	d := m.Csv.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCsv sets the value of the Csv field in CriblEnvelopeInputFormat.
func (m *CriblEnvelopeInputFormat) SetCsv(ctx context.Context, v CriblEnvelopeInputFormatCsv) {
	vs := v.ToObjectValue(ctx)
	m.Csv = vs
}

// GetJsonObject returns the value of the JsonObject field in CriblEnvelopeInputFormat as
// a CriblEnvelopeInputFormatJsonObject value.
// If the field is unknown or null, the boolean return value is false.
func (m *CriblEnvelopeInputFormat) GetJsonObject(ctx context.Context) (CriblEnvelopeInputFormatJsonObject, bool) {
	var e CriblEnvelopeInputFormatJsonObject
	if m.JsonObject.IsNull() || m.JsonObject.IsUnknown() {
		return e, false
	}
	var v CriblEnvelopeInputFormatJsonObject
	d := m.JsonObject.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetJsonObject sets the value of the JsonObject field in CriblEnvelopeInputFormat.
func (m *CriblEnvelopeInputFormat) SetJsonObject(ctx context.Context, v CriblEnvelopeInputFormatJsonObject) {
	vs := v.ToObjectValue(ctx)
	m.JsonObject = vs
}

// GetJsonString returns the value of the JsonString field in CriblEnvelopeInputFormat as
// a CriblEnvelopeInputFormatJsonString value.
// If the field is unknown or null, the boolean return value is false.
func (m *CriblEnvelopeInputFormat) GetJsonString(ctx context.Context) (CriblEnvelopeInputFormatJsonString, bool) {
	var e CriblEnvelopeInputFormatJsonString
	if m.JsonString.IsNull() || m.JsonString.IsUnknown() {
		return e, false
	}
	var v CriblEnvelopeInputFormatJsonString
	d := m.JsonString.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetJsonString sets the value of the JsonString field in CriblEnvelopeInputFormat.
func (m *CriblEnvelopeInputFormat) SetJsonString(ctx context.Context, v CriblEnvelopeInputFormatJsonString) {
	vs := v.ToObjectValue(ctx)
	m.JsonString = vs
}

// GetXml returns the value of the Xml field in CriblEnvelopeInputFormat as
// a CriblEnvelopeInputFormatXml value.
// If the field is unknown or null, the boolean return value is false.
func (m *CriblEnvelopeInputFormat) GetXml(ctx context.Context) (CriblEnvelopeInputFormatXml, bool) {
	var e CriblEnvelopeInputFormatXml
	if m.Xml.IsNull() || m.Xml.IsUnknown() {
		return e, false
	}
	var v CriblEnvelopeInputFormatXml
	d := m.Xml.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetXml sets the value of the Xml field in CriblEnvelopeInputFormat.
func (m *CriblEnvelopeInputFormat) SetXml(ctx context.Context, v CriblEnvelopeInputFormatXml) {
	vs := v.ToObjectValue(ctx)
	m.Xml = vs
}

// `_raw` contains one CSV row.
type CriblEnvelopeInputFormatCsv struct {
	// Parsing options supported by the from_csv function.
	Options types.Map `tfsdk:"options"`
}

func (to *CriblEnvelopeInputFormatCsv) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CriblEnvelopeInputFormatCsv) {
	if !from.Options.IsNull() && !from.Options.IsUnknown() && to.Options.IsNull() && len(from.Options.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Options, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Options = from.Options
	}
}

func (to *CriblEnvelopeInputFormatCsv) SyncFieldsDuringRead(ctx context.Context, from CriblEnvelopeInputFormatCsv) {
	if !from.Options.IsNull() && !from.Options.IsUnknown() && to.Options.IsNull() && len(from.Options.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Options, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Options = from.Options
	}
}

func (m CriblEnvelopeInputFormatCsv) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["options"] = attrs["options"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CriblEnvelopeInputFormatCsv.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CriblEnvelopeInputFormatCsv) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"options": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CriblEnvelopeInputFormatCsv
// only implements ToObjectValue() and Type().
func (m CriblEnvelopeInputFormatCsv) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"options": m.Options,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CriblEnvelopeInputFormatCsv) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"options": basetypes.MapType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetOptions returns the value of the Options field in CriblEnvelopeInputFormatCsv as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *CriblEnvelopeInputFormatCsv) GetOptions(ctx context.Context) (map[string]types.String, bool) {
	if m.Options.IsNull() || m.Options.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Options.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOptions sets the value of the Options field in CriblEnvelopeInputFormatCsv.
func (m *CriblEnvelopeInputFormatCsv) SetOptions(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Options = types.MapValueMust(t, vs)
}

// `_raw` is already a JSON object.
type CriblEnvelopeInputFormatJsonObject struct {
}

func (to *CriblEnvelopeInputFormatJsonObject) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CriblEnvelopeInputFormatJsonObject) {
}

func (to *CriblEnvelopeInputFormatJsonObject) SyncFieldsDuringRead(ctx context.Context, from CriblEnvelopeInputFormatJsonObject) {
}

func (m CriblEnvelopeInputFormatJsonObject) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CriblEnvelopeInputFormatJsonObject.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CriblEnvelopeInputFormatJsonObject) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CriblEnvelopeInputFormatJsonObject
// only implements ToObjectValue() and Type().
func (m CriblEnvelopeInputFormatJsonObject) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m CriblEnvelopeInputFormatJsonObject) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// `_raw` contains one JSON object encoded as a string.
type CriblEnvelopeInputFormatJsonString struct {
}

func (to *CriblEnvelopeInputFormatJsonString) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CriblEnvelopeInputFormatJsonString) {
}

func (to *CriblEnvelopeInputFormatJsonString) SyncFieldsDuringRead(ctx context.Context, from CriblEnvelopeInputFormatJsonString) {
}

func (m CriblEnvelopeInputFormatJsonString) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CriblEnvelopeInputFormatJsonString.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CriblEnvelopeInputFormatJsonString) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CriblEnvelopeInputFormatJsonString
// only implements ToObjectValue() and Type().
func (m CriblEnvelopeInputFormatJsonString) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m CriblEnvelopeInputFormatJsonString) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// `_raw` contains one XML event.
type CriblEnvelopeInputFormatXml struct {
	// Auto Loader XML parsing options.
	Options types.Map `tfsdk:"options"`
}

func (to *CriblEnvelopeInputFormatXml) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CriblEnvelopeInputFormatXml) {
	if !from.Options.IsNull() && !from.Options.IsUnknown() && to.Options.IsNull() && len(from.Options.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Options, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Options = from.Options
	}
}

func (to *CriblEnvelopeInputFormatXml) SyncFieldsDuringRead(ctx context.Context, from CriblEnvelopeInputFormatXml) {
	if !from.Options.IsNull() && !from.Options.IsUnknown() && to.Options.IsNull() && len(from.Options.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Options, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Options = from.Options
	}
}

func (m CriblEnvelopeInputFormatXml) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["options"] = attrs["options"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CriblEnvelopeInputFormatXml.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CriblEnvelopeInputFormatXml) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"options": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CriblEnvelopeInputFormatXml
// only implements ToObjectValue() and Type().
func (m CriblEnvelopeInputFormatXml) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"options": m.Options,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CriblEnvelopeInputFormatXml) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"options": basetypes.MapType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetOptions returns the value of the Options field in CriblEnvelopeInputFormatXml as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *CriblEnvelopeInputFormatXml) GetOptions(ctx context.Context) (map[string]types.String, bool) {
	if m.Options.IsNull() || m.Options.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Options.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOptions sets the value of the Options field in CriblEnvelopeInputFormatXml.
func (m *CriblEnvelopeInputFormatXml) SetOptions(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Options = types.MapValueMust(t, vs)
}

// A Lakewatch datasource: a pipeline that ingests security data and writes it
// to Unity Catalog tables.
//
// What a datasource ingests is defined by its ingestion method (`autoloader`,
// `unity_catalog_connection`, or `existing_table`), which sets how the data
// arrives, together with its `parsers`, which define the schemas that the
// arriving data is matched against and written as.
type Datasource struct {
	// Free-form key-value annotations on the datasource, managed by the client.
	Annotations types.Map `tfsdk:"annotations"`

	Autoloader types.Object `tfsdk:"autoloader"`
	// Name of the Unity Catalog catalog that contains the datasource. Required
	// on create and cannot be changed afterward. Reads return the value as
	// supplied; the catalog's current name is reported in
	// `effective_catalog_name`.
	CatalogName types.String `tfsdk:"catalog_name"`
	// Compute mode for the datasource's ingestion job. If unset, the
	// `default_compute_mode` of the catalog's datasource configuration applies,
	// or `DS_COMPUTE_PERFORMANCE_OPTIMIZED` if the catalog has none.
	ComputeMode types.String `tfsdk:"compute_mode"`
	// ID of the workspace whose compute runs this datasource's ingestion job
	// and owns its associated resources, such as the storage the ingested data
	// lands in. Server-assigned.
	ComputeWorkspaceId types.String `tfsdk:"compute_workspace_id"`

	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`

	CreatedBy types.Object `tfsdk:"created_by"`
	// Unity Catalog securable ID (a UUID) of the datasource. It never changes,
	// including when the datasource is renamed in Unity Catalog, and is the
	// final segment of `name`.
	DatasourceId types.String `tfsdk:"datasource_id"`
	// Name of the datasource in Unity Catalog, unique within its schema.
	// Required on create and can be updated within the same catalog and schema.
	// Get synchronizes this field with the current Unity Catalog name, also
	// reported in `effective_datasource_name`.
	DatasourceName types.String `tfsdk:"datasource_name"`
	// Free-form description of the datasource.
	Description types.String `tfsdk:"description"`
	// Current name of the Unity Catalog catalog that contains the datasource,
	// which reflects catalog renames without a change to `catalog_name`.
	// Populated on get, create, and update responses; list responses omit it.
	EffectiveCatalogName types.String `tfsdk:"effective_catalog_name"`
	// Current UC leaf name of the datasource (server-owned). Tracks UC renames
	// so callers can observe the live name without having to update the
	// client-owned `datasource_name`; unset until resolved.
	EffectiveDatasourceName types.String `tfsdk:"effective_datasource_name"`
	// Whether event recovery is in effect, and the table that retains the
	// records the datasource cannot parse or match.
	EffectiveEventRecoveryQueue types.Object `tfsdk:"effective_event_recovery_queue"`
	// The health check settings in effect for the datasource: the settings in
	// `health_checks`, with the default filled in for each value left unset.
	// Returned only while the no-data check is available in the workspace, and
	// omitted otherwise. A check that is off is still returned, with `enabled`
	// false.
	EffectiveHealthChecks types.Object `tfsdk:"effective_health_checks"`
	// The identity the datasource runs as: the resolved `run_as_principal`, or
	// the requester's identity if `run_as_principal` was omitted on create or
	// cleared on update. Given as a user email or service principal application
	// ID, or as the numeric principal ID if the identity can no longer be
	// resolved. Populated on get, create, and update responses; list responses
	// omit it.
	EffectiveRunAsPrincipal types.String `tfsdk:"effective_run_as_principal"`
	// Current name of the Unity Catalog schema that contains the datasource,
	// which reflects schema renames without a change to `schema_name`.
	// Populated on get, create, and update responses; list responses omit it.
	EffectiveSchemaName types.String `tfsdk:"effective_schema_name"`
	// Opaque entity tag for optimistic concurrency control. Returned by get,
	// create, and update responses and by list responses in the
	// `DATASOURCE_VIEW_FULL` view. To make an update conditional on the
	// datasource not having changed since it was read, pass this value as the
	// update request's `etag`. Changes to `status` do not change the etag.
	Etag types.String `tfsdk:"etag"`
	// Event recovery settings, returned exactly as supplied, including an
	// omitted or empty stanza. The settings in effect are reported in
	// `effective_event_recovery_queue`.
	EventRecoveryQueue types.Object `tfsdk:"event_recovery_queue"`

	ExistingTable types.Object `tfsdk:"existing_table"`
	// Health check settings for the datasource, returned exactly as supplied.
	// Only `no_data_check` is available. A value left unset keeps its default,
	// and `effective_health_checks` reports the settings in effect. A request
	// that changes `no_data_check` while the no-data check is not available in
	// the workspace is rejected. When the datasource is managed by Terraform,
	// an apply whose configuration has no `health_checks` block resets the
	// no-data check to its defaults, replacing settings made in the UI.
	HealthChecks types.Object `tfsdk:"health_checks"`
	// Resource name of the datasource, in the format
	// `datasources/{datasource_id}`. Unlike the datasource's Unity Catalog
	// location (`catalog_name`, `schema_name`, and `datasource_name`), the name
	// does not change when the datasource or its catalog or schema is renamed
	// in Unity Catalog.
	Name types.String `tfsdk:"name"`
	// Unity Catalog owner of the datasource, assigned by the server. Create
	// responses omit it.
	Owner types.Object `tfsdk:"owner"`
	// Parsers that schematize the ingested data. Each record is matched against
	// the parsers in order and written to the parsed table of the first parser
	// that it matches. Existing-table and Unity Catalog connection datasources
	// require at least one parser; an Auto Loader datasource with no parsers
	// writes only its raw table.
	Parsers types.List `tfsdk:"parsers"`
	// The user or service principal that the datasource runs as, given as a
	// user email or service principal application ID. When it is supplied on
	// create or update, the requester must be authorized to run the datasource
	// as that principal, or the request is rejected. When it is omitted on
	// create, the datasource runs as the requester. On update, a mask that
	// includes `run_as_principal` without a value clears it, so the datasource
	// runs as the requester; a mask that omits it keeps the current identity.
	// Reads return the value as supplied; the identity the datasource runs as
	// is reported in `effective_run_as_principal`.
	RunAsPrincipal types.String `tfsdk:"run_as_principal"`
	// Schedule on which the datasource's ingestion job runs. A datasource
	// cannot be paused, so a request that sets `schedule.enabled` to `false` is
	// rejected. Continuous schedules are not supported for Unity Catalog
	// connection datasources. For an existing-table datasource, runs must be no
	// further apart than the shorter of the source table's
	// `delta.deletedFileRetentionDuration` and `delta.logRetentionDuration`.
	Schedule types.Object `tfsdk:"schedule"`
	// Name of the Unity Catalog schema that contains the datasource. Required
	// on create and cannot be changed afterward. Reads return the value as
	// supplied; the schema's current name is reported in
	// `effective_schema_name`.
	SchemaName types.String `tfsdk:"schema_name"`
	// Runtime status of the jobs and pipelines that run this datasource.
	Status types.Object `tfsdk:"status"`

	UnityCatalogConnection types.Object `tfsdk:"unity_catalog_connection"`

	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`

	UpdatedBy types.Object `tfsdk:"updated_by"`
	// Version number of the datasource, incremented on each update.
	// Informational only; use `etag` for optimistic concurrency control.
	Version types.Int64 `tfsdk:"version"`
	// ID of the SQL warehouse that runs the checks Lakewatch performs to
	// validate a create or update request, such as source and destination
	// access checks. Required and non-blank on every create and update request
	// except a rename-only PATCH; there is no default warehouse. The requester
	// must be able to use the warehouse. It is not stored, is not returned on
	// reads, and does not affect the compute that runs the ingestion job.
	WarehouseId types.String `tfsdk:"warehouse_id"`
}

func (to *Datasource) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Datasource) {
	if !from.Annotations.IsNull() && !from.Annotations.IsUnknown() && to.Annotations.IsNull() && len(from.Annotations.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Annotations, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Annotations = from.Annotations
	}
	if !from.Autoloader.IsNull() && !from.Autoloader.IsUnknown() {
		if toAutoloader, ok := to.GetAutoloader(ctx); ok {
			if fromAutoloader, ok := from.GetAutoloader(ctx); ok {
				// Recursively sync the fields of Autoloader
				toAutoloader.SyncFieldsDuringCreateOrUpdate(ctx, fromAutoloader)
				to.SetAutoloader(ctx, toAutoloader)
			}
		}
	}
	if !from.CreatedBy.IsNull() && !from.CreatedBy.IsUnknown() {
		if toCreatedBy, ok := to.GetCreatedBy(ctx); ok {
			if fromCreatedBy, ok := from.GetCreatedBy(ctx); ok {
				// Recursively sync the fields of CreatedBy
				toCreatedBy.SyncFieldsDuringCreateOrUpdate(ctx, fromCreatedBy)
				to.SetCreatedBy(ctx, toCreatedBy)
			}
		}
	}
	if !from.EffectiveEventRecoveryQueue.IsNull() && !from.EffectiveEventRecoveryQueue.IsUnknown() {
		if toEffectiveEventRecoveryQueue, ok := to.GetEffectiveEventRecoveryQueue(ctx); ok {
			if fromEffectiveEventRecoveryQueue, ok := from.GetEffectiveEventRecoveryQueue(ctx); ok {
				// Recursively sync the fields of EffectiveEventRecoveryQueue
				toEffectiveEventRecoveryQueue.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveEventRecoveryQueue)
				to.SetEffectiveEventRecoveryQueue(ctx, toEffectiveEventRecoveryQueue)
			}
		}
	}
	if !from.EffectiveHealthChecks.IsNull() && !from.EffectiveHealthChecks.IsUnknown() {
		if toEffectiveHealthChecks, ok := to.GetEffectiveHealthChecks(ctx); ok {
			if fromEffectiveHealthChecks, ok := from.GetEffectiveHealthChecks(ctx); ok {
				// Recursively sync the fields of EffectiveHealthChecks
				toEffectiveHealthChecks.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveHealthChecks)
				to.SetEffectiveHealthChecks(ctx, toEffectiveHealthChecks)
			}
		}
	}
	if !from.EventRecoveryQueue.IsNull() && !from.EventRecoveryQueue.IsUnknown() {
		if toEventRecoveryQueue, ok := to.GetEventRecoveryQueue(ctx); ok {
			if fromEventRecoveryQueue, ok := from.GetEventRecoveryQueue(ctx); ok {
				// Recursively sync the fields of EventRecoveryQueue
				toEventRecoveryQueue.SyncFieldsDuringCreateOrUpdate(ctx, fromEventRecoveryQueue)
				to.SetEventRecoveryQueue(ctx, toEventRecoveryQueue)
			}
		}
	}
	if !from.ExistingTable.IsNull() && !from.ExistingTable.IsUnknown() {
		if toExistingTable, ok := to.GetExistingTable(ctx); ok {
			if fromExistingTable, ok := from.GetExistingTable(ctx); ok {
				// Recursively sync the fields of ExistingTable
				toExistingTable.SyncFieldsDuringCreateOrUpdate(ctx, fromExistingTable)
				to.SetExistingTable(ctx, toExistingTable)
			}
		}
	}
	if !from.HealthChecks.IsNull() && !from.HealthChecks.IsUnknown() {
		if toHealthChecks, ok := to.GetHealthChecks(ctx); ok {
			if fromHealthChecks, ok := from.GetHealthChecks(ctx); ok {
				// Recursively sync the fields of HealthChecks
				toHealthChecks.SyncFieldsDuringCreateOrUpdate(ctx, fromHealthChecks)
				to.SetHealthChecks(ctx, toHealthChecks)
			}
		}
	}
	if !from.Owner.IsNull() && !from.Owner.IsUnknown() {
		if toOwner, ok := to.GetOwner(ctx); ok {
			if fromOwner, ok := from.GetOwner(ctx); ok {
				// Recursively sync the fields of Owner
				toOwner.SyncFieldsDuringCreateOrUpdate(ctx, fromOwner)
				to.SetOwner(ctx, toOwner)
			}
		}
	}
	if !from.Parsers.IsNull() && !from.Parsers.IsUnknown() && to.Parsers.IsNull() && len(from.Parsers.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Parsers, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Parsers = from.Parsers
	}
	if !from.Parsers.IsNull() && !from.Parsers.IsUnknown() {
		if toParsers, ok := to.GetParsers(ctx); ok {
			if fromParsers, ok := from.GetParsers(ctx); ok {
				// Recursively sync the fields of each Parsers element by position.
				for i := range toParsers {
					if i < len(fromParsers) {
						toParsers[i].SyncFieldsDuringCreateOrUpdate(ctx, fromParsers[i])
					}
				}
				to.SetParsers(ctx, toParsers)
			}
		}
	}
	if !from.Schedule.IsNull() && !from.Schedule.IsUnknown() {
		if toSchedule, ok := to.GetSchedule(ctx); ok {
			if fromSchedule, ok := from.GetSchedule(ctx); ok {
				// Recursively sync the fields of Schedule
				toSchedule.SyncFieldsDuringCreateOrUpdate(ctx, fromSchedule)
				to.SetSchedule(ctx, toSchedule)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
	if !from.UnityCatalogConnection.IsNull() && !from.UnityCatalogConnection.IsUnknown() {
		if toUnityCatalogConnection, ok := to.GetUnityCatalogConnection(ctx); ok {
			if fromUnityCatalogConnection, ok := from.GetUnityCatalogConnection(ctx); ok {
				// Recursively sync the fields of UnityCatalogConnection
				toUnityCatalogConnection.SyncFieldsDuringCreateOrUpdate(ctx, fromUnityCatalogConnection)
				to.SetUnityCatalogConnection(ctx, toUnityCatalogConnection)
			}
		}
	}
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				// Recursively sync the fields of UpdatedBy
				toUpdatedBy.SyncFieldsDuringCreateOrUpdate(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
	if !from.WarehouseId.IsUnknown() && !from.WarehouseId.IsNull() {
		// WarehouseId is an input only field and not returned by the service, so we keep the value from the prior state.
		to.WarehouseId = from.WarehouseId
	}
}

func (to *Datasource) SyncFieldsDuringRead(ctx context.Context, from Datasource) {
	if !from.Annotations.IsNull() && !from.Annotations.IsUnknown() && to.Annotations.IsNull() && len(from.Annotations.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Annotations, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Annotations = from.Annotations
	}
	if !from.Autoloader.IsNull() && !from.Autoloader.IsUnknown() {
		if toAutoloader, ok := to.GetAutoloader(ctx); ok {
			if fromAutoloader, ok := from.GetAutoloader(ctx); ok {
				toAutoloader.SyncFieldsDuringRead(ctx, fromAutoloader)
				to.SetAutoloader(ctx, toAutoloader)
			}
		}
	}
	if !from.CreatedBy.IsNull() && !from.CreatedBy.IsUnknown() {
		if toCreatedBy, ok := to.GetCreatedBy(ctx); ok {
			if fromCreatedBy, ok := from.GetCreatedBy(ctx); ok {
				toCreatedBy.SyncFieldsDuringRead(ctx, fromCreatedBy)
				to.SetCreatedBy(ctx, toCreatedBy)
			}
		}
	}
	if !from.EffectiveEventRecoveryQueue.IsNull() && !from.EffectiveEventRecoveryQueue.IsUnknown() {
		if toEffectiveEventRecoveryQueue, ok := to.GetEffectiveEventRecoveryQueue(ctx); ok {
			if fromEffectiveEventRecoveryQueue, ok := from.GetEffectiveEventRecoveryQueue(ctx); ok {
				toEffectiveEventRecoveryQueue.SyncFieldsDuringRead(ctx, fromEffectiveEventRecoveryQueue)
				to.SetEffectiveEventRecoveryQueue(ctx, toEffectiveEventRecoveryQueue)
			}
		}
	}
	if !from.EffectiveHealthChecks.IsNull() && !from.EffectiveHealthChecks.IsUnknown() {
		if toEffectiveHealthChecks, ok := to.GetEffectiveHealthChecks(ctx); ok {
			if fromEffectiveHealthChecks, ok := from.GetEffectiveHealthChecks(ctx); ok {
				toEffectiveHealthChecks.SyncFieldsDuringRead(ctx, fromEffectiveHealthChecks)
				to.SetEffectiveHealthChecks(ctx, toEffectiveHealthChecks)
			}
		}
	}
	if !from.EventRecoveryQueue.IsNull() && !from.EventRecoveryQueue.IsUnknown() {
		if toEventRecoveryQueue, ok := to.GetEventRecoveryQueue(ctx); ok {
			if fromEventRecoveryQueue, ok := from.GetEventRecoveryQueue(ctx); ok {
				toEventRecoveryQueue.SyncFieldsDuringRead(ctx, fromEventRecoveryQueue)
				to.SetEventRecoveryQueue(ctx, toEventRecoveryQueue)
			}
		}
	}
	if !from.ExistingTable.IsNull() && !from.ExistingTable.IsUnknown() {
		if toExistingTable, ok := to.GetExistingTable(ctx); ok {
			if fromExistingTable, ok := from.GetExistingTable(ctx); ok {
				toExistingTable.SyncFieldsDuringRead(ctx, fromExistingTable)
				to.SetExistingTable(ctx, toExistingTable)
			}
		}
	}
	if !from.HealthChecks.IsNull() && !from.HealthChecks.IsUnknown() {
		if toHealthChecks, ok := to.GetHealthChecks(ctx); ok {
			if fromHealthChecks, ok := from.GetHealthChecks(ctx); ok {
				toHealthChecks.SyncFieldsDuringRead(ctx, fromHealthChecks)
				to.SetHealthChecks(ctx, toHealthChecks)
			}
		}
	}
	if !from.Owner.IsNull() && !from.Owner.IsUnknown() {
		if toOwner, ok := to.GetOwner(ctx); ok {
			if fromOwner, ok := from.GetOwner(ctx); ok {
				toOwner.SyncFieldsDuringRead(ctx, fromOwner)
				to.SetOwner(ctx, toOwner)
			}
		}
	}
	if !from.Parsers.IsNull() && !from.Parsers.IsUnknown() && to.Parsers.IsNull() && len(from.Parsers.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Parsers, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Parsers = from.Parsers
	}
	if !from.Parsers.IsNull() && !from.Parsers.IsUnknown() {
		if toParsers, ok := to.GetParsers(ctx); ok {
			if fromParsers, ok := from.GetParsers(ctx); ok {
				for i := range toParsers {
					if i < len(fromParsers) {
						toParsers[i].SyncFieldsDuringRead(ctx, fromParsers[i])
					}
				}
				to.SetParsers(ctx, toParsers)
			}
		}
	}
	if !from.Schedule.IsNull() && !from.Schedule.IsUnknown() {
		if toSchedule, ok := to.GetSchedule(ctx); ok {
			if fromSchedule, ok := from.GetSchedule(ctx); ok {
				toSchedule.SyncFieldsDuringRead(ctx, fromSchedule)
				to.SetSchedule(ctx, toSchedule)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
	if !from.UnityCatalogConnection.IsNull() && !from.UnityCatalogConnection.IsUnknown() {
		if toUnityCatalogConnection, ok := to.GetUnityCatalogConnection(ctx); ok {
			if fromUnityCatalogConnection, ok := from.GetUnityCatalogConnection(ctx); ok {
				toUnityCatalogConnection.SyncFieldsDuringRead(ctx, fromUnityCatalogConnection)
				to.SetUnityCatalogConnection(ctx, toUnityCatalogConnection)
			}
		}
	}
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				toUpdatedBy.SyncFieldsDuringRead(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
	if !from.WarehouseId.IsUnknown() && !from.WarehouseId.IsNull() {
		// WarehouseId is an input only field and not returned by the service, so we keep the value from the prior state.
		to.WarehouseId = from.WarehouseId
	}
}

func (m Datasource) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["annotations"] = attrs["annotations"].SetOptional()
	attrs["autoloader"] = attrs["autoloader"].SetOptional()
	attrs["catalog_name"] = attrs["catalog_name"].SetRequired()
	attrs["catalog_name"] = attrs["catalog_name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["compute_mode"] = attrs["compute_mode"].SetOptional()
	attrs["compute_workspace_id"] = attrs["compute_workspace_id"].SetComputed()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["created_by"] = attrs["created_by"].SetComputed()
	attrs["datasource_id"] = attrs["datasource_id"].SetComputed()
	attrs["datasource_name"] = attrs["datasource_name"].SetRequired()
	attrs["description"] = attrs["description"].SetOptional()
	attrs["effective_catalog_name"] = attrs["effective_catalog_name"].SetComputed()
	attrs["effective_datasource_name"] = attrs["effective_datasource_name"].SetComputed()
	attrs["effective_event_recovery_queue"] = attrs["effective_event_recovery_queue"].SetComputed()
	attrs["effective_health_checks"] = attrs["effective_health_checks"].SetComputed()
	attrs["effective_run_as_principal"] = attrs["effective_run_as_principal"].SetComputed()
	attrs["effective_schema_name"] = attrs["effective_schema_name"].SetComputed()
	attrs["etag"] = attrs["etag"].SetComputed()
	attrs["event_recovery_queue"] = attrs["event_recovery_queue"].SetOptional()
	attrs["existing_table"] = attrs["existing_table"].SetOptional()
	attrs["health_checks"] = attrs["health_checks"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["owner"] = attrs["owner"].SetComputed()
	attrs["parsers"] = attrs["parsers"].SetOptional()
	attrs["run_as_principal"] = attrs["run_as_principal"].SetOptional()
	attrs["schedule"] = attrs["schedule"].SetRequired()
	attrs["schema_name"] = attrs["schema_name"].SetRequired()
	attrs["schema_name"] = attrs["schema_name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetComputed()
	attrs["unity_catalog_connection"] = attrs["unity_catalog_connection"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()
	attrs["version"] = attrs["version"].SetComputed()
	attrs["warehouse_id"] = attrs["warehouse_id"].SetOptional()
	attrs["warehouse_id"] = attrs["warehouse_id"].SetComputed()
	attrs["warehouse_id"] = attrs["warehouse_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Datasource.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Datasource) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"annotations":                    reflect.TypeFor[types.String](),
		"autoloader":                     reflect.TypeFor[AutoLoader](),
		"created_by":                     reflect.TypeFor[Principal](),
		"effective_event_recovery_queue": reflect.TypeFor[EffectiveEventRecoveryQueue](),
		"effective_health_checks":        reflect.TypeFor[DatasourceEffectiveHealthChecks](),
		"event_recovery_queue":           reflect.TypeFor[EventRecoveryQueue](),
		"existing_table":                 reflect.TypeFor[ExistingTable](),
		"health_checks":                  reflect.TypeFor[DatasourceHealth](),
		"owner":                          reflect.TypeFor[Principal](),
		"parsers":                        reflect.TypeFor[ParserRef](),
		"schedule":                       reflect.TypeFor[Schedule](),
		"status":                         reflect.TypeFor[DatasourceStatus](),
		"unity_catalog_connection":       reflect.TypeFor[UnityCatalogConnection](),
		"updated_by":                     reflect.TypeFor[Principal](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Datasource
// only implements ToObjectValue() and Type().
func (m Datasource) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"annotations":                    m.Annotations,
			"autoloader":                     m.Autoloader,
			"catalog_name":                   m.CatalogName,
			"compute_mode":                   m.ComputeMode,
			"compute_workspace_id":           m.ComputeWorkspaceId,
			"create_time":                    m.CreateTime,
			"created_by":                     m.CreatedBy,
			"datasource_id":                  m.DatasourceId,
			"datasource_name":                m.DatasourceName,
			"description":                    m.Description,
			"effective_catalog_name":         m.EffectiveCatalogName,
			"effective_datasource_name":      m.EffectiveDatasourceName,
			"effective_event_recovery_queue": m.EffectiveEventRecoveryQueue,
			"effective_health_checks":        m.EffectiveHealthChecks,
			"effective_run_as_principal":     m.EffectiveRunAsPrincipal,
			"effective_schema_name":          m.EffectiveSchemaName,
			"etag":                           m.Etag,
			"event_recovery_queue":           m.EventRecoveryQueue,
			"existing_table":                 m.ExistingTable,
			"health_checks":                  m.HealthChecks,
			"name":                           m.Name,
			"owner":                          m.Owner,
			"parsers":                        m.Parsers,
			"run_as_principal":               m.RunAsPrincipal,
			"schedule":                       m.Schedule,
			"schema_name":                    m.SchemaName,
			"status":                         m.Status,
			"unity_catalog_connection":       m.UnityCatalogConnection,
			"update_time":                    m.UpdateTime,
			"updated_by":                     m.UpdatedBy,
			"version":                        m.Version,
			"warehouse_id":                   m.WarehouseId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Datasource) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"annotations": basetypes.MapType{
				ElemType: types.StringType,
			},
			"autoloader":                     AutoLoader{}.Type(ctx),
			"catalog_name":                   types.StringType,
			"compute_mode":                   types.StringType,
			"compute_workspace_id":           types.StringType,
			"create_time":                    timetypes.RFC3339{}.Type(ctx),
			"created_by":                     Principal{}.Type(ctx),
			"datasource_id":                  types.StringType,
			"datasource_name":                types.StringType,
			"description":                    types.StringType,
			"effective_catalog_name":         types.StringType,
			"effective_datasource_name":      types.StringType,
			"effective_event_recovery_queue": EffectiveEventRecoveryQueue{}.Type(ctx),
			"effective_health_checks":        DatasourceEffectiveHealthChecks{}.Type(ctx),
			"effective_run_as_principal":     types.StringType,
			"effective_schema_name":          types.StringType,
			"etag":                           types.StringType,
			"event_recovery_queue":           EventRecoveryQueue{}.Type(ctx),
			"existing_table":                 ExistingTable{}.Type(ctx),
			"health_checks":                  DatasourceHealth{}.Type(ctx),
			"name":                           types.StringType,
			"owner":                          Principal{}.Type(ctx),
			"parsers": basetypes.ListType{
				ElemType: ParserRef{}.Type(ctx),
			},
			"run_as_principal":         types.StringType,
			"schedule":                 Schedule{}.Type(ctx),
			"schema_name":              types.StringType,
			"status":                   DatasourceStatus{}.Type(ctx),
			"unity_catalog_connection": UnityCatalogConnection{}.Type(ctx),
			"update_time":              timetypes.RFC3339{}.Type(ctx),
			"updated_by":               Principal{}.Type(ctx),
			"version":                  types.Int64Type,
			"warehouse_id":             types.StringType,
		},
	}
}

// GetAnnotations returns the value of the Annotations field in Datasource as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetAnnotations(ctx context.Context) (map[string]types.String, bool) {
	if m.Annotations.IsNull() || m.Annotations.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Annotations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAnnotations sets the value of the Annotations field in Datasource.
func (m *Datasource) SetAnnotations(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["annotations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Annotations = types.MapValueMust(t, vs)
}

// GetAutoloader returns the value of the Autoloader field in Datasource as
// a AutoLoader value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetAutoloader(ctx context.Context) (AutoLoader, bool) {
	var e AutoLoader
	if m.Autoloader.IsNull() || m.Autoloader.IsUnknown() {
		return e, false
	}
	var v AutoLoader
	d := m.Autoloader.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAutoloader sets the value of the Autoloader field in Datasource.
func (m *Datasource) SetAutoloader(ctx context.Context, v AutoLoader) {
	vs := v.ToObjectValue(ctx)
	m.Autoloader = vs
}

// GetCreatedBy returns the value of the CreatedBy field in Datasource as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetCreatedBy(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.CreatedBy.IsNull() || m.CreatedBy.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.CreatedBy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCreatedBy sets the value of the CreatedBy field in Datasource.
func (m *Datasource) SetCreatedBy(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.CreatedBy = vs
}

// GetEffectiveEventRecoveryQueue returns the value of the EffectiveEventRecoveryQueue field in Datasource as
// a EffectiveEventRecoveryQueue value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetEffectiveEventRecoveryQueue(ctx context.Context) (EffectiveEventRecoveryQueue, bool) {
	var e EffectiveEventRecoveryQueue
	if m.EffectiveEventRecoveryQueue.IsNull() || m.EffectiveEventRecoveryQueue.IsUnknown() {
		return e, false
	}
	var v EffectiveEventRecoveryQueue
	d := m.EffectiveEventRecoveryQueue.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveEventRecoveryQueue sets the value of the EffectiveEventRecoveryQueue field in Datasource.
func (m *Datasource) SetEffectiveEventRecoveryQueue(ctx context.Context, v EffectiveEventRecoveryQueue) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveEventRecoveryQueue = vs
}

// GetEffectiveHealthChecks returns the value of the EffectiveHealthChecks field in Datasource as
// a DatasourceEffectiveHealthChecks value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetEffectiveHealthChecks(ctx context.Context) (DatasourceEffectiveHealthChecks, bool) {
	var e DatasourceEffectiveHealthChecks
	if m.EffectiveHealthChecks.IsNull() || m.EffectiveHealthChecks.IsUnknown() {
		return e, false
	}
	var v DatasourceEffectiveHealthChecks
	d := m.EffectiveHealthChecks.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveHealthChecks sets the value of the EffectiveHealthChecks field in Datasource.
func (m *Datasource) SetEffectiveHealthChecks(ctx context.Context, v DatasourceEffectiveHealthChecks) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveHealthChecks = vs
}

// GetEventRecoveryQueue returns the value of the EventRecoveryQueue field in Datasource as
// a EventRecoveryQueue value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetEventRecoveryQueue(ctx context.Context) (EventRecoveryQueue, bool) {
	var e EventRecoveryQueue
	if m.EventRecoveryQueue.IsNull() || m.EventRecoveryQueue.IsUnknown() {
		return e, false
	}
	var v EventRecoveryQueue
	d := m.EventRecoveryQueue.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEventRecoveryQueue sets the value of the EventRecoveryQueue field in Datasource.
func (m *Datasource) SetEventRecoveryQueue(ctx context.Context, v EventRecoveryQueue) {
	vs := v.ToObjectValue(ctx)
	m.EventRecoveryQueue = vs
}

// GetExistingTable returns the value of the ExistingTable field in Datasource as
// a ExistingTable value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetExistingTable(ctx context.Context) (ExistingTable, bool) {
	var e ExistingTable
	if m.ExistingTable.IsNull() || m.ExistingTable.IsUnknown() {
		return e, false
	}
	var v ExistingTable
	d := m.ExistingTable.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetExistingTable sets the value of the ExistingTable field in Datasource.
func (m *Datasource) SetExistingTable(ctx context.Context, v ExistingTable) {
	vs := v.ToObjectValue(ctx)
	m.ExistingTable = vs
}

// GetHealthChecks returns the value of the HealthChecks field in Datasource as
// a DatasourceHealth value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetHealthChecks(ctx context.Context) (DatasourceHealth, bool) {
	var e DatasourceHealth
	if m.HealthChecks.IsNull() || m.HealthChecks.IsUnknown() {
		return e, false
	}
	var v DatasourceHealth
	d := m.HealthChecks.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetHealthChecks sets the value of the HealthChecks field in Datasource.
func (m *Datasource) SetHealthChecks(ctx context.Context, v DatasourceHealth) {
	vs := v.ToObjectValue(ctx)
	m.HealthChecks = vs
}

// GetOwner returns the value of the Owner field in Datasource as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetOwner(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.Owner.IsNull() || m.Owner.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.Owner.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOwner sets the value of the Owner field in Datasource.
func (m *Datasource) SetOwner(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.Owner = vs
}

// GetParsers returns the value of the Parsers field in Datasource as
// a slice of ParserRef values.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetParsers(ctx context.Context) ([]ParserRef, bool) {
	if m.Parsers.IsNull() || m.Parsers.IsUnknown() {
		return nil, false
	}
	var v []ParserRef
	d := m.Parsers.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParsers sets the value of the Parsers field in Datasource.
func (m *Datasource) SetParsers(ctx context.Context, v []ParserRef) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parsers"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Parsers = types.ListValueMust(t, vs)
}

// GetSchedule returns the value of the Schedule field in Datasource as
// a Schedule value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetSchedule(ctx context.Context) (Schedule, bool) {
	var e Schedule
	if m.Schedule.IsNull() || m.Schedule.IsUnknown() {
		return e, false
	}
	var v Schedule
	d := m.Schedule.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSchedule sets the value of the Schedule field in Datasource.
func (m *Datasource) SetSchedule(ctx context.Context, v Schedule) {
	vs := v.ToObjectValue(ctx)
	m.Schedule = vs
}

// GetStatus returns the value of the Status field in Datasource as
// a DatasourceStatus value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetStatus(ctx context.Context) (DatasourceStatus, bool) {
	var e DatasourceStatus
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v DatasourceStatus
	d := m.Status.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetStatus sets the value of the Status field in Datasource.
func (m *Datasource) SetStatus(ctx context.Context, v DatasourceStatus) {
	vs := v.ToObjectValue(ctx)
	m.Status = vs
}

// GetUnityCatalogConnection returns the value of the UnityCatalogConnection field in Datasource as
// a UnityCatalogConnection value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetUnityCatalogConnection(ctx context.Context) (UnityCatalogConnection, bool) {
	var e UnityCatalogConnection
	if m.UnityCatalogConnection.IsNull() || m.UnityCatalogConnection.IsUnknown() {
		return e, false
	}
	var v UnityCatalogConnection
	d := m.UnityCatalogConnection.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetUnityCatalogConnection sets the value of the UnityCatalogConnection field in Datasource.
func (m *Datasource) SetUnityCatalogConnection(ctx context.Context, v UnityCatalogConnection) {
	vs := v.ToObjectValue(ctx)
	m.UnityCatalogConnection = vs
}

// GetUpdatedBy returns the value of the UpdatedBy field in Datasource as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *Datasource) GetUpdatedBy(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.UpdatedBy.IsNull() || m.UpdatedBy.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.UpdatedBy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetUpdatedBy sets the value of the UpdatedBy field in Datasource.
func (m *Datasource) SetUpdatedBy(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.UpdatedBy = vs
}

// Per-catalog datasource-related config. Singleton. Name format:
// `catalogs/{catalog}/datasourceConfig`.
type DatasourceConfig struct {
	// Default compute mode applied to datasource ingestion jobs when the
	// individual datasource doesn't override it.
	DefaultComputeMode types.String `tfsdk:"default_compute_mode"`
	// Schema name of the registered folder (in this catalog) that a new
	// datasource is placed in when the request does not specify a schema. Must
	// name a schema registered as a folder. Omit to clear. Reads return the
	// value as supplied; the folder's current schema name is reported in
	// `effective_default_folder`.
	DefaultFolder types.String `tfsdk:"default_folder"`
	// The current schema name of the `default_folder` folder. Tracks UC schema
	// renames. Unset when no default is configured, or when the folder's schema
	// no longer exists or is not visible to the caller.
	EffectiveDefaultFolder types.String `tfsdk:"effective_default_folder"`
	// Opaque entity tag for optimistic concurrency. Returned on every read;
	// pass it back as the Update request's `etag` to make the update
	// conditional on the resource being unchanged.
	Etag types.String `tfsdk:"etag"`

	Name types.String `tfsdk:"name"`

	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`

	UpdatedBy types.Object `tfsdk:"updated_by"`
	// Monotonic version, bumped on each update. Informational; use `etag` for
	// optimistic concurrency.
	Version types.Int64 `tfsdk:"version"`
}

func (to *DatasourceConfig) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatasourceConfig) {
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				// Recursively sync the fields of UpdatedBy
				toUpdatedBy.SyncFieldsDuringCreateOrUpdate(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
}

func (to *DatasourceConfig) SyncFieldsDuringRead(ctx context.Context, from DatasourceConfig) {
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				toUpdatedBy.SyncFieldsDuringRead(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
}

func (m DatasourceConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["default_compute_mode"] = attrs["default_compute_mode"].SetOptional()
	attrs["default_folder"] = attrs["default_folder"].SetOptional()
	attrs["effective_default_folder"] = attrs["effective_default_folder"].SetComputed()
	attrs["etag"] = attrs["etag"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()
	attrs["version"] = attrs["version"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatasourceConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatasourceConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"updated_by": reflect.TypeFor[Principal](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatasourceConfig
// only implements ToObjectValue() and Type().
func (m DatasourceConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"default_compute_mode":     m.DefaultComputeMode,
			"default_folder":           m.DefaultFolder,
			"effective_default_folder": m.EffectiveDefaultFolder,
			"etag":                     m.Etag,
			"name":                     m.Name,
			"update_time":              m.UpdateTime,
			"updated_by":               m.UpdatedBy,
			"version":                  m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatasourceConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"default_compute_mode":     types.StringType,
			"default_folder":           types.StringType,
			"effective_default_folder": types.StringType,
			"etag":                     types.StringType,
			"name":                     types.StringType,
			"update_time":              timetypes.RFC3339{}.Type(ctx),
			"updated_by":               Principal{}.Type(ctx),
			"version":                  types.Int64Type,
		},
	}
}

// GetUpdatedBy returns the value of the UpdatedBy field in DatasourceConfig as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *DatasourceConfig) GetUpdatedBy(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.UpdatedBy.IsNull() || m.UpdatedBy.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.UpdatedBy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetUpdatedBy sets the value of the UpdatedBy field in DatasourceConfig.
func (m *DatasourceConfig) SetUpdatedBy(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.UpdatedBy = vs
}

// The health check settings in effect for a datasource.
type DatasourceEffectiveHealthChecks struct {
	// The no-data check settings in effect, with defaults filled in for any
	// value `health_checks.no_data_check` leaves unset.
	NoDataCheck types.Object `tfsdk:"no_data_check"`
}

func (to *DatasourceEffectiveHealthChecks) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatasourceEffectiveHealthChecks) {
	if !from.NoDataCheck.IsNull() && !from.NoDataCheck.IsUnknown() {
		if toNoDataCheck, ok := to.GetNoDataCheck(ctx); ok {
			if fromNoDataCheck, ok := from.GetNoDataCheck(ctx); ok {
				// Recursively sync the fields of NoDataCheck
				toNoDataCheck.SyncFieldsDuringCreateOrUpdate(ctx, fromNoDataCheck)
				to.SetNoDataCheck(ctx, toNoDataCheck)
			}
		}
	}
}

func (to *DatasourceEffectiveHealthChecks) SyncFieldsDuringRead(ctx context.Context, from DatasourceEffectiveHealthChecks) {
	if !from.NoDataCheck.IsNull() && !from.NoDataCheck.IsUnknown() {
		if toNoDataCheck, ok := to.GetNoDataCheck(ctx); ok {
			if fromNoDataCheck, ok := from.GetNoDataCheck(ctx); ok {
				toNoDataCheck.SyncFieldsDuringRead(ctx, fromNoDataCheck)
				to.SetNoDataCheck(ctx, toNoDataCheck)
			}
		}
	}
}

func (m DatasourceEffectiveHealthChecks) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["no_data_check"] = attrs["no_data_check"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatasourceEffectiveHealthChecks.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatasourceEffectiveHealthChecks) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"no_data_check": reflect.TypeFor[DatasourceEffectiveNoDataCheck](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatasourceEffectiveHealthChecks
// only implements ToObjectValue() and Type().
func (m DatasourceEffectiveHealthChecks) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"no_data_check": m.NoDataCheck,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatasourceEffectiveHealthChecks) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"no_data_check": DatasourceEffectiveNoDataCheck{}.Type(ctx),
		},
	}
}

// GetNoDataCheck returns the value of the NoDataCheck field in DatasourceEffectiveHealthChecks as
// a DatasourceEffectiveNoDataCheck value.
// If the field is unknown or null, the boolean return value is false.
func (m *DatasourceEffectiveHealthChecks) GetNoDataCheck(ctx context.Context) (DatasourceEffectiveNoDataCheck, bool) {
	var e DatasourceEffectiveNoDataCheck
	if m.NoDataCheck.IsNull() || m.NoDataCheck.IsUnknown() {
		return e, false
	}
	var v DatasourceEffectiveNoDataCheck
	d := m.NoDataCheck.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetNoDataCheck sets the value of the NoDataCheck field in DatasourceEffectiveHealthChecks.
func (m *DatasourceEffectiveHealthChecks) SetNoDataCheck(ctx context.Context, v DatasourceEffectiveNoDataCheck) {
	vs := v.ToObjectValue(ctx)
	m.NoDataCheck = vs
}

// The no-data check settings in effect for the datasource: the requested
// settings, with the default filled in for each value left unset.
type DatasourceEffectiveNoDataCheck struct {
	// Whether the check is on for the datasource. False when the check was
	// turned off, is off by default for the datasource, or is not supported by
	// it. It reports the settings in effect, not whether a check is running
	// right now.
	Enabled types.Bool `tfsdk:"enabled"`
	// How long the datasource can go without new data before the check reports
	// it: the requested `health_checks.no_data_check.threshold`, or 24 hours if
	// none was requested. Always a whole number of hours.
	Threshold timetypes.GoDuration `tfsdk:"threshold"`
}

func (to *DatasourceEffectiveNoDataCheck) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatasourceEffectiveNoDataCheck) {
}

func (to *DatasourceEffectiveNoDataCheck) SyncFieldsDuringRead(ctx context.Context, from DatasourceEffectiveNoDataCheck) {
}

func (m DatasourceEffectiveNoDataCheck) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["enabled"] = attrs["enabled"].SetComputed()
	attrs["threshold"] = attrs["threshold"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatasourceEffectiveNoDataCheck.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatasourceEffectiveNoDataCheck) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatasourceEffectiveNoDataCheck
// only implements ToObjectValue() and Type().
func (m DatasourceEffectiveNoDataCheck) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"enabled":   m.Enabled,
			"threshold": m.Threshold,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatasourceEffectiveNoDataCheck) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"enabled":   types.BoolType,
			"threshold": timetypes.GoDuration{}.Type(ctx),
		},
	}
}

// Health check settings for a datasource. Only the no-data check, configured in
// `no_data_check`, is available.
type DatasourceHealth struct {
	// The requested no-data check settings, returned exactly as supplied. A
	// value left unset uses the default that
	// `effective_health_checks.no_data_check` reports.
	NoDataCheck types.Object `tfsdk:"no_data_check"`
}

func (to *DatasourceHealth) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatasourceHealth) {
	if !from.NoDataCheck.IsNull() && !from.NoDataCheck.IsUnknown() {
		if toNoDataCheck, ok := to.GetNoDataCheck(ctx); ok {
			if fromNoDataCheck, ok := from.GetNoDataCheck(ctx); ok {
				// Recursively sync the fields of NoDataCheck
				toNoDataCheck.SyncFieldsDuringCreateOrUpdate(ctx, fromNoDataCheck)
				to.SetNoDataCheck(ctx, toNoDataCheck)
			}
		}
	}
}

func (to *DatasourceHealth) SyncFieldsDuringRead(ctx context.Context, from DatasourceHealth) {
	if !from.NoDataCheck.IsNull() && !from.NoDataCheck.IsUnknown() {
		if toNoDataCheck, ok := to.GetNoDataCheck(ctx); ok {
			if fromNoDataCheck, ok := from.GetNoDataCheck(ctx); ok {
				toNoDataCheck.SyncFieldsDuringRead(ctx, fromNoDataCheck)
				to.SetNoDataCheck(ctx, toNoDataCheck)
			}
		}
	}
}

func (m DatasourceHealth) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["no_data_check"] = attrs["no_data_check"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatasourceHealth.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatasourceHealth) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"no_data_check": reflect.TypeFor[DatasourceHealthNoDataCheck](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatasourceHealth
// only implements ToObjectValue() and Type().
func (m DatasourceHealth) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"no_data_check": m.NoDataCheck,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatasourceHealth) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"no_data_check": DatasourceHealthNoDataCheck{}.Type(ctx),
		},
	}
}

// GetNoDataCheck returns the value of the NoDataCheck field in DatasourceHealth as
// a DatasourceHealthNoDataCheck value.
// If the field is unknown or null, the boolean return value is false.
func (m *DatasourceHealth) GetNoDataCheck(ctx context.Context) (DatasourceHealthNoDataCheck, bool) {
	var e DatasourceHealthNoDataCheck
	if m.NoDataCheck.IsNull() || m.NoDataCheck.IsUnknown() {
		return e, false
	}
	var v DatasourceHealthNoDataCheck
	d := m.NoDataCheck.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetNoDataCheck sets the value of the NoDataCheck field in DatasourceHealth.
func (m *DatasourceHealth) SetNoDataCheck(ctx context.Context, v DatasourceHealthNoDataCheck) {
	vs := v.ToObjectValue(ctx)
	m.NoDataCheck = vs
}

// Settings for the no-data check. The check runs every hour. It raises a
// critical system error when the datasource has received no new data for longer
// than `threshold`, and a medium system error when the check cannot run, for
// example because it cannot read the datasource's tables. Returned exactly as
// supplied; the settings in effect are reported in
// `effective_health_checks.no_data_check`.
type DatasourceHealthNoDataCheck struct {
	// Whether the check runs. If unset, the datasource keeps its default: on
	// for a supported datasource created after the check became available in
	// its workspace, and off otherwise. Setting it to `true` on a datasource
	// the check does not support is rejected.
	Enabled types.Bool `tfsdk:"enabled"`
	// How long the datasource can go without new data before the check reports
	// it, measured from the later of the last data received and the
	// datasource's creation. Must be a whole number of hours from 1 to 720 (30
	// days), inclusive; any other value, including one with minutes or seconds,
	// is rejected. If unset, the threshold is 24 hours. The check reports at
	// its first hourly run after the threshold passes.
	Threshold timetypes.GoDuration `tfsdk:"threshold"`
}

func (to *DatasourceHealthNoDataCheck) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatasourceHealthNoDataCheck) {
}

func (to *DatasourceHealthNoDataCheck) SyncFieldsDuringRead(ctx context.Context, from DatasourceHealthNoDataCheck) {
}

func (m DatasourceHealthNoDataCheck) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["enabled"] = attrs["enabled"].SetOptional()
	attrs["threshold"] = attrs["threshold"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatasourceHealthNoDataCheck.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatasourceHealthNoDataCheck) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatasourceHealthNoDataCheck
// only implements ToObjectValue() and Type().
func (m DatasourceHealthNoDataCheck) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"enabled":   m.Enabled,
			"threshold": m.Threshold,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatasourceHealthNoDataCheck) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"enabled":   types.BoolType,
			"threshold": timetypes.GoDuration{}.Type(ctx),
		},
	}
}

// Read-only runtime status of a datasource, with the status of each job and
// pipeline that runs it.
type DatasourceStatus struct {
	// Status of the datasource's ingestion job. It can be a `SYSTEM_MANAGED`
	// Job. In that case, the datasource's creator and the identity it runs as
	// (`effective_run_as_principal`) have view-only access, and the default
	// Jobs list doesn't show it. Lakewatch can replace this Job, so its
	// `job_id` can change.
	IngestionJob types.Object `tfsdk:"ingestion_job"`
	// Recorded status of the pipeline that runs the datasource, set once that
	// pipeline exists. `pipeline_id` identifies it, and `lifecycle_state` and
	// `run_state` report its state. `run_state` can be the state of the Job run
	// that starts the pipeline, so it can be `FAILED` for a run that failed
	// before any pipeline update started.
	IngestionPipeline types.Object `tfsdk:"ingestion_pipeline"`
}

func (to *DatasourceStatus) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatasourceStatus) {
	if !from.IngestionJob.IsNull() && !from.IngestionJob.IsUnknown() {
		if toIngestionJob, ok := to.GetIngestionJob(ctx); ok {
			if fromIngestionJob, ok := from.GetIngestionJob(ctx); ok {
				// Recursively sync the fields of IngestionJob
				toIngestionJob.SyncFieldsDuringCreateOrUpdate(ctx, fromIngestionJob)
				to.SetIngestionJob(ctx, toIngestionJob)
			}
		}
	}
	if !from.IngestionPipeline.IsNull() && !from.IngestionPipeline.IsUnknown() {
		if toIngestionPipeline, ok := to.GetIngestionPipeline(ctx); ok {
			if fromIngestionPipeline, ok := from.GetIngestionPipeline(ctx); ok {
				// Recursively sync the fields of IngestionPipeline
				toIngestionPipeline.SyncFieldsDuringCreateOrUpdate(ctx, fromIngestionPipeline)
				to.SetIngestionPipeline(ctx, toIngestionPipeline)
			}
		}
	}
}

func (to *DatasourceStatus) SyncFieldsDuringRead(ctx context.Context, from DatasourceStatus) {
	if !from.IngestionJob.IsNull() && !from.IngestionJob.IsUnknown() {
		if toIngestionJob, ok := to.GetIngestionJob(ctx); ok {
			if fromIngestionJob, ok := from.GetIngestionJob(ctx); ok {
				toIngestionJob.SyncFieldsDuringRead(ctx, fromIngestionJob)
				to.SetIngestionJob(ctx, toIngestionJob)
			}
		}
	}
	if !from.IngestionPipeline.IsNull() && !from.IngestionPipeline.IsUnknown() {
		if toIngestionPipeline, ok := to.GetIngestionPipeline(ctx); ok {
			if fromIngestionPipeline, ok := from.GetIngestionPipeline(ctx); ok {
				toIngestionPipeline.SyncFieldsDuringRead(ctx, fromIngestionPipeline)
				to.SetIngestionPipeline(ctx, toIngestionPipeline)
			}
		}
	}
}

func (m DatasourceStatus) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["ingestion_job"] = attrs["ingestion_job"].SetComputed()
	attrs["ingestion_pipeline"] = attrs["ingestion_pipeline"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatasourceStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatasourceStatus) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"ingestion_job":      reflect.TypeFor[ResourceStatus](),
		"ingestion_pipeline": reflect.TypeFor[ResourceStatus](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatasourceStatus
// only implements ToObjectValue() and Type().
func (m DatasourceStatus) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"ingestion_job":      m.IngestionJob,
			"ingestion_pipeline": m.IngestionPipeline,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatasourceStatus) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"ingestion_job":      ResourceStatus{}.Type(ctx),
			"ingestion_pipeline": ResourceStatus{}.Type(ctx),
		},
	}
}

// GetIngestionJob returns the value of the IngestionJob field in DatasourceStatus as
// a ResourceStatus value.
// If the field is unknown or null, the boolean return value is false.
func (m *DatasourceStatus) GetIngestionJob(ctx context.Context) (ResourceStatus, bool) {
	var e ResourceStatus
	if m.IngestionJob.IsNull() || m.IngestionJob.IsUnknown() {
		return e, false
	}
	var v ResourceStatus
	d := m.IngestionJob.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIngestionJob sets the value of the IngestionJob field in DatasourceStatus.
func (m *DatasourceStatus) SetIngestionJob(ctx context.Context, v ResourceStatus) {
	vs := v.ToObjectValue(ctx)
	m.IngestionJob = vs
}

// GetIngestionPipeline returns the value of the IngestionPipeline field in DatasourceStatus as
// a ResourceStatus value.
// If the field is unknown or null, the boolean return value is false.
func (m *DatasourceStatus) GetIngestionPipeline(ctx context.Context) (ResourceStatus, bool) {
	var e ResourceStatus
	if m.IngestionPipeline.IsNull() || m.IngestionPipeline.IsUnknown() {
		return e, false
	}
	var v ResourceStatus
	d := m.IngestionPipeline.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIngestionPipeline sets the value of the IngestionPipeline field in DatasourceStatus.
func (m *DatasourceStatus) SetIngestionPipeline(ctx context.Context, v ResourceStatus) {
	vs := v.ToObjectValue(ctx)
	m.IngestionPipeline = vs
}

type DeleteDatasourceRequest struct {
	Name types.String `tfsdk:"-"`
}

func (to *DeleteDatasourceRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteDatasourceRequest) {
}

func (to *DeleteDatasourceRequest) SyncFieldsDuringRead(ctx context.Context, from DeleteDatasourceRequest) {
}

func (m DeleteDatasourceRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteDatasourceRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteDatasourceRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteDatasourceRequest
// only implements ToObjectValue() and Type().
func (m DeleteDatasourceRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteDatasourceRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeleteParserRequest struct {
	// Resource name of the parser. Format: `parsers/{parser_id}`.
	Name types.String `tfsdk:"-"`
}

func (to *DeleteParserRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteParserRequest) {
}

func (to *DeleteParserRequest) SyncFieldsDuringRead(ctx context.Context, from DeleteParserRequest) {
}

func (m DeleteParserRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteParserRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteParserRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteParserRequest
// only implements ToObjectValue() and Type().
func (m DeleteParserRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteParserRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeleteParserVersionRequest struct {
	// Resource name of the version. Format:
	// `parsers/{parser_id}/versions/{version}`, where `{version}` is a version
	// number written without sign or leading zeros, such as `3`. Unlike
	// GetParserVersion, the alias `latest` and forms such as `007` or `+3` are
	// rejected, so a delete always names one fixed version.
	Name types.String `tfsdk:"-"`
}

func (to *DeleteParserVersionRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteParserVersionRequest) {
}

func (to *DeleteParserVersionRequest) SyncFieldsDuringRead(ctx context.Context, from DeleteParserVersionRequest) {
}

func (m DeleteParserVersionRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteParserVersionRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteParserVersionRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteParserVersionRequest
// only implements ToObjectValue() and Type().
func (m DeleteParserVersionRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteParserVersionRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeleteRuleRequest struct {
	// Resource name of the rule to delete. Format: `rules/{rule_id}`.
	Name types.String `tfsdk:"-"`
}

func (to *DeleteRuleRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteRuleRequest) {
}

func (to *DeleteRuleRequest) SyncFieldsDuringRead(ctx context.Context, from DeleteRuleRequest) {
}

func (m DeleteRuleRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteRuleRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteRuleRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteRuleRequest
// only implements ToObjectValue() and Type().
func (m DeleteRuleRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteRuleRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Event recovery settings currently in effect for a datasource.
type EffectiveEventRecoveryQueue struct {
	// Whether event recovery is in effect for the datasource. False when event
	// recovery is turned off or off by default for the datasource, or when the
	// datasource does not support it. True for a datasource with no parsers
	// even when it retains nothing, as described for
	// `EventRecoveryQueue.enabled`.
	Enabled types.Bool `tfsdk:"enabled"`
	// Recovery table, assigned when event recovery is first enabled. The table
	// and its records are retained when event recovery is disabled or the
	// datasource is deleted. Turning event recovery on again writes to this
	// table while the datasource stays in the same schema. Renaming the
	// datasource does not change this table's name. Get, create and update
	// report its catalog and schema under their current names, so they follow
	// renames of the datasource's catalog and schema; list reports the names
	// stored when the table was assigned.
	Table types.Object `tfsdk:"table"`
}

func (to *EffectiveEventRecoveryQueue) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EffectiveEventRecoveryQueue) {
	if !from.Table.IsNull() && !from.Table.IsUnknown() {
		if toTable, ok := to.GetTable(ctx); ok {
			if fromTable, ok := from.GetTable(ctx); ok {
				// Recursively sync the fields of Table
				toTable.SyncFieldsDuringCreateOrUpdate(ctx, fromTable)
				to.SetTable(ctx, toTable)
			}
		}
	}
}

func (to *EffectiveEventRecoveryQueue) SyncFieldsDuringRead(ctx context.Context, from EffectiveEventRecoveryQueue) {
	if !from.Table.IsNull() && !from.Table.IsUnknown() {
		if toTable, ok := to.GetTable(ctx); ok {
			if fromTable, ok := from.GetTable(ctx); ok {
				toTable.SyncFieldsDuringRead(ctx, fromTable)
				to.SetTable(ctx, toTable)
			}
		}
	}
}

func (m EffectiveEventRecoveryQueue) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["enabled"] = attrs["enabled"].SetComputed()
	attrs["table"] = attrs["table"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EffectiveEventRecoveryQueue.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EffectiveEventRecoveryQueue) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"table": reflect.TypeFor[TableName](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EffectiveEventRecoveryQueue
// only implements ToObjectValue() and Type().
func (m EffectiveEventRecoveryQueue) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"enabled": m.Enabled,
			"table":   m.Table,
		})
}

// Type implements basetypes.ObjectValuable.
func (m EffectiveEventRecoveryQueue) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"enabled": types.BoolType,
			"table":   TableName{}.Type(ctx),
		},
	}
}

// GetTable returns the value of the Table field in EffectiveEventRecoveryQueue as
// a TableName value.
// If the field is unknown or null, the boolean return value is false.
func (m *EffectiveEventRecoveryQueue) GetTable(ctx context.Context) (TableName, bool) {
	var e TableName
	if m.Table.IsNull() || m.Table.IsUnknown() {
		return e, false
	}
	var v TableName
	d := m.Table.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTable sets the value of the Table field in EffectiveEventRecoveryQueue.
func (m *EffectiveEventRecoveryQueue) SetTable(ctx context.Context, v TableName) {
	vs := v.ToObjectValue(ctx)
	m.Table = vs
}

// Unwraps a transport envelope from the source data so that each contained
// event becomes its own row. Applied when the source data is read, before
// parsing.
type Envelope struct {
	CloudWatchLogs types.Object `tfsdk:"cloud_watch_logs"`

	Cribl types.Object `tfsdk:"cribl"`

	JsonArray types.Object `tfsdk:"json_array"`
}

func (to *Envelope) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Envelope) {
	if !from.CloudWatchLogs.IsNull() && !from.CloudWatchLogs.IsUnknown() {
		if toCloudWatchLogs, ok := to.GetCloudWatchLogs(ctx); ok {
			if fromCloudWatchLogs, ok := from.GetCloudWatchLogs(ctx); ok {
				// Recursively sync the fields of CloudWatchLogs
				toCloudWatchLogs.SyncFieldsDuringCreateOrUpdate(ctx, fromCloudWatchLogs)
				to.SetCloudWatchLogs(ctx, toCloudWatchLogs)
			}
		}
	}
	if !from.Cribl.IsNull() && !from.Cribl.IsUnknown() {
		if toCribl, ok := to.GetCribl(ctx); ok {
			if fromCribl, ok := from.GetCribl(ctx); ok {
				// Recursively sync the fields of Cribl
				toCribl.SyncFieldsDuringCreateOrUpdate(ctx, fromCribl)
				to.SetCribl(ctx, toCribl)
			}
		}
	}
	if !from.JsonArray.IsNull() && !from.JsonArray.IsUnknown() {
		if toJsonArray, ok := to.GetJsonArray(ctx); ok {
			if fromJsonArray, ok := from.GetJsonArray(ctx); ok {
				// Recursively sync the fields of JsonArray
				toJsonArray.SyncFieldsDuringCreateOrUpdate(ctx, fromJsonArray)
				to.SetJsonArray(ctx, toJsonArray)
			}
		}
	}
}

func (to *Envelope) SyncFieldsDuringRead(ctx context.Context, from Envelope) {
	if !from.CloudWatchLogs.IsNull() && !from.CloudWatchLogs.IsUnknown() {
		if toCloudWatchLogs, ok := to.GetCloudWatchLogs(ctx); ok {
			if fromCloudWatchLogs, ok := from.GetCloudWatchLogs(ctx); ok {
				toCloudWatchLogs.SyncFieldsDuringRead(ctx, fromCloudWatchLogs)
				to.SetCloudWatchLogs(ctx, toCloudWatchLogs)
			}
		}
	}
	if !from.Cribl.IsNull() && !from.Cribl.IsUnknown() {
		if toCribl, ok := to.GetCribl(ctx); ok {
			if fromCribl, ok := from.GetCribl(ctx); ok {
				toCribl.SyncFieldsDuringRead(ctx, fromCribl)
				to.SetCribl(ctx, toCribl)
			}
		}
	}
	if !from.JsonArray.IsNull() && !from.JsonArray.IsUnknown() {
		if toJsonArray, ok := to.GetJsonArray(ctx); ok {
			if fromJsonArray, ok := from.GetJsonArray(ctx); ok {
				toJsonArray.SyncFieldsDuringRead(ctx, fromJsonArray)
				to.SetJsonArray(ctx, toJsonArray)
			}
		}
	}
}

func (m Envelope) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cloud_watch_logs"] = attrs["cloud_watch_logs"].SetOptional()
	attrs["cribl"] = attrs["cribl"].SetOptional()
	attrs["json_array"] = attrs["json_array"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Envelope.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Envelope) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"cloud_watch_logs": reflect.TypeFor[CloudWatchLogsEnvelope](),
		"cribl":            reflect.TypeFor[CriblEnvelope](),
		"json_array":       reflect.TypeFor[JsonArrayEnvelope](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Envelope
// only implements ToObjectValue() and Type().
func (m Envelope) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cloud_watch_logs": m.CloudWatchLogs,
			"cribl":            m.Cribl,
			"json_array":       m.JsonArray,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Envelope) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cloud_watch_logs": CloudWatchLogsEnvelope{}.Type(ctx),
			"cribl":            CriblEnvelope{}.Type(ctx),
			"json_array":       JsonArrayEnvelope{}.Type(ctx),
		},
	}
}

// GetCloudWatchLogs returns the value of the CloudWatchLogs field in Envelope as
// a CloudWatchLogsEnvelope value.
// If the field is unknown or null, the boolean return value is false.
func (m *Envelope) GetCloudWatchLogs(ctx context.Context) (CloudWatchLogsEnvelope, bool) {
	var e CloudWatchLogsEnvelope
	if m.CloudWatchLogs.IsNull() || m.CloudWatchLogs.IsUnknown() {
		return e, false
	}
	var v CloudWatchLogsEnvelope
	d := m.CloudWatchLogs.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCloudWatchLogs sets the value of the CloudWatchLogs field in Envelope.
func (m *Envelope) SetCloudWatchLogs(ctx context.Context, v CloudWatchLogsEnvelope) {
	vs := v.ToObjectValue(ctx)
	m.CloudWatchLogs = vs
}

// GetCribl returns the value of the Cribl field in Envelope as
// a CriblEnvelope value.
// If the field is unknown or null, the boolean return value is false.
func (m *Envelope) GetCribl(ctx context.Context) (CriblEnvelope, bool) {
	var e CriblEnvelope
	if m.Cribl.IsNull() || m.Cribl.IsUnknown() {
		return e, false
	}
	var v CriblEnvelope
	d := m.Cribl.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCribl sets the value of the Cribl field in Envelope.
func (m *Envelope) SetCribl(ctx context.Context, v CriblEnvelope) {
	vs := v.ToObjectValue(ctx)
	m.Cribl = vs
}

// GetJsonArray returns the value of the JsonArray field in Envelope as
// a JsonArrayEnvelope value.
// If the field is unknown or null, the boolean return value is false.
func (m *Envelope) GetJsonArray(ctx context.Context) (JsonArrayEnvelope, bool) {
	var e JsonArrayEnvelope
	if m.JsonArray.IsNull() || m.JsonArray.IsUnknown() {
		return e, false
	}
	var v JsonArrayEnvelope
	d := m.JsonArray.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetJsonArray sets the value of the JsonArray field in Envelope.
func (m *Envelope) SetJsonArray(ctx context.Context, v JsonArrayEnvelope) {
	vs := v.ToObjectValue(ctx)
	m.JsonArray = vs
}

// Settings for event recovery, which keeps the records a datasource reads but
// cannot parse or match in a recovery table, where they can be queried and
// recovered. The other records continue to their usual tables. Event recovery
// retains records that no parser matched. On an Auto Loader datasource it also
// retains malformed records in the JSON, JSONL, CSV and XML formats, and source
// records that the configured `envelope` could not unwrap.
type EventRecoveryQueue struct {
	// Whether event recovery retains the records the datasource cannot parse or
	// match. On create, an omitted value defaults to enabled for a datasource
	// that supports event recovery, and to disabled otherwise. On update,
	// clearing this value leaves the saved setting unchanged. A change takes
	// effect on the next ingestion run. Turning event recovery on for a
	// datasource that does not support it is rejected. With no parsers, only an
	// Auto Loader datasource in the JSON, JSONL, CSV or XML format retains
	// records: its malformed records and the records that could not be
	// unwrapped. Any other datasource with no parsers retains nothing.
	Enabled types.Bool `tfsdk:"enabled"`
}

func (to *EventRecoveryQueue) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EventRecoveryQueue) {
}

func (to *EventRecoveryQueue) SyncFieldsDuringRead(ctx context.Context, from EventRecoveryQueue) {
}

func (m EventRecoveryQueue) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["enabled"] = attrs["enabled"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EventRecoveryQueue.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EventRecoveryQueue) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EventRecoveryQueue
// only implements ToObjectValue() and Type().
func (m EventRecoveryQueue) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"enabled": m.Enabled,
		})
}

// Type implements basetypes.ObjectValuable.
func (m EventRecoveryQueue) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"enabled": types.BoolType,
		},
	}
}

// Uses an existing Unity Catalog Delta table or view as the datasource's
// source. Mutually exclusive with `autoloader` and `unity_catalog_connection`.
type ExistingTable struct {
	// Name of the catalog the existing table lives in. Optional on create and
	// defaults to the datasource's own catalog. Cannot be changed. Reads return
	// the value as supplied; the catalog in use is reported in
	// `effective_catalog`.
	Catalog types.String `tfsdk:"catalog"`
	// Current Unity Catalog catalog name of the source table, resolved from its
	// stable table ID, so a rename of the source table is reported here without
	// changing `catalog`.
	EffectiveCatalog types.String `tfsdk:"effective_catalog"`
	// Current Unity Catalog name of the source table, resolved from its stable
	// table ID.
	EffectiveName types.String `tfsdk:"effective_name"`
	// Current Unity Catalog schema name of the source table, resolved from its
	// stable table ID.
	EffectiveSchema types.String `tfsdk:"effective_schema"`
	// Whether to ingest the rows already present in the source table when
	// ingestion first starts. Set true to ingest the existing rows and then
	// every new commit. Set false, or leave unset, to ingest only rows written
	// after the datasource starts. Defaults to false, and must be true for a
	// Delta Sharing source table. Takes effect only at first start and cannot
	// be changed. Reads return the value as supplied.
	IncludeExistingRows types.Bool `tfsdk:"include_existing_rows"`
	// Name of the source table or view. Required on create and cannot be
	// changed. Reads return the value as supplied; the table's current name is
	// reported in `effective_name`.
	Name types.String `tfsdk:"name"`
	// Name of the schema the existing table lives in. Optional, but required
	// when `catalog` is set; supplying `catalog` without `schema` is rejected.
	// Defaults to the datasource's own schema. Cannot be changed. Reads return
	// the value as supplied; the schema in use is reported in
	// `effective_schema`.
	Schema types.String `tfsdk:"schema"`
}

func (to *ExistingTable) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ExistingTable) {
}

func (to *ExistingTable) SyncFieldsDuringRead(ctx context.Context, from ExistingTable) {
}

func (m ExistingTable) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalog"] = attrs["catalog"].SetOptional()
	attrs["effective_catalog"] = attrs["effective_catalog"].SetComputed()
	attrs["effective_name"] = attrs["effective_name"].SetComputed()
	attrs["effective_schema"] = attrs["effective_schema"].SetComputed()
	attrs["include_existing_rows"] = attrs["include_existing_rows"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["schema"] = attrs["schema"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ExistingTable.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ExistingTable) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ExistingTable
// only implements ToObjectValue() and Type().
func (m ExistingTable) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog":               m.Catalog,
			"effective_catalog":     m.EffectiveCatalog,
			"effective_name":        m.EffectiveName,
			"effective_schema":      m.EffectiveSchema,
			"include_existing_rows": m.IncludeExistingRows,
			"name":                  m.Name,
			"schema":                m.Schema,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ExistingTable) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog":               types.StringType,
			"effective_catalog":     types.StringType,
			"effective_name":        types.StringType,
			"effective_schema":      types.StringType,
			"include_existing_rows": types.BoolType,
			"name":                  types.StringType,
			"schema":                types.StringType,
		},
	}
}

// Configuration for delivering events / alerts to an external destination.
//
// Exactly one of the destination variants is set; the server picks it via the
// `oneof`.
type ExportConfig struct {
	// Whether export is currently active.
	Enabled types.Bool `tfsdk:"enabled"`

	Jira types.Object `tfsdk:"jira"`

	ServiceNow types.Object `tfsdk:"service_now"`

	Tines types.Object `tfsdk:"tines"`

	Webhook types.Object `tfsdk:"webhook"`
	// Deprecated and ignored: exports always egress through the request's own
	// workspace. Kept so configs stored by older builds still round-trip.
	WorkspaceId types.String `tfsdk:"workspace_id"`
}

func (to *ExportConfig) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ExportConfig) {
	if !from.Jira.IsNull() && !from.Jira.IsUnknown() {
		if toJira, ok := to.GetJira(ctx); ok {
			if fromJira, ok := from.GetJira(ctx); ok {
				// Recursively sync the fields of Jira
				toJira.SyncFieldsDuringCreateOrUpdate(ctx, fromJira)
				to.SetJira(ctx, toJira)
			}
		}
	}
	if !from.ServiceNow.IsNull() && !from.ServiceNow.IsUnknown() {
		if toServiceNow, ok := to.GetServiceNow(ctx); ok {
			if fromServiceNow, ok := from.GetServiceNow(ctx); ok {
				// Recursively sync the fields of ServiceNow
				toServiceNow.SyncFieldsDuringCreateOrUpdate(ctx, fromServiceNow)
				to.SetServiceNow(ctx, toServiceNow)
			}
		}
	}
	if !from.Tines.IsNull() && !from.Tines.IsUnknown() {
		if toTines, ok := to.GetTines(ctx); ok {
			if fromTines, ok := from.GetTines(ctx); ok {
				// Recursively sync the fields of Tines
				toTines.SyncFieldsDuringCreateOrUpdate(ctx, fromTines)
				to.SetTines(ctx, toTines)
			}
		}
	}
	if !from.Webhook.IsNull() && !from.Webhook.IsUnknown() {
		if toWebhook, ok := to.GetWebhook(ctx); ok {
			if fromWebhook, ok := from.GetWebhook(ctx); ok {
				// Recursively sync the fields of Webhook
				toWebhook.SyncFieldsDuringCreateOrUpdate(ctx, fromWebhook)
				to.SetWebhook(ctx, toWebhook)
			}
		}
	}
}

func (to *ExportConfig) SyncFieldsDuringRead(ctx context.Context, from ExportConfig) {
	if !from.Jira.IsNull() && !from.Jira.IsUnknown() {
		if toJira, ok := to.GetJira(ctx); ok {
			if fromJira, ok := from.GetJira(ctx); ok {
				toJira.SyncFieldsDuringRead(ctx, fromJira)
				to.SetJira(ctx, toJira)
			}
		}
	}
	if !from.ServiceNow.IsNull() && !from.ServiceNow.IsUnknown() {
		if toServiceNow, ok := to.GetServiceNow(ctx); ok {
			if fromServiceNow, ok := from.GetServiceNow(ctx); ok {
				toServiceNow.SyncFieldsDuringRead(ctx, fromServiceNow)
				to.SetServiceNow(ctx, toServiceNow)
			}
		}
	}
	if !from.Tines.IsNull() && !from.Tines.IsUnknown() {
		if toTines, ok := to.GetTines(ctx); ok {
			if fromTines, ok := from.GetTines(ctx); ok {
				toTines.SyncFieldsDuringRead(ctx, fromTines)
				to.SetTines(ctx, toTines)
			}
		}
	}
	if !from.Webhook.IsNull() && !from.Webhook.IsUnknown() {
		if toWebhook, ok := to.GetWebhook(ctx); ok {
			if fromWebhook, ok := from.GetWebhook(ctx); ok {
				toWebhook.SyncFieldsDuringRead(ctx, fromWebhook)
				to.SetWebhook(ctx, toWebhook)
			}
		}
	}
}

func (m ExportConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["enabled"] = attrs["enabled"].SetOptional()
	attrs["jira"] = attrs["jira"].SetOptional()
	attrs["service_now"] = attrs["service_now"].SetOptional()
	attrs["tines"] = attrs["tines"].SetOptional()
	attrs["webhook"] = attrs["webhook"].SetOptional()
	attrs["workspace_id"] = attrs["workspace_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ExportConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ExportConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"jira":        reflect.TypeFor[JiraExportConfig](),
		"service_now": reflect.TypeFor[ServiceNowExportConfig](),
		"tines":       reflect.TypeFor[TinesExportConfig](),
		"webhook":     reflect.TypeFor[WebhookExportConfig](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ExportConfig
// only implements ToObjectValue() and Type().
func (m ExportConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"enabled":      m.Enabled,
			"jira":         m.Jira,
			"service_now":  m.ServiceNow,
			"tines":        m.Tines,
			"webhook":      m.Webhook,
			"workspace_id": m.WorkspaceId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ExportConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"enabled":      types.BoolType,
			"jira":         JiraExportConfig{}.Type(ctx),
			"service_now":  ServiceNowExportConfig{}.Type(ctx),
			"tines":        TinesExportConfig{}.Type(ctx),
			"webhook":      WebhookExportConfig{}.Type(ctx),
			"workspace_id": types.StringType,
		},
	}
}

// GetJira returns the value of the Jira field in ExportConfig as
// a JiraExportConfig value.
// If the field is unknown or null, the boolean return value is false.
func (m *ExportConfig) GetJira(ctx context.Context) (JiraExportConfig, bool) {
	var e JiraExportConfig
	if m.Jira.IsNull() || m.Jira.IsUnknown() {
		return e, false
	}
	var v JiraExportConfig
	d := m.Jira.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetJira sets the value of the Jira field in ExportConfig.
func (m *ExportConfig) SetJira(ctx context.Context, v JiraExportConfig) {
	vs := v.ToObjectValue(ctx)
	m.Jira = vs
}

// GetServiceNow returns the value of the ServiceNow field in ExportConfig as
// a ServiceNowExportConfig value.
// If the field is unknown or null, the boolean return value is false.
func (m *ExportConfig) GetServiceNow(ctx context.Context) (ServiceNowExportConfig, bool) {
	var e ServiceNowExportConfig
	if m.ServiceNow.IsNull() || m.ServiceNow.IsUnknown() {
		return e, false
	}
	var v ServiceNowExportConfig
	d := m.ServiceNow.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetServiceNow sets the value of the ServiceNow field in ExportConfig.
func (m *ExportConfig) SetServiceNow(ctx context.Context, v ServiceNowExportConfig) {
	vs := v.ToObjectValue(ctx)
	m.ServiceNow = vs
}

// GetTines returns the value of the Tines field in ExportConfig as
// a TinesExportConfig value.
// If the field is unknown or null, the boolean return value is false.
func (m *ExportConfig) GetTines(ctx context.Context) (TinesExportConfig, bool) {
	var e TinesExportConfig
	if m.Tines.IsNull() || m.Tines.IsUnknown() {
		return e, false
	}
	var v TinesExportConfig
	d := m.Tines.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTines sets the value of the Tines field in ExportConfig.
func (m *ExportConfig) SetTines(ctx context.Context, v TinesExportConfig) {
	vs := v.ToObjectValue(ctx)
	m.Tines = vs
}

// GetWebhook returns the value of the Webhook field in ExportConfig as
// a WebhookExportConfig value.
// If the field is unknown or null, the boolean return value is false.
func (m *ExportConfig) GetWebhook(ctx context.Context) (WebhookExportConfig, bool) {
	var e WebhookExportConfig
	if m.Webhook.IsNull() || m.Webhook.IsUnknown() {
		return e, false
	}
	var v WebhookExportConfig
	d := m.Webhook.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetWebhook sets the value of the Webhook field in ExportConfig.
func (m *ExportConfig) SetWebhook(ctx context.Context, v WebhookExportConfig) {
	vs := v.ToObjectValue(ctx)
	m.Webhook = vs
}

// Timing for a datasource schedule that runs when new files arrive at the
// datasource's location.
type FileArrivalSchedule struct {
	// Minimum time since the trigger last fired before it starts another run,
	// as a duration string (e.g. `10m`). Must be at least `1m`.
	MinTimeBetweenTriggers types.String `tfsdk:"min_time_between_triggers"`
	// How long no new files must arrive before a run starts, as a duration
	// string (e.g. `5m`). Each new file restarts the wait. Must be at least
	// `1m` when set; unset means no wait.
	WaitAfterLastChange types.String `tfsdk:"wait_after_last_change"`
}

func (to *FileArrivalSchedule) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from FileArrivalSchedule) {
}

func (to *FileArrivalSchedule) SyncFieldsDuringRead(ctx context.Context, from FileArrivalSchedule) {
}

func (m FileArrivalSchedule) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["min_time_between_triggers"] = attrs["min_time_between_triggers"].SetRequired()
	attrs["wait_after_last_change"] = attrs["wait_after_last_change"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in FileArrivalSchedule.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m FileArrivalSchedule) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, FileArrivalSchedule
// only implements ToObjectValue() and Type().
func (m FileArrivalSchedule) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"min_time_between_triggers": m.MinTimeBetweenTriggers,
			"wait_after_last_change":    m.WaitAfterLastChange,
		})
}

// Type implements basetypes.ObjectValuable.
func (m FileArrivalSchedule) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"min_time_between_triggers": types.StringType,
			"wait_after_last_change":    types.StringType,
		},
	}
}

type GetAlertConfigRequest struct {
	Name types.String `tfsdk:"-"`
}

func (to *GetAlertConfigRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetAlertConfigRequest) {
}

func (to *GetAlertConfigRequest) SyncFieldsDuringRead(ctx context.Context, from GetAlertConfigRequest) {
}

func (m GetAlertConfigRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetAlertConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetAlertConfigRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetAlertConfigRequest
// only implements ToObjectValue() and Type().
func (m GetAlertConfigRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetAlertConfigRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetBuiltinParserRequest struct {
	// Resource name. Format: `builtin-parsers/{parser_id}`.
	Name types.String `tfsdk:"-"`
}

func (to *GetBuiltinParserRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetBuiltinParserRequest) {
}

func (to *GetBuiltinParserRequest) SyncFieldsDuringRead(ctx context.Context, from GetBuiltinParserRequest) {
}

func (m GetBuiltinParserRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetBuiltinParserRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetBuiltinParserRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetBuiltinParserRequest
// only implements ToObjectValue() and Type().
func (m GetBuiltinParserRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetBuiltinParserRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetBuiltinParserVersionRequest struct {
	// Resource name of the version. Format:
	// `builtin-parsers/{parser_id}/versions/{version}`, where `{version}` is
	// either a version number or the alias `latest`.
	Name types.String `tfsdk:"-"`
}

func (to *GetBuiltinParserVersionRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetBuiltinParserVersionRequest) {
}

func (to *GetBuiltinParserVersionRequest) SyncFieldsDuringRead(ctx context.Context, from GetBuiltinParserVersionRequest) {
}

func (m GetBuiltinParserVersionRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetBuiltinParserVersionRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetBuiltinParserVersionRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetBuiltinParserVersionRequest
// only implements ToObjectValue() and Type().
func (m GetBuiltinParserVersionRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetBuiltinParserVersionRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetCommonConfigRequest struct {
	Name types.String `tfsdk:"-"`
}

func (to *GetCommonConfigRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetCommonConfigRequest) {
}

func (to *GetCommonConfigRequest) SyncFieldsDuringRead(ctx context.Context, from GetCommonConfigRequest) {
}

func (m GetCommonConfigRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetCommonConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetCommonConfigRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetCommonConfigRequest
// only implements ToObjectValue() and Type().
func (m GetCommonConfigRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetCommonConfigRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetContentLibraryRuleRequest struct {
	// Resource name. Format: `content-library/rules/{content_resource_id}`.
	Name types.String `tfsdk:"-"`
}

func (to *GetContentLibraryRuleRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetContentLibraryRuleRequest) {
}

func (to *GetContentLibraryRuleRequest) SyncFieldsDuringRead(ctx context.Context, from GetContentLibraryRuleRequest) {
}

func (m GetContentLibraryRuleRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetContentLibraryRuleRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetContentLibraryRuleRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetContentLibraryRuleRequest
// only implements ToObjectValue() and Type().
func (m GetContentLibraryRuleRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetContentLibraryRuleRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetDatasourceConfigRequest struct {
	Name types.String `tfsdk:"-"`
}

func (to *GetDatasourceConfigRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetDatasourceConfigRequest) {
}

func (to *GetDatasourceConfigRequest) SyncFieldsDuringRead(ctx context.Context, from GetDatasourceConfigRequest) {
}

func (m GetDatasourceConfigRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetDatasourceConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetDatasourceConfigRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetDatasourceConfigRequest
// only implements ToObjectValue() and Type().
func (m GetDatasourceConfigRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetDatasourceConfigRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetDatasourceRequest struct {
	Name types.String `tfsdk:"-"`
}

func (to *GetDatasourceRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetDatasourceRequest) {
}

func (to *GetDatasourceRequest) SyncFieldsDuringRead(ctx context.Context, from GetDatasourceRequest) {
}

func (m GetDatasourceRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetDatasourceRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetDatasourceRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetDatasourceRequest
// only implements ToObjectValue() and Type().
func (m GetDatasourceRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetDatasourceRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetParserRequest struct {
	// Resource name of the parser. Format: `parsers/{parser_id}`.
	Name types.String `tfsdk:"-"`
}

func (to *GetParserRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetParserRequest) {
}

func (to *GetParserRequest) SyncFieldsDuringRead(ctx context.Context, from GetParserRequest) {
}

func (m GetParserRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetParserRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetParserRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetParserRequest
// only implements ToObjectValue() and Type().
func (m GetParserRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetParserRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetParserVersionRequest struct {
	// Resource name of the version. Format:
	// `parsers/{parser_id}/versions/{version}`, where `{version}` is either a
	// version number or the alias `latest`. `latest` is NOT_FOUND when every
	// version of the parser has been deleted.
	Name types.String `tfsdk:"-"`
}

func (to *GetParserVersionRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetParserVersionRequest) {
}

func (to *GetParserVersionRequest) SyncFieldsDuringRead(ctx context.Context, from GetParserVersionRequest) {
}

func (m GetParserVersionRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetParserVersionRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetParserVersionRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetParserVersionRequest
// only implements ToObjectValue() and Type().
func (m GetParserVersionRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetParserVersionRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetRuleConfigRequest struct {
	Name types.String `tfsdk:"-"`
}

func (to *GetRuleConfigRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetRuleConfigRequest) {
}

func (to *GetRuleConfigRequest) SyncFieldsDuringRead(ctx context.Context, from GetRuleConfigRequest) {
}

func (m GetRuleConfigRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetRuleConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetRuleConfigRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetRuleConfigRequest
// only implements ToObjectValue() and Type().
func (m GetRuleConfigRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetRuleConfigRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetRuleRequest struct {
	// Full resource name of the detection rule, in the form `rules/{rule_id}`.
	Name types.String `tfsdk:"-"`
}

func (to *GetRuleRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetRuleRequest) {
}

func (to *GetRuleRequest) SyncFieldsDuringRead(ctx context.Context, from GetRuleRequest) {
}

func (m GetRuleRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetRuleRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetRuleRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetRuleRequest
// only implements ToObjectValue() and Type().
func (m GetRuleRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetRuleRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type JiraExportConfig struct {
	// Three-level Unity Catalog name (`catalog.schema.secret`) of the secret
	// holding the Jira API token, paired with `user_email` as the Jira Cloud
	// basic-auth credential (`email:token`). Only the name is stored; the token
	// is read when an alert is exported, so rotating the secret takes effect
	// without editing this config.
	ApiTokenUcSecret types.String `tfsdk:"api_token_uc_secret"`
	// Default issue type for created tickets (e.g. `Task`, `Incident`). Jira
	// issue creation requires an issue type, so it is validated at config-save
	// time rather than failing the export at Jira later.
	DefaultIssueType types.String `tfsdk:"default_issue_type"`
	// Jira instance URL (e.g. `https://acme.atlassian.net`).
	InstanceUrl types.String `tfsdk:"instance_url"`
	// Jira project key the exported issues are created under.
	ProjectKey types.String `tfsdk:"project_key"`
	// User email paired with the API token for Jira Cloud basic auth.
	UserEmail types.String `tfsdk:"user_email"`
}

func (to *JiraExportConfig) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from JiraExportConfig) {
}

func (to *JiraExportConfig) SyncFieldsDuringRead(ctx context.Context, from JiraExportConfig) {
}

func (m JiraExportConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["api_token_uc_secret"] = attrs["api_token_uc_secret"].SetRequired()
	attrs["default_issue_type"] = attrs["default_issue_type"].SetRequired()
	attrs["instance_url"] = attrs["instance_url"].SetRequired()
	attrs["project_key"] = attrs["project_key"].SetRequired()
	attrs["user_email"] = attrs["user_email"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in JiraExportConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m JiraExportConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, JiraExportConfig
// only implements ToObjectValue() and Type().
func (m JiraExportConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"api_token_uc_secret": m.ApiTokenUcSecret,
			"default_issue_type":  m.DefaultIssueType,
			"instance_url":        m.InstanceUrl,
			"project_key":         m.ProjectKey,
			"user_email":          m.UserEmail,
		})
}

// Type implements basetypes.ObjectValuable.
func (m JiraExportConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"api_token_uc_secret": types.StringType,
			"default_issue_type":  types.StringType,
			"instance_url":        types.StringType,
			"project_key":         types.StringType,
			"user_email":          types.StringType,
		},
	}
}

// Unwraps a JSON array of events into one row per array element.
type JsonArrayEnvelope struct {
	// Name of the root-level key that holds the array of events, for example
	// `Records`. Leave empty or omit when the document itself is a JSON array.
	// Nested paths are not supported.
	Path types.String `tfsdk:"path"`
}

func (to *JsonArrayEnvelope) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from JsonArrayEnvelope) {
}

func (to *JsonArrayEnvelope) SyncFieldsDuringRead(ctx context.Context, from JsonArrayEnvelope) {
}

func (m JsonArrayEnvelope) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["path"] = attrs["path"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in JsonArrayEnvelope.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m JsonArrayEnvelope) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, JsonArrayEnvelope
// only implements ToObjectValue() and Type().
func (m JsonArrayEnvelope) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"path": m.Path,
		})
}

// Type implements basetypes.ObjectValuable.
func (m JsonArrayEnvelope) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"path": types.StringType,
		},
	}
}

type ListBuiltinParserVersionsRequest struct {
	// Maximum number of results to return in one page. If unset or 0, at most
	// 100 versions are returned. The maximum allowed value is 1000.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous `ListBuiltinParserVersions` response, used to
	// fetch the next page of results.
	PageToken types.String `tfsdk:"-"`
	// Resource name of the built-in parser whose versions are listed. Format:
	// `builtin-parsers/{parser_id}`.
	Parent types.String `tfsdk:"-"`
}

func (to *ListBuiltinParserVersionsRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBuiltinParserVersionsRequest) {
}

func (to *ListBuiltinParserVersionsRequest) SyncFieldsDuringRead(ctx context.Context, from ListBuiltinParserVersionsRequest) {
}

func (m ListBuiltinParserVersionsRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBuiltinParserVersionsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBuiltinParserVersionsRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBuiltinParserVersionsRequest
// only implements ToObjectValue() and Type().
func (m ListBuiltinParserVersionsRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBuiltinParserVersionsRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

// A page of built-in version metadata, without the specs.
type ListBuiltinParserVersionsResponse struct {
	// Version metadata only, oldest first, without the spec.
	BuiltinParserVersions types.List `tfsdk:"builtin_parser_versions"`
	// Opaque token for fetching the next page; pass it as `page_token` on the
	// next call. It is empty when there are no more results.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListBuiltinParserVersionsResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBuiltinParserVersionsResponse) {
	if !from.BuiltinParserVersions.IsNull() && !from.BuiltinParserVersions.IsUnknown() && to.BuiltinParserVersions.IsNull() && len(from.BuiltinParserVersions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for BuiltinParserVersions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.BuiltinParserVersions = from.BuiltinParserVersions
	}
	if !from.BuiltinParserVersions.IsNull() && !from.BuiltinParserVersions.IsUnknown() {
		if toBuiltinParserVersions, ok := to.GetBuiltinParserVersions(ctx); ok {
			if fromBuiltinParserVersions, ok := from.GetBuiltinParserVersions(ctx); ok {
				// Recursively sync the fields of each BuiltinParserVersions element by position.
				for i := range toBuiltinParserVersions {
					if i < len(fromBuiltinParserVersions) {
						toBuiltinParserVersions[i].SyncFieldsDuringCreateOrUpdate(ctx, fromBuiltinParserVersions[i])
					}
				}
				to.SetBuiltinParserVersions(ctx, toBuiltinParserVersions)
			}
		}
	}
}

func (to *ListBuiltinParserVersionsResponse) SyncFieldsDuringRead(ctx context.Context, from ListBuiltinParserVersionsResponse) {
	if !from.BuiltinParserVersions.IsNull() && !from.BuiltinParserVersions.IsUnknown() && to.BuiltinParserVersions.IsNull() && len(from.BuiltinParserVersions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for BuiltinParserVersions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.BuiltinParserVersions = from.BuiltinParserVersions
	}
	if !from.BuiltinParserVersions.IsNull() && !from.BuiltinParserVersions.IsUnknown() {
		if toBuiltinParserVersions, ok := to.GetBuiltinParserVersions(ctx); ok {
			if fromBuiltinParserVersions, ok := from.GetBuiltinParserVersions(ctx); ok {
				for i := range toBuiltinParserVersions {
					if i < len(fromBuiltinParserVersions) {
						toBuiltinParserVersions[i].SyncFieldsDuringRead(ctx, fromBuiltinParserVersions[i])
					}
				}
				to.SetBuiltinParserVersions(ctx, toBuiltinParserVersions)
			}
		}
	}
}

func (m ListBuiltinParserVersionsResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["builtin_parser_versions"] = attrs["builtin_parser_versions"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBuiltinParserVersionsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBuiltinParserVersionsResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"builtin_parser_versions": reflect.TypeFor[BuiltinParserVersion](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBuiltinParserVersionsResponse
// only implements ToObjectValue() and Type().
func (m ListBuiltinParserVersionsResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"builtin_parser_versions": m.BuiltinParserVersions,
			"next_page_token":         m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBuiltinParserVersionsResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"builtin_parser_versions": basetypes.ListType{
				ElemType: BuiltinParserVersion{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetBuiltinParserVersions returns the value of the BuiltinParserVersions field in ListBuiltinParserVersionsResponse as
// a slice of BuiltinParserVersion values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListBuiltinParserVersionsResponse) GetBuiltinParserVersions(ctx context.Context) ([]BuiltinParserVersion, bool) {
	if m.BuiltinParserVersions.IsNull() || m.BuiltinParserVersions.IsUnknown() {
		return nil, false
	}
	var v []BuiltinParserVersion
	d := m.BuiltinParserVersions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBuiltinParserVersions sets the value of the BuiltinParserVersions field in ListBuiltinParserVersionsResponse.
func (m *ListBuiltinParserVersionsResponse) SetBuiltinParserVersions(ctx context.Context, v []BuiltinParserVersion) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["builtin_parser_versions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.BuiltinParserVersions = types.ListValueMust(t, vs)
}

type ListBuiltinParsersRequest struct {
	// AIP-160 filter expression. Built-ins are filterable by their `tags`; the
	// exact tag-filter grammar is defined by the server.
	Filter types.String `tfsdk:"-"`
	// Maximum number of results to return in one page. This is a best-effort
	// upper bound, not a guarantee: the server may return fewer items than
	// requested (even zero) while more results still exist. If unset or 0, the
	// server picks a default.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous `ListBuiltinParsers` response, used to fetch
	// the next page of results.
	PageToken types.String `tfsdk:"-"`
}

func (to *ListBuiltinParsersRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBuiltinParsersRequest) {
}

func (to *ListBuiltinParsersRequest) SyncFieldsDuringRead(ctx context.Context, from ListBuiltinParsersRequest) {
}

func (m ListBuiltinParsersRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBuiltinParsersRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBuiltinParsersRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBuiltinParsersRequest
// only implements ToObjectValue() and Type().
func (m ListBuiltinParsersRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"filter":     m.Filter,
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBuiltinParsersRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"filter":     types.StringType,
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

// A page of built-in parsers, without their specs.
type ListBuiltinParsersResponse struct {
	// Summary rows: the container fields only, without the spec. Read a spec
	// with `GetBuiltinParserVersion`.
	BuiltinParsers types.List `tfsdk:"builtin_parsers"`
	// Opaque token for fetching the next page; pass it as `page_token` on the
	// next call. It is empty only when there are no more results. Page size is
	// best-effort, so a short or even empty page does not mean the end; keep
	// paging until this token is empty, which is the only reliable
	// end-of-results signal.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListBuiltinParsersResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBuiltinParsersResponse) {
	if !from.BuiltinParsers.IsNull() && !from.BuiltinParsers.IsUnknown() && to.BuiltinParsers.IsNull() && len(from.BuiltinParsers.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for BuiltinParsers, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.BuiltinParsers = from.BuiltinParsers
	}
	if !from.BuiltinParsers.IsNull() && !from.BuiltinParsers.IsUnknown() {
		if toBuiltinParsers, ok := to.GetBuiltinParsers(ctx); ok {
			if fromBuiltinParsers, ok := from.GetBuiltinParsers(ctx); ok {
				// Recursively sync the fields of each BuiltinParsers element by position.
				for i := range toBuiltinParsers {
					if i < len(fromBuiltinParsers) {
						toBuiltinParsers[i].SyncFieldsDuringCreateOrUpdate(ctx, fromBuiltinParsers[i])
					}
				}
				to.SetBuiltinParsers(ctx, toBuiltinParsers)
			}
		}
	}
}

func (to *ListBuiltinParsersResponse) SyncFieldsDuringRead(ctx context.Context, from ListBuiltinParsersResponse) {
	if !from.BuiltinParsers.IsNull() && !from.BuiltinParsers.IsUnknown() && to.BuiltinParsers.IsNull() && len(from.BuiltinParsers.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for BuiltinParsers, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.BuiltinParsers = from.BuiltinParsers
	}
	if !from.BuiltinParsers.IsNull() && !from.BuiltinParsers.IsUnknown() {
		if toBuiltinParsers, ok := to.GetBuiltinParsers(ctx); ok {
			if fromBuiltinParsers, ok := from.GetBuiltinParsers(ctx); ok {
				for i := range toBuiltinParsers {
					if i < len(fromBuiltinParsers) {
						toBuiltinParsers[i].SyncFieldsDuringRead(ctx, fromBuiltinParsers[i])
					}
				}
				to.SetBuiltinParsers(ctx, toBuiltinParsers)
			}
		}
	}
}

func (m ListBuiltinParsersResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["builtin_parsers"] = attrs["builtin_parsers"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBuiltinParsersResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBuiltinParsersResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"builtin_parsers": reflect.TypeFor[BuiltinParser](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBuiltinParsersResponse
// only implements ToObjectValue() and Type().
func (m ListBuiltinParsersResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"builtin_parsers": m.BuiltinParsers,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBuiltinParsersResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"builtin_parsers": basetypes.ListType{
				ElemType: BuiltinParser{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetBuiltinParsers returns the value of the BuiltinParsers field in ListBuiltinParsersResponse as
// a slice of BuiltinParser values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListBuiltinParsersResponse) GetBuiltinParsers(ctx context.Context) ([]BuiltinParser, bool) {
	if m.BuiltinParsers.IsNull() || m.BuiltinParsers.IsUnknown() {
		return nil, false
	}
	var v []BuiltinParser
	d := m.BuiltinParsers.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBuiltinParsers sets the value of the BuiltinParsers field in ListBuiltinParsersResponse.
func (m *ListBuiltinParsersResponse) SetBuiltinParsers(ctx context.Context, v []BuiltinParser) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["builtin_parsers"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.BuiltinParsers = types.ListValueMust(t, vs)
}

type ListContentLibraryRulesRequest struct {
	// Maximum number of rules to return. 0 uses the server default, and a value
	// above 1000 is coerced to 1000. The server may return fewer.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous ListContentLibraryRules response.
	PageToken types.String `tfsdk:"-"`
}

func (to *ListContentLibraryRulesRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListContentLibraryRulesRequest) {
}

func (to *ListContentLibraryRulesRequest) SyncFieldsDuringRead(ctx context.Context, from ListContentLibraryRulesRequest) {
}

func (m ListContentLibraryRulesRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListContentLibraryRulesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListContentLibraryRulesRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListContentLibraryRulesRequest
// only implements ToObjectValue() and Type().
func (m ListContentLibraryRulesRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListContentLibraryRulesRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

// A page of Content Library rules.
type ListContentLibraryRulesResponse struct {
	// Contains the rules on this page. List omits `template`.
	ContentLibraryRules types.List `tfsdk:"content_library_rules"`
	// Cursor for the next page, absent on the final page.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListContentLibraryRulesResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListContentLibraryRulesResponse) {
	if !from.ContentLibraryRules.IsNull() && !from.ContentLibraryRules.IsUnknown() && to.ContentLibraryRules.IsNull() && len(from.ContentLibraryRules.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ContentLibraryRules, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ContentLibraryRules = from.ContentLibraryRules
	}
	if !from.ContentLibraryRules.IsNull() && !from.ContentLibraryRules.IsUnknown() {
		if toContentLibraryRules, ok := to.GetContentLibraryRules(ctx); ok {
			if fromContentLibraryRules, ok := from.GetContentLibraryRules(ctx); ok {
				// Recursively sync the fields of each ContentLibraryRules element by position.
				for i := range toContentLibraryRules {
					if i < len(fromContentLibraryRules) {
						toContentLibraryRules[i].SyncFieldsDuringCreateOrUpdate(ctx, fromContentLibraryRules[i])
					}
				}
				to.SetContentLibraryRules(ctx, toContentLibraryRules)
			}
		}
	}
}

func (to *ListContentLibraryRulesResponse) SyncFieldsDuringRead(ctx context.Context, from ListContentLibraryRulesResponse) {
	if !from.ContentLibraryRules.IsNull() && !from.ContentLibraryRules.IsUnknown() && to.ContentLibraryRules.IsNull() && len(from.ContentLibraryRules.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ContentLibraryRules, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ContentLibraryRules = from.ContentLibraryRules
	}
	if !from.ContentLibraryRules.IsNull() && !from.ContentLibraryRules.IsUnknown() {
		if toContentLibraryRules, ok := to.GetContentLibraryRules(ctx); ok {
			if fromContentLibraryRules, ok := from.GetContentLibraryRules(ctx); ok {
				for i := range toContentLibraryRules {
					if i < len(fromContentLibraryRules) {
						toContentLibraryRules[i].SyncFieldsDuringRead(ctx, fromContentLibraryRules[i])
					}
				}
				to.SetContentLibraryRules(ctx, toContentLibraryRules)
			}
		}
	}
}

func (m ListContentLibraryRulesResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["content_library_rules"] = attrs["content_library_rules"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListContentLibraryRulesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListContentLibraryRulesResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"content_library_rules": reflect.TypeFor[ContentLibraryRule](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListContentLibraryRulesResponse
// only implements ToObjectValue() and Type().
func (m ListContentLibraryRulesResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"content_library_rules": m.ContentLibraryRules,
			"next_page_token":       m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListContentLibraryRulesResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"content_library_rules": basetypes.ListType{
				ElemType: ContentLibraryRule{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetContentLibraryRules returns the value of the ContentLibraryRules field in ListContentLibraryRulesResponse as
// a slice of ContentLibraryRule values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListContentLibraryRulesResponse) GetContentLibraryRules(ctx context.Context) ([]ContentLibraryRule, bool) {
	if m.ContentLibraryRules.IsNull() || m.ContentLibraryRules.IsUnknown() {
		return nil, false
	}
	var v []ContentLibraryRule
	d := m.ContentLibraryRules.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetContentLibraryRules sets the value of the ContentLibraryRules field in ListContentLibraryRulesResponse.
func (m *ListContentLibraryRulesResponse) SetContentLibraryRules(ctx context.Context, v []ContentLibraryRule) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["content_library_rules"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ContentLibraryRules = types.ListValueMust(t, vs)
}

type ListDatasourcesRequest struct {
	// Name of the Unity Catalog catalog to list datasources from. Required;
	// each request lists the datasources of a single catalog.
	CatalogName types.String `tfsdk:"-"`
	// Filter expression that restricts the results to datasources with a given
	// name, for example `datasource_name = "my_source"`. Only a single
	// exact-match comparison on `datasource_name` is supported, and it matches
	// the datasource's current Unity Catalog name, which reads report in
	// `effective_datasource_name`. Filtered results are returned in a single
	// page.
	Filter types.String `tfsdk:"-"`
	// Maximum number of results to return in one page. This is a best-effort
	// upper bound, not a guarantee: the server may return fewer items than
	// requested (even zero) while more results still exist. If unset or 0, the
	// server picks a default.
	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
	// Name of a Unity Catalog schema in `catalog_name`. Optional; if set, only
	// the datasources in this schema are returned, and if omitted, the
	// datasources in all schemas of the catalog are returned.
	SchemaName types.String `tfsdk:"-"`
	// Which fields to return for each datasource. Defaults to
	// `DATASOURCE_VIEW_FULL`. `DATASOURCE_VIEW_BASIC` returns only the identity
	// and Unity Catalog location fields.
	View types.String `tfsdk:"-"`
}

func (to *ListDatasourcesRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListDatasourcesRequest) {
}

func (to *ListDatasourcesRequest) SyncFieldsDuringRead(ctx context.Context, from ListDatasourcesRequest) {
}

func (m ListDatasourcesRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()
	attrs["catalog_name"] = attrs["catalog_name"].SetRequired()
	attrs["schema_name"] = attrs["schema_name"].SetOptional()
	attrs["view"] = attrs["view"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListDatasourcesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListDatasourcesRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListDatasourcesRequest
// only implements ToObjectValue() and Type().
func (m ListDatasourcesRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog_name": m.CatalogName,
			"filter":       m.Filter,
			"page_size":    m.PageSize,
			"page_token":   m.PageToken,
			"schema_name":  m.SchemaName,
			"view":         m.View,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListDatasourcesRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog_name": types.StringType,
			"filter":       types.StringType,
			"page_size":    types.Int64Type,
			"page_token":   types.StringType,
			"schema_name":  types.StringType,
			"view":         types.StringType,
		},
	}
}

type ListDatasourcesResponse struct {
	Datasources types.List `tfsdk:"datasources"`
	// Opaque token for fetching the next page; pass it as `page_token` on the
	// next call. It is empty only when there are no more results. Page size is
	// best-effort, so a short or even empty page does not mean the end; keep
	// paging until this token is empty, which is the only reliable
	// end-of-results signal.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListDatasourcesResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListDatasourcesResponse) {
	if !from.Datasources.IsNull() && !from.Datasources.IsUnknown() && to.Datasources.IsNull() && len(from.Datasources.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Datasources, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Datasources = from.Datasources
	}
	if !from.Datasources.IsNull() && !from.Datasources.IsUnknown() {
		if toDatasources, ok := to.GetDatasources(ctx); ok {
			if fromDatasources, ok := from.GetDatasources(ctx); ok {
				// Recursively sync the fields of each Datasources element by position.
				for i := range toDatasources {
					if i < len(fromDatasources) {
						toDatasources[i].SyncFieldsDuringCreateOrUpdate(ctx, fromDatasources[i])
					}
				}
				to.SetDatasources(ctx, toDatasources)
			}
		}
	}
}

func (to *ListDatasourcesResponse) SyncFieldsDuringRead(ctx context.Context, from ListDatasourcesResponse) {
	if !from.Datasources.IsNull() && !from.Datasources.IsUnknown() && to.Datasources.IsNull() && len(from.Datasources.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Datasources, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Datasources = from.Datasources
	}
	if !from.Datasources.IsNull() && !from.Datasources.IsUnknown() {
		if toDatasources, ok := to.GetDatasources(ctx); ok {
			if fromDatasources, ok := from.GetDatasources(ctx); ok {
				for i := range toDatasources {
					if i < len(fromDatasources) {
						toDatasources[i].SyncFieldsDuringRead(ctx, fromDatasources[i])
					}
				}
				to.SetDatasources(ctx, toDatasources)
			}
		}
	}
}

func (m ListDatasourcesResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["datasources"] = attrs["datasources"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListDatasourcesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListDatasourcesResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"datasources": reflect.TypeFor[Datasource](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListDatasourcesResponse
// only implements ToObjectValue() and Type().
func (m ListDatasourcesResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"datasources":     m.Datasources,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListDatasourcesResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"datasources": basetypes.ListType{
				ElemType: Datasource{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetDatasources returns the value of the Datasources field in ListDatasourcesResponse as
// a slice of Datasource values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListDatasourcesResponse) GetDatasources(ctx context.Context) ([]Datasource, bool) {
	if m.Datasources.IsNull() || m.Datasources.IsUnknown() {
		return nil, false
	}
	var v []Datasource
	d := m.Datasources.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDatasources sets the value of the Datasources field in ListDatasourcesResponse.
func (m *ListDatasourcesResponse) SetDatasources(ctx context.Context, v []Datasource) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["datasources"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Datasources = types.ListValueMust(t, vs)
}

type ListParserVersionsRequest struct {
	// Maximum number of results to return in one page. This is a best-effort
	// upper bound, not a guarantee: the server may return fewer items than
	// requested (even zero) while more results still exist. If unset or 0, the
	// server picks a default.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous `ListParserVersions` response, used to fetch
	// the next page of results. Send the same `parent` when requesting later
	// pages; a token from a request for a different parser is rejected.
	PageToken types.String `tfsdk:"-"`
	// Resource name of the parser whose versions are listed. Format:
	// `parsers/{parser_id}`.
	Parent types.String `tfsdk:"-"`
}

func (to *ListParserVersionsRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListParserVersionsRequest) {
}

func (to *ListParserVersionsRequest) SyncFieldsDuringRead(ctx context.Context, from ListParserVersionsRequest) {
}

func (m ListParserVersionsRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListParserVersionsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListParserVersionsRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListParserVersionsRequest
// only implements ToObjectValue() and Type().
func (m ListParserVersionsRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListParserVersionsRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

// A page of version metadata, without the specs.
type ListParserVersionsResponse struct {
	// Opaque token for fetching the next page; pass it as `page_token` on the
	// next call. It is empty only when there are no more results. Page size is
	// best-effort, so a short or even empty page does not mean the end; keep
	// paging until this token is empty, which is the only reliable
	// end-of-results signal.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// Version metadata only, oldest first, without the spec. Each row's
	// `create_time` and `created_by` are that version's own.
	ParserVersions types.List `tfsdk:"parser_versions"`
}

func (to *ListParserVersionsResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListParserVersionsResponse) {
	if !from.ParserVersions.IsNull() && !from.ParserVersions.IsUnknown() && to.ParserVersions.IsNull() && len(from.ParserVersions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ParserVersions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ParserVersions = from.ParserVersions
	}
	if !from.ParserVersions.IsNull() && !from.ParserVersions.IsUnknown() {
		if toParserVersions, ok := to.GetParserVersions(ctx); ok {
			if fromParserVersions, ok := from.GetParserVersions(ctx); ok {
				// Recursively sync the fields of each ParserVersions element by position.
				for i := range toParserVersions {
					if i < len(fromParserVersions) {
						toParserVersions[i].SyncFieldsDuringCreateOrUpdate(ctx, fromParserVersions[i])
					}
				}
				to.SetParserVersions(ctx, toParserVersions)
			}
		}
	}
}

func (to *ListParserVersionsResponse) SyncFieldsDuringRead(ctx context.Context, from ListParserVersionsResponse) {
	if !from.ParserVersions.IsNull() && !from.ParserVersions.IsUnknown() && to.ParserVersions.IsNull() && len(from.ParserVersions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ParserVersions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ParserVersions = from.ParserVersions
	}
	if !from.ParserVersions.IsNull() && !from.ParserVersions.IsUnknown() {
		if toParserVersions, ok := to.GetParserVersions(ctx); ok {
			if fromParserVersions, ok := from.GetParserVersions(ctx); ok {
				for i := range toParserVersions {
					if i < len(fromParserVersions) {
						toParserVersions[i].SyncFieldsDuringRead(ctx, fromParserVersions[i])
					}
				}
				to.SetParserVersions(ctx, toParserVersions)
			}
		}
	}
}

func (m ListParserVersionsResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["parser_versions"] = attrs["parser_versions"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListParserVersionsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListParserVersionsResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"parser_versions": reflect.TypeFor[ParserVersion](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListParserVersionsResponse
// only implements ToObjectValue() and Type().
func (m ListParserVersionsResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"parser_versions": m.ParserVersions,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListParserVersionsResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"parser_versions": basetypes.ListType{
				ElemType: ParserVersion{}.Type(ctx),
			},
		},
	}
}

// GetParserVersions returns the value of the ParserVersions field in ListParserVersionsResponse as
// a slice of ParserVersion values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListParserVersionsResponse) GetParserVersions(ctx context.Context) ([]ParserVersion, bool) {
	if m.ParserVersions.IsNull() || m.ParserVersions.IsUnknown() {
		return nil, false
	}
	var v []ParserVersion
	d := m.ParserVersions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParserVersions sets the value of the ParserVersions field in ListParserVersionsResponse.
func (m *ListParserVersionsResponse) SetParserVersions(ctx context.Context, v []ParserVersion) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parser_versions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ParserVersions = types.ListValueMust(t, vs)
}

type ListParsersRequest struct {
	// Name of the parent UC catalog to list parsers from. Required: List is
	// scoped to a single catalog, mirroring the Unity Catalog tables/functions
	// APIs, which take catalog_name as a request field (bound to a query
	// parameter) rather than a catalog path segment.
	CatalogName types.String `tfsdk:"-"`
	// AIP-160 filter expression. Parsers are filterable by `parser_name`.
	Filter types.String `tfsdk:"-"`
	// Maximum number of results to return in one page. This is a best-effort
	// upper bound, not a guarantee: the server may return fewer items than
	// requested (even zero) while more results still exist. If unset or 0, the
	// server picks a default.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous `ListParsers` response, used to fetch the next
	// page of results. Send the other request fields unchanged when requesting
	// later pages; a token from a request with different fields is rejected.
	PageToken types.String `tfsdk:"-"`
	// Name of the parent UC schema. Optional: when set, results are narrowed to
	// this schema; when omitted, parsers across all schemas in `catalog_name`
	// are returned.
	SchemaName types.String `tfsdk:"-"`
}

func (to *ListParsersRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListParsersRequest) {
}

func (to *ListParsersRequest) SyncFieldsDuringRead(ctx context.Context, from ListParsersRequest) {
}

func (m ListParsersRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()
	attrs["catalog_name"] = attrs["catalog_name"].SetRequired()
	attrs["schema_name"] = attrs["schema_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListParsersRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListParsersRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListParsersRequest
// only implements ToObjectValue() and Type().
func (m ListParsersRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog_name": m.CatalogName,
			"filter":       m.Filter,
			"page_size":    m.PageSize,
			"page_token":   m.PageToken,
			"schema_name":  m.SchemaName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListParsersRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog_name": types.StringType,
			"filter":       types.StringType,
			"page_size":    types.Int64Type,
			"page_token":   types.StringType,
			"schema_name":  types.StringType,
		},
	}
}

// A page of parsers, without their specs.
type ListParsersResponse struct {
	// Opaque token for fetching the next page; pass it as `page_token` on the
	// next call. It is empty only when there are no more results. Page size is
	// best-effort, so a short or even empty page does not mean the end; keep
	// paging until this token is empty, which is the only reliable
	// end-of-results signal.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// Summary rows: the container fields only, without the spec. Read a spec
	// with `GetParserVersion`.
	Parsers types.List `tfsdk:"parsers"`
}

func (to *ListParsersResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListParsersResponse) {
	if !from.Parsers.IsNull() && !from.Parsers.IsUnknown() && to.Parsers.IsNull() && len(from.Parsers.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Parsers, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Parsers = from.Parsers
	}
	if !from.Parsers.IsNull() && !from.Parsers.IsUnknown() {
		if toParsers, ok := to.GetParsers(ctx); ok {
			if fromParsers, ok := from.GetParsers(ctx); ok {
				// Recursively sync the fields of each Parsers element by position.
				for i := range toParsers {
					if i < len(fromParsers) {
						toParsers[i].SyncFieldsDuringCreateOrUpdate(ctx, fromParsers[i])
					}
				}
				to.SetParsers(ctx, toParsers)
			}
		}
	}
}

func (to *ListParsersResponse) SyncFieldsDuringRead(ctx context.Context, from ListParsersResponse) {
	if !from.Parsers.IsNull() && !from.Parsers.IsUnknown() && to.Parsers.IsNull() && len(from.Parsers.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Parsers, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Parsers = from.Parsers
	}
	if !from.Parsers.IsNull() && !from.Parsers.IsUnknown() {
		if toParsers, ok := to.GetParsers(ctx); ok {
			if fromParsers, ok := from.GetParsers(ctx); ok {
				for i := range toParsers {
					if i < len(fromParsers) {
						toParsers[i].SyncFieldsDuringRead(ctx, fromParsers[i])
					}
				}
				to.SetParsers(ctx, toParsers)
			}
		}
	}
}

func (m ListParsersResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["parsers"] = attrs["parsers"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListParsersResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListParsersResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"parsers": reflect.TypeFor[Parser](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListParsersResponse
// only implements ToObjectValue() and Type().
func (m ListParsersResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"parsers":         m.Parsers,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListParsersResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"parsers": basetypes.ListType{
				ElemType: Parser{}.Type(ctx),
			},
		},
	}
}

// GetParsers returns the value of the Parsers field in ListParsersResponse as
// a slice of Parser values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListParsersResponse) GetParsers(ctx context.Context) ([]Parser, bool) {
	if m.Parsers.IsNull() || m.Parsers.IsUnknown() {
		return nil, false
	}
	var v []Parser
	d := m.Parsers.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParsers sets the value of the Parsers field in ListParsersResponse.
func (m *ListParsersResponse) SetParsers(ctx context.Context, v []Parser) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parsers"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Parsers = types.ListValueMust(t, vs)
}

type ListRulesRequest struct {
	// Name of the Unity Catalog catalog to list rules from. Required.
	CatalogName types.String `tfsdk:"-"`
	// Filter expression that restricts the results, such as `rule_name =
	// "my_rule"` to return only the rule with that name. The name is matched
	// against the current UC name, which reads report in `effective_rule_name`.
	Filter types.String `tfsdk:"-"`
	// Maximum number of rules to return. The server may return fewer. If unset
	// or 0, the server picks a default page size.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous `ListRules` response, used to fetch the next
	// page of results.
	PageToken types.String `tfsdk:"-"`
	// Name of a Unity Catalog schema in `catalog_name`. If set, only rules in
	// this schema are returned. If unset, rules in all schemas of the catalog
	// are returned.
	SchemaName types.String `tfsdk:"-"`
	// How much of each rule to return. Defaults to `RULE_VIEW_FULL`.
	// `RULE_VIEW_BASIC` returns only each rule's identity and Unity Catalog
	// location.
	View types.String `tfsdk:"-"`
}

func (to *ListRulesRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListRulesRequest) {
}

func (to *ListRulesRequest) SyncFieldsDuringRead(ctx context.Context, from ListRulesRequest) {
}

func (m ListRulesRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()
	attrs["catalog_name"] = attrs["catalog_name"].SetRequired()
	attrs["schema_name"] = attrs["schema_name"].SetOptional()
	attrs["view"] = attrs["view"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListRulesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListRulesRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListRulesRequest
// only implements ToObjectValue() and Type().
func (m ListRulesRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog_name": m.CatalogName,
			"filter":       m.Filter,
			"page_size":    m.PageSize,
			"page_token":   m.PageToken,
			"schema_name":  m.SchemaName,
			"view":         m.View,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListRulesRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog_name": types.StringType,
			"filter":       types.StringType,
			"page_size":    types.Int64Type,
			"page_token":   types.StringType,
			"schema_name":  types.StringType,
			"view":         types.StringType,
		},
	}
}

type ListRulesResponse struct {
	// Token to pass as `page_token` in a subsequent `ListRules` call to fetch
	// the next page, or empty when there are no more results.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// The rules in this page of results.
	Rules types.List `tfsdk:"rules"`
}

func (to *ListRulesResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListRulesResponse) {
	if !from.Rules.IsNull() && !from.Rules.IsUnknown() && to.Rules.IsNull() && len(from.Rules.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Rules, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Rules = from.Rules
	}
	if !from.Rules.IsNull() && !from.Rules.IsUnknown() {
		if toRules, ok := to.GetRules(ctx); ok {
			if fromRules, ok := from.GetRules(ctx); ok {
				// Recursively sync the fields of each Rules element by position.
				for i := range toRules {
					if i < len(fromRules) {
						toRules[i].SyncFieldsDuringCreateOrUpdate(ctx, fromRules[i])
					}
				}
				to.SetRules(ctx, toRules)
			}
		}
	}
}

func (to *ListRulesResponse) SyncFieldsDuringRead(ctx context.Context, from ListRulesResponse) {
	if !from.Rules.IsNull() && !from.Rules.IsUnknown() && to.Rules.IsNull() && len(from.Rules.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Rules, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Rules = from.Rules
	}
	if !from.Rules.IsNull() && !from.Rules.IsUnknown() {
		if toRules, ok := to.GetRules(ctx); ok {
			if fromRules, ok := from.GetRules(ctx); ok {
				for i := range toRules {
					if i < len(fromRules) {
						toRules[i].SyncFieldsDuringRead(ctx, fromRules[i])
					}
				}
				to.SetRules(ctx, toRules)
			}
		}
	}
}

func (m ListRulesResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["rules"] = attrs["rules"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListRulesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListRulesResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"rules": reflect.TypeFor[Rule](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListRulesResponse
// only implements ToObjectValue() and Type().
func (m ListRulesResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"rules":           m.Rules,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListRulesResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"rules": basetypes.ListType{
				ElemType: Rule{}.Type(ctx),
			},
		},
	}
}

// GetRules returns the value of the Rules field in ListRulesResponse as
// a slice of Rule values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListRulesResponse) GetRules(ctx context.Context) ([]Rule, bool) {
	if m.Rules.IsNull() || m.Rules.IsUnknown() {
		return nil, false
	}
	var v []Rule
	d := m.Rules.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRules sets the value of the Rules field in ListRulesResponse.
func (m *ListRulesResponse) SetRules(ctx context.Context, v []Rule) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["rules"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Rules = types.ListValueMust(t, vs)
}

// A customer-authored, versioned contract describing the fields of an ingested
// log source.
//
// The parser is a container: it carries the identity and a pointer to the
// newest version. Specs live on the immutable `ParserVersion` children, so one
// parser can be attached to many data sources and each attachment pins a
// version.
type Parser struct {
	// Name of the parent UC catalog, set on create. Reads return the value as
	// supplied; the current UC catalog name is reported in
	// `effective_catalog_name`.
	CatalogName types.String `tfsdk:"catalog_name"`
	// When the parser was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// The principal that created this parser. Each version records its own
	// `created_by`.
	CreatedBy types.Object `tfsdk:"created_by"`
	// Description of version 1. Accepted only by `CreateParser`; read a
	// version's description with `GetParserVersion`.
	Description types.String `tfsdk:"description"`
	// The current name of the parser's UC catalog. Tracks UC renames; when the
	// current name cannot be looked up, the name as of the parser's last write.
	EffectiveCatalogName types.String `tfsdk:"effective_catalog_name"`
	// The current name of the parser's UC schema. Tracks UC renames; when the
	// current name cannot be looked up, the name as of the parser's last write.
	EffectiveSchemaName types.String `tfsdk:"effective_schema_name"`
	// Newest version of this parser. Read its spec by passing this to
	// `GetParserVersion`, or by using the `latest` alias. Absent when every
	// version has been deleted.
	LatestVersion types.Int64 `tfsdk:"latest_version"`
	// Resource name. Format: `parsers/{parser_id}`, where the leaf is the
	// immutable server-assigned UUID. Create-time placement names are stored
	// separately and do not affect the resource name.
	Name types.String `tfsdk:"name"`
	// The principal that owns this parser. Server-set from the authenticated
	// creator, never supplied by the client. Beta reads by UUID perform no
	// authorization. Owner-gated write RPCs are outside this API's current
	// implementation scope.
	Owner types.Object `tfsdk:"owner"`
	// The parser's server-assigned UUID. It is not currently a UC securable ID,
	// is immutable for the life of the resource, is the leaf of `name`, and is
	// returned by CreateParser.
	ParserId types.String `tfsdk:"parser_id"`
	// Client-supplied parser name, stored as supplied and fixed at create time.
	// Must be a valid UC identifier. A custom parser is not currently a UC
	// securable and this field has no rename path.
	ParserName types.String `tfsdk:"parser_name"`
	// Name of the parent UC schema, set on create. Reads return the value as
	// supplied; the current UC schema name is reported in
	// `effective_schema_name`.
	SchemaName types.String `tfsdk:"schema_name"`
	// Spec of version 1, as a YAML document. Accepted only by `CreateParser`;
	// read a version's spec with `GetParserVersion`.
	Spec types.String `tfsdk:"spec"`
}

func (to *Parser) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Parser) {
	if !from.CreatedBy.IsNull() && !from.CreatedBy.IsUnknown() {
		if toCreatedBy, ok := to.GetCreatedBy(ctx); ok {
			if fromCreatedBy, ok := from.GetCreatedBy(ctx); ok {
				// Recursively sync the fields of CreatedBy
				toCreatedBy.SyncFieldsDuringCreateOrUpdate(ctx, fromCreatedBy)
				to.SetCreatedBy(ctx, toCreatedBy)
			}
		}
	}
	if !from.Description.IsUnknown() && !from.Description.IsNull() {
		// Description is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Description = from.Description
	}
	if !from.Owner.IsNull() && !from.Owner.IsUnknown() {
		if toOwner, ok := to.GetOwner(ctx); ok {
			if fromOwner, ok := from.GetOwner(ctx); ok {
				// Recursively sync the fields of Owner
				toOwner.SyncFieldsDuringCreateOrUpdate(ctx, fromOwner)
				to.SetOwner(ctx, toOwner)
			}
		}
	}
	if !from.Spec.IsUnknown() && !from.Spec.IsNull() {
		// Spec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Spec = from.Spec
	}
}

func (to *Parser) SyncFieldsDuringRead(ctx context.Context, from Parser) {
	if !from.CreatedBy.IsNull() && !from.CreatedBy.IsUnknown() {
		if toCreatedBy, ok := to.GetCreatedBy(ctx); ok {
			if fromCreatedBy, ok := from.GetCreatedBy(ctx); ok {
				toCreatedBy.SyncFieldsDuringRead(ctx, fromCreatedBy)
				to.SetCreatedBy(ctx, toCreatedBy)
			}
		}
	}
	if !from.Description.IsUnknown() && !from.Description.IsNull() {
		// Description is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Description = from.Description
	}
	if !from.Owner.IsNull() && !from.Owner.IsUnknown() {
		if toOwner, ok := to.GetOwner(ctx); ok {
			if fromOwner, ok := from.GetOwner(ctx); ok {
				toOwner.SyncFieldsDuringRead(ctx, fromOwner)
				to.SetOwner(ctx, toOwner)
			}
		}
	}
	if !from.Spec.IsUnknown() && !from.Spec.IsNull() {
		// Spec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Spec = from.Spec
	}
}

func (m Parser) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalog_name"] = attrs["catalog_name"].SetRequired()
	attrs["catalog_name"] = attrs["catalog_name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["created_by"] = attrs["created_by"].SetComputed()
	attrs["description"] = attrs["description"].SetOptional()
	attrs["description"] = attrs["description"].SetComputed()
	attrs["description"] = attrs["description"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["description"] = attrs["description"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["effective_catalog_name"] = attrs["effective_catalog_name"].SetComputed()
	attrs["effective_schema_name"] = attrs["effective_schema_name"].SetComputed()
	attrs["latest_version"] = attrs["latest_version"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["owner"] = attrs["owner"].SetComputed()
	attrs["parser_id"] = attrs["parser_id"].SetComputed()
	attrs["parser_name"] = attrs["parser_name"].SetRequired()
	attrs["parser_name"] = attrs["parser_name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["schema_name"] = attrs["schema_name"].SetRequired()
	attrs["schema_name"] = attrs["schema_name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["spec"] = attrs["spec"].SetRequired()
	attrs["spec"] = attrs["spec"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Parser.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Parser) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"created_by": reflect.TypeFor[Principal](),
		"owner":      reflect.TypeFor[Principal](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Parser
// only implements ToObjectValue() and Type().
func (m Parser) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog_name":           m.CatalogName,
			"create_time":            m.CreateTime,
			"created_by":             m.CreatedBy,
			"description":            m.Description,
			"effective_catalog_name": m.EffectiveCatalogName,
			"effective_schema_name":  m.EffectiveSchemaName,
			"latest_version":         m.LatestVersion,
			"name":                   m.Name,
			"owner":                  m.Owner,
			"parser_id":              m.ParserId,
			"parser_name":            m.ParserName,
			"schema_name":            m.SchemaName,
			"spec":                   m.Spec,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Parser) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog_name":           types.StringType,
			"create_time":            timetypes.RFC3339{}.Type(ctx),
			"created_by":             Principal{}.Type(ctx),
			"description":            types.StringType,
			"effective_catalog_name": types.StringType,
			"effective_schema_name":  types.StringType,
			"latest_version":         types.Int64Type,
			"name":                   types.StringType,
			"owner":                  Principal{}.Type(ctx),
			"parser_id":              types.StringType,
			"parser_name":            types.StringType,
			"schema_name":            types.StringType,
			"spec":                   types.StringType,
		},
	}
}

// GetCreatedBy returns the value of the CreatedBy field in Parser as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *Parser) GetCreatedBy(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.CreatedBy.IsNull() || m.CreatedBy.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.CreatedBy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCreatedBy sets the value of the CreatedBy field in Parser.
func (m *Parser) SetCreatedBy(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.CreatedBy = vs
}

// GetOwner returns the value of the Owner field in Parser as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *Parser) GetOwner(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.Owner.IsNull() || m.Owner.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.Owner.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOwner sets the value of the Owner field in Parser.
func (m *Parser) SetOwner(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.Owner = vs
}

// Reference to a parser that the datasource uses. Each parser defines the
// schema of the parsed table that it writes.
type ParserRef struct {
	// The table this parser's data is written to: `target_table` when supplied,
	// otherwise the table derived from the datasource's catalog and schema and
	// the parser name. Fixed once resolved, so a later parser rename does not
	// move it. Populated on get, create, and update responses with the resolved
	// table.
	EffectiveTargetTable types.Object `tfsdk:"effective_target_table"`
	// Identifier of the parser. Stable across renames, unlike a parser name.
	Id types.String `tfsdk:"id"`
	// Table that this parser's data is written to. The table must be in the
	// datasource's catalog and schema. If unset, the table name is derived from
	// the parser name. Reads return the value as supplied; the table the data
	// is written to is reported in `effective_target_table`.
	TargetTable types.Object `tfsdk:"target_table"`
	// Version of the parser to use, given as an explicit version number.
	Version types.String `tfsdk:"version"`
}

func (to *ParserRef) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ParserRef) {
	if !from.EffectiveTargetTable.IsNull() && !from.EffectiveTargetTable.IsUnknown() {
		if toEffectiveTargetTable, ok := to.GetEffectiveTargetTable(ctx); ok {
			if fromEffectiveTargetTable, ok := from.GetEffectiveTargetTable(ctx); ok {
				// Recursively sync the fields of EffectiveTargetTable
				toEffectiveTargetTable.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveTargetTable)
				to.SetEffectiveTargetTable(ctx, toEffectiveTargetTable)
			}
		}
	}
	if !from.TargetTable.IsNull() && !from.TargetTable.IsUnknown() {
		if toTargetTable, ok := to.GetTargetTable(ctx); ok {
			if fromTargetTable, ok := from.GetTargetTable(ctx); ok {
				// Recursively sync the fields of TargetTable
				toTargetTable.SyncFieldsDuringCreateOrUpdate(ctx, fromTargetTable)
				to.SetTargetTable(ctx, toTargetTable)
			}
		}
	}
}

func (to *ParserRef) SyncFieldsDuringRead(ctx context.Context, from ParserRef) {
	if !from.EffectiveTargetTable.IsNull() && !from.EffectiveTargetTable.IsUnknown() {
		if toEffectiveTargetTable, ok := to.GetEffectiveTargetTable(ctx); ok {
			if fromEffectiveTargetTable, ok := from.GetEffectiveTargetTable(ctx); ok {
				toEffectiveTargetTable.SyncFieldsDuringRead(ctx, fromEffectiveTargetTable)
				to.SetEffectiveTargetTable(ctx, toEffectiveTargetTable)
			}
		}
	}
	if !from.TargetTable.IsNull() && !from.TargetTable.IsUnknown() {
		if toTargetTable, ok := to.GetTargetTable(ctx); ok {
			if fromTargetTable, ok := from.GetTargetTable(ctx); ok {
				toTargetTable.SyncFieldsDuringRead(ctx, fromTargetTable)
				to.SetTargetTable(ctx, toTargetTable)
			}
		}
	}
}

func (m ParserRef) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["effective_target_table"] = attrs["effective_target_table"].SetComputed()
	attrs["id"] = attrs["id"].SetRequired()
	attrs["target_table"] = attrs["target_table"].SetOptional()
	attrs["version"] = attrs["version"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ParserRef.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ParserRef) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"effective_target_table": reflect.TypeFor[TableName](),
		"target_table":           reflect.TypeFor[TableName](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ParserRef
// only implements ToObjectValue() and Type().
func (m ParserRef) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"effective_target_table": m.EffectiveTargetTable,
			"id":                     m.Id,
			"target_table":           m.TargetTable,
			"version":                m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ParserRef) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"effective_target_table": TableName{}.Type(ctx),
			"id":                     types.StringType,
			"target_table":           TableName{}.Type(ctx),
			"version":                types.StringType,
		},
	}
}

// GetEffectiveTargetTable returns the value of the EffectiveTargetTable field in ParserRef as
// a TableName value.
// If the field is unknown or null, the boolean return value is false.
func (m *ParserRef) GetEffectiveTargetTable(ctx context.Context) (TableName, bool) {
	var e TableName
	if m.EffectiveTargetTable.IsNull() || m.EffectiveTargetTable.IsUnknown() {
		return e, false
	}
	var v TableName
	d := m.EffectiveTargetTable.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveTargetTable sets the value of the EffectiveTargetTable field in ParserRef.
func (m *ParserRef) SetEffectiveTargetTable(ctx context.Context, v TableName) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveTargetTable = vs
}

// GetTargetTable returns the value of the TargetTable field in ParserRef as
// a TableName value.
// If the field is unknown or null, the boolean return value is false.
func (m *ParserRef) GetTargetTable(ctx context.Context) (TableName, bool) {
	var e TableName
	if m.TargetTable.IsNull() || m.TargetTable.IsUnknown() {
		return e, false
	}
	var v TableName
	d := m.TargetTable.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTargetTable sets the value of the TargetTable field in ParserRef.
func (m *ParserRef) SetTargetTable(ctx context.Context, v TableName) {
	vs := v.ToObjectValue(ctx)
	m.TargetTable = vs
}

// A key/value tag on a built-in parser, e.g. `key = "cloud_provider"`, `value =
// "aws"`. Key/value pairs match the tag shape used across Databricks (MLflow,
// model-serving endpoints, clusters) rather than a bare string list.
type ParserTag struct {
	// The tag key, e.g. `cloud_provider`. Required: a keyless tag cannot be
	// filtered on and is meaningless.
	Key types.String `tfsdk:"key"`
	// The tag value, e.g. `aws`.
	Value types.String `tfsdk:"value"`
}

func (to *ParserTag) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ParserTag) {
}

func (to *ParserTag) SyncFieldsDuringRead(ctx context.Context, from ParserTag) {
}

func (m ParserTag) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["key"] = attrs["key"].SetRequired()
	attrs["value"] = attrs["value"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ParserTag.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ParserTag) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ParserTag
// only implements ToObjectValue() and Type().
func (m ParserTag) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"key":   m.Key,
			"value": m.Value,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ParserTag) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"key":   types.StringType,
			"value": types.StringType,
		},
	}
}

// One immutable version of a parser, carrying the spec.
//
// Immutable: an edit creates a new version rather than mutating an existing
// one, so a data source that pins a version is never affected. Version numbers
// are never reused, including after a delete.
type ParserVersion struct {
	// When this version was appended.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// The principal that appended this version.
	CreatedBy types.Object `tfsdk:"created_by"`
	// Free-form description of this version, set when the version is created.
	Description types.String `tfsdk:"description"`
	// Resource name. Format: `parsers/{parser_id}/versions/{version}`.
	Name types.String `tfsdk:"name"`
	// The parent parser's name, copied from the container on read. Denormalized
	// so a caller that needs identity alongside the spec reads the version
	// alone rather than the container as well. Populated by `GetParserVersion`;
	// List omits it, as List omits `spec`.
	ParserName types.String `tfsdk:"parser_name"`
	// The field definitions for this log source, as a YAML document. Validated
	// on write, so an invalid spec is never stored.
	Spec types.String `tfsdk:"spec"`
	// Version number, assigned by the server when the version is appended.
	Version types.Int64 `tfsdk:"version"`
}

func (to *ParserVersion) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ParserVersion) {
	if !from.CreatedBy.IsNull() && !from.CreatedBy.IsUnknown() {
		if toCreatedBy, ok := to.GetCreatedBy(ctx); ok {
			if fromCreatedBy, ok := from.GetCreatedBy(ctx); ok {
				// Recursively sync the fields of CreatedBy
				toCreatedBy.SyncFieldsDuringCreateOrUpdate(ctx, fromCreatedBy)
				to.SetCreatedBy(ctx, toCreatedBy)
			}
		}
	}
}

func (to *ParserVersion) SyncFieldsDuringRead(ctx context.Context, from ParserVersion) {
	if !from.CreatedBy.IsNull() && !from.CreatedBy.IsUnknown() {
		if toCreatedBy, ok := to.GetCreatedBy(ctx); ok {
			if fromCreatedBy, ok := from.GetCreatedBy(ctx); ok {
				toCreatedBy.SyncFieldsDuringRead(ctx, fromCreatedBy)
				to.SetCreatedBy(ctx, toCreatedBy)
			}
		}
	}
}

func (m ParserVersion) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["created_by"] = attrs["created_by"].SetComputed()
	attrs["description"] = attrs["description"].SetOptional()
	attrs["description"] = attrs["description"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetOptional()
	attrs["parser_name"] = attrs["parser_name"].SetComputed()
	attrs["spec"] = attrs["spec"].SetRequired()
	attrs["spec"] = attrs["spec"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["version"] = attrs["version"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ParserVersion.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ParserVersion) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"created_by": reflect.TypeFor[Principal](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ParserVersion
// only implements ToObjectValue() and Type().
func (m ParserVersion) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time": m.CreateTime,
			"created_by":  m.CreatedBy,
			"description": m.Description,
			"name":        m.Name,
			"parser_name": m.ParserName,
			"spec":        m.Spec,
			"version":     m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ParserVersion) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"created_by":  Principal{}.Type(ctx),
			"description": types.StringType,
			"name":        types.StringType,
			"parser_name": types.StringType,
			"spec":        types.StringType,
			"version":     types.Int64Type,
		},
	}
}

// GetCreatedBy returns the value of the CreatedBy field in ParserVersion as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *ParserVersion) GetCreatedBy(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.CreatedBy.IsNull() || m.CreatedBy.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.CreatedBy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCreatedBy sets the value of the CreatedBy field in ParserVersion.
func (m *ParserVersion) SetCreatedBy(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.CreatedBy = vs
}

// A principal — user or service-principal — used as the value type for
// `created_by` / `updated_by` / `assignee` etc. across v2 resources.
type Principal struct {
	// Display name (user or SP name).
	DisplayName types.String `tfsdk:"display_name"`
	// Email (regular users only).
	Email types.String `tfsdk:"email"`
	// User / service-principal ID.
	Id types.String `tfsdk:"id"`
	// Whether this principal is a regular user, service principal, or system
	// principal.
	PrincipalType types.String `tfsdk:"principal_type"`
}

func (to *Principal) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Principal) {
}

func (to *Principal) SyncFieldsDuringRead(ctx context.Context, from Principal) {
}

func (m Principal) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["display_name"] = attrs["display_name"].SetOptional()
	attrs["email"] = attrs["email"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["principal_type"] = attrs["principal_type"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Principal.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Principal) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Principal
// only implements ToObjectValue() and Type().
func (m Principal) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"display_name":   m.DisplayName,
			"email":          m.Email,
			"id":             m.Id,
			"principal_type": m.PrincipalType,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Principal) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"display_name":   types.StringType,
			"email":          types.StringType,
			"id":             types.StringType,
			"principal_type": types.StringType,
		},
	}
}

// Read-only runtime status of one job or pipeline backing a resource.
//
// Shared across resources: a Rule's job or pipeline, a Datasource's ingestion
// job, health-check job or ingestion pipeline, and a data model's pipeline and
// the job that runs it.
//
// Two orthogonal axes are modeled separately: `lifecycle_state` (is it
// configured / does it still exist) and `run_state` (what the most recent or
// in-flight run did).
//
// Every field that holds a `ResourceStatus` is OUTPUT_ONLY at its use site
// (Datasource, Rule and data model statuses), so the inner fields don't repeat
// the annotation.
type ResourceStatus struct {
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// ID of the Databricks Job behind this status. When `pipeline_id` is also
	// set, this is the Job that starts the pipeline.
	JobId types.String `tfsdk:"job_id"`
	// When the most recent run completed. Pairs with `run_state = SUCCEEDED`.
	LastCompleteTime timetypes.RFC3339 `tfsdk:"last_complete_time"`
	// Most recent error message or inactive event recovery capture diagnostic,
	// if any. A capture diagnostic does not change the job or pipeline's
	// `run_state`.
	LastErrorMessage types.String `tfsdk:"last_error_message"`
	// When the most recent run started. Pairs with `run_state = RUNNING`.
	LastStartTime timetypes.RFC3339 `tfsdk:"last_start_time"`

	LastStatusChangeTime timetypes.RFC3339 `tfsdk:"last_status_change_time"`
	// Scheduling lifecycle of the resource's underlying job/pipeline: whether
	// it is unscheduled, scheduled, stopped, or deleted. Distinct from
	// `run_state`, which reports the outcome of the most recent run.
	LifecycleState types.String `tfsdk:"lifecycle_state"`
	// ID of the pipeline behind this status. Unset when only a Job backs it.
	PipelineId types.String `tfsdk:"pipeline_id"`

	RunState types.String `tfsdk:"run_state"`
}

func (to *ResourceStatus) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ResourceStatus) {
}

func (to *ResourceStatus) SyncFieldsDuringRead(ctx context.Context, from ResourceStatus) {
}

func (m ResourceStatus) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["job_id"] = attrs["job_id"].SetComputed()
	attrs["last_complete_time"] = attrs["last_complete_time"].SetComputed()
	attrs["last_error_message"] = attrs["last_error_message"].SetComputed()
	attrs["last_start_time"] = attrs["last_start_time"].SetComputed()
	attrs["last_status_change_time"] = attrs["last_status_change_time"].SetComputed()
	attrs["lifecycle_state"] = attrs["lifecycle_state"].SetComputed()
	attrs["pipeline_id"] = attrs["pipeline_id"].SetComputed()
	attrs["run_state"] = attrs["run_state"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ResourceStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ResourceStatus) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ResourceStatus
// only implements ToObjectValue() and Type().
func (m ResourceStatus) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time":             m.CreateTime,
			"job_id":                  m.JobId,
			"last_complete_time":      m.LastCompleteTime,
			"last_error_message":      m.LastErrorMessage,
			"last_start_time":         m.LastStartTime,
			"last_status_change_time": m.LastStatusChangeTime,
			"lifecycle_state":         m.LifecycleState,
			"pipeline_id":             m.PipelineId,
			"run_state":               m.RunState,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ResourceStatus) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time":             timetypes.RFC3339{}.Type(ctx),
			"job_id":                  types.StringType,
			"last_complete_time":      timetypes.RFC3339{}.Type(ctx),
			"last_error_message":      types.StringType,
			"last_start_time":         timetypes.RFC3339{}.Type(ctx),
			"last_status_change_time": timetypes.RFC3339{}.Type(ctx),
			"lifecycle_state":         types.StringType,
			"pipeline_id":             types.StringType,
			"run_state":               types.StringType,
		},
	}
}

// A Lakewatch detection rule: a query that evaluates ingested data and
// generates a signal for each match. Each rule is a securable in a Unity
// Catalog schema.
type Rule struct {
	// Free-form client-managed key/value annotations.
	Annotations types.Map `tfsdk:"annotations"`
	// Scheduled detection (also known as batch detection) input.
	Batch types.Object `tfsdk:"batch"`
	// Name of the Unity Catalog catalog that contains the rule. Required.
	// Cannot be changed after creation. Reads return the value as supplied; the
	// catalog's current name is reported in `effective_catalog_name`.
	CatalogName types.String `tfsdk:"catalog_name"`
	// Free-form rule category.
	Category types.String `tfsdk:"category"`
	// ID of the workspace whose compute runs this rule's jobs and owns its
	// associated resources, such as the SQL warehouse a scheduled detection
	// runs on. Server-assigned; a rule's warehouse can only be changed from
	// this workspace.
	ComputeWorkspaceId types.String `tfsdk:"compute_workspace_id"`
	// Immutable UUIDv4 identifying the authored content resource installed as
	// this rule.
	ContentResourceId types.String `tfsdk:"content_resource_id"`
	// Time the rule was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Principal that created the rule.
	CreatedBy types.Object `tfsdk:"created_by"`
	// Signal deduplication mode.
	Deduplication types.String `tfsdk:"deduplication"`
	// Time window for deduplication, such as `1h`, `24h`, `7d`, or `automatic`.
	DeduplicationTimeWindow types.String `tfsdk:"deduplication_time_window"`
	// Free-form description.
	Description types.String `tfsdk:"description"`
	// Current name of the Unity Catalog catalog that contains the rule.
	// Reflects catalog renames, which do not change `catalog_name`. Unset until
	// resolved.
	EffectiveCatalogName types.String `tfsdk:"effective_catalog_name"`
	// Current UC leaf name of the rule (server-owned). Tracks UC renames so
	// callers can observe the live name without having to update the
	// client-owned `rule_name`; unset until resolved.
	EffectiveRuleName types.String `tfsdk:"effective_rule_name"`
	// The identity this rule's job runs as: the resolved `run_as_principal`, or
	// the requester's identity when it was omitted on create or cleared on
	// update. The value is a user email or service-principal application ID,
	// falling back to the numeric principal ID if that identity can no longer
	// be resolved. Populated on single-rule reads (get/create/update); list
	// responses omit it.
	EffectiveRunAsPrincipal types.String `tfsdk:"effective_run_as_principal"`
	// Current name of the Unity Catalog schema that contains the rule. Reflects
	// schema renames, which do not change `schema_name`. Unset until resolved.
	EffectiveSchemaName types.String `tfsdk:"effective_schema_name"`
	// Opaque entity tag for optimistic concurrency. Content-version ETags
	// change on user edits and remain stable across runtime status updates.
	Etag types.String `tfsdk:"etag"`
	// Signal quality for this rule.
	Fidelity types.String `tfsdk:"fidelity"`
	// Up to 64 MITRE ATT&CK mappings, producing at most 192 flattened alert
	// tags.
	Mitre types.List `tfsdk:"mitre"`
	// Resource name, in the form `rules/{rule_id}`. Assigned by the server on
	// create; required on update.
	Name types.String `tfsdk:"name"`
	// Long-form description of what this rule detects.
	Objective types.String `tfsdk:"objective"`
	// Reference to the content pack this rule was originally installed from.
	OriginalContentPack types.Object `tfsdk:"original_content_pack"`
	// What to record in each signal.
	Output types.Object `tfsdk:"output"`
	// Unity Catalog owner of the rule. Assigned by the server. Populated by
	// `GetRule`.
	Owner types.Object `tfsdk:"owner"`
	// Ordered reference URLs carried from the authored rule metadata. A maximum
	// of three references of up to 512 characters each is supported. Requests
	// exceeding these limits are rejected.
	References types.List `tfsdk:"references"`
	// Unity Catalog securable UUID of the rule, and the last segment of `name`.
	// Never changes, including when the rule's catalog or schema is renamed.
	RuleId types.String `tfsdk:"rule_id"`
	// Name of the rule within its Unity Catalog schema. Required on create; can
	// be updated within the same catalog and schema. Get synchronizes this
	// field with the current Unity Catalog name, also reported in
	// `effective_rule_name`.
	RuleName types.String `tfsdk:"rule_name"`
	// The principal whose identity this rule's job runs as, given as a user
	// email or service-principal application ID. When supplied on
	// create/update, Lakewatch resolves the principal, records it on the rule,
	// and creates the delegation to run as that principal — the requester
	// must be authorized to delegate to it, or the request is rejected. When
	// omitted on create, the requester's own identity is used. An update whose
	// mask does not include `run_as_principal` keeps the current identity, and
	// the requester must still be authorized to delegate to it; an editor who
	// is not must supply a run_as_principal they can delegate to (for example,
	// their own identity), or clear it, either of which reassigns the rule. An
	// update that only enables or disables the rule (changes `schedule.enabled`
	// and nothing else) does not require delegate permission and keeps the
	// current identity. Enabling the rule still requires the current identity
	// to have the access the rule needs to run, or the request is rejected. An
	// update whose mask includes `run_as_principal` but supplies no value
	// clears it: the rule then runs as the requester, exactly as when it is
	// omitted on create. Reads return the value as supplied; the identity the
	// rule runs as is reported in `effective_run_as_principal`.
	RunAsPrincipal types.String `tfsdk:"run_as_principal"`
	// Long-form operational guidance carried from the authored rule metadata.
	// Supports up to 4096 characters. Requests exceeding this limit are
	// rejected. Supports Markdown; analysts and the investigation agent follow
	// it when triaging this rule's alerts.
	Runbook types.String `tfsdk:"runbook"`
	// When the rule executes. Required for scheduled rules. A streaming rule
	// accepts only `enabled`, and an omitted schedule means enabled.
	Schedule types.Object `tfsdk:"schedule"`
	// Name of the Unity Catalog schema that contains the rule. Required. Cannot
	// be changed after creation. Reads return the value as supplied; the
	// schema's current name is reported in `effective_schema_name`.
	SchemaName types.String `tfsdk:"schema_name"`
	// Free-form severity label, such as `Informational`, `Medium`, `High`, or
	// `Critical`.
	Severity types.String `tfsdk:"severity"`
	// Read-only lifecycle status.
	Status types.Object `tfsdk:"status"`
	// Native streaming rule input: one source table filtered by one stateless
	// row predicate. Permanent field number; must not be renumbered.
	Streaming types.Object `tfsdk:"streaming"`
	// If set, this rule's signals do not open new alerts until the given time.
	SuppressUntilTime timetypes.RFC3339 `tfsdk:"suppress_until_time"`
	// Time-range configuration for scheduled detections. If unset, the
	// execution time range is extended by a fixed `15m` lookback.
	Timerange types.Object `tfsdk:"timerange"`
	// Time the rule was last updated.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
	// Principal that last updated the rule.
	UpdatedBy types.Object `tfsdk:"updated_by"`
	// Monotonic version, bumped on each update. Informational; use `etag` for
	// optimistic concurrency.
	Version types.Int64 `tfsdk:"version"`
}

func (to *Rule) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Rule) {
	if !from.Annotations.IsNull() && !from.Annotations.IsUnknown() && to.Annotations.IsNull() && len(from.Annotations.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Annotations, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Annotations = from.Annotations
	}
	if !from.Batch.IsNull() && !from.Batch.IsUnknown() {
		if toBatch, ok := to.GetBatch(ctx); ok {
			if fromBatch, ok := from.GetBatch(ctx); ok {
				// Recursively sync the fields of Batch
				toBatch.SyncFieldsDuringCreateOrUpdate(ctx, fromBatch)
				to.SetBatch(ctx, toBatch)
			}
		}
	}
	if !from.CreatedBy.IsNull() && !from.CreatedBy.IsUnknown() {
		if toCreatedBy, ok := to.GetCreatedBy(ctx); ok {
			if fromCreatedBy, ok := from.GetCreatedBy(ctx); ok {
				// Recursively sync the fields of CreatedBy
				toCreatedBy.SyncFieldsDuringCreateOrUpdate(ctx, fromCreatedBy)
				to.SetCreatedBy(ctx, toCreatedBy)
			}
		}
	}
	if !from.Mitre.IsNull() && !from.Mitre.IsUnknown() && to.Mitre.IsNull() && len(from.Mitre.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Mitre, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Mitre = from.Mitre
	}
	if !from.Mitre.IsNull() && !from.Mitre.IsUnknown() {
		if toMitre, ok := to.GetMitre(ctx); ok {
			if fromMitre, ok := from.GetMitre(ctx); ok {
				// Recursively sync the fields of each Mitre element by position.
				for i := range toMitre {
					if i < len(fromMitre) {
						toMitre[i].SyncFieldsDuringCreateOrUpdate(ctx, fromMitre[i])
					}
				}
				to.SetMitre(ctx, toMitre)
			}
		}
	}
	if !from.OriginalContentPack.IsNull() && !from.OriginalContentPack.IsUnknown() {
		if toOriginalContentPack, ok := to.GetOriginalContentPack(ctx); ok {
			if fromOriginalContentPack, ok := from.GetOriginalContentPack(ctx); ok {
				// Recursively sync the fields of OriginalContentPack
				toOriginalContentPack.SyncFieldsDuringCreateOrUpdate(ctx, fromOriginalContentPack)
				to.SetOriginalContentPack(ctx, toOriginalContentPack)
			}
		}
	}
	if !from.Output.IsNull() && !from.Output.IsUnknown() {
		if toOutput, ok := to.GetOutput(ctx); ok {
			if fromOutput, ok := from.GetOutput(ctx); ok {
				// Recursively sync the fields of Output
				toOutput.SyncFieldsDuringCreateOrUpdate(ctx, fromOutput)
				to.SetOutput(ctx, toOutput)
			}
		}
	}
	if !from.Owner.IsNull() && !from.Owner.IsUnknown() {
		if toOwner, ok := to.GetOwner(ctx); ok {
			if fromOwner, ok := from.GetOwner(ctx); ok {
				// Recursively sync the fields of Owner
				toOwner.SyncFieldsDuringCreateOrUpdate(ctx, fromOwner)
				to.SetOwner(ctx, toOwner)
			}
		}
	}
	if !from.References.IsNull() && !from.References.IsUnknown() && to.References.IsNull() && len(from.References.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for References, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.References = from.References
	}
	if !from.Schedule.IsNull() && !from.Schedule.IsUnknown() {
		if toSchedule, ok := to.GetSchedule(ctx); ok {
			if fromSchedule, ok := from.GetSchedule(ctx); ok {
				// Recursively sync the fields of Schedule
				toSchedule.SyncFieldsDuringCreateOrUpdate(ctx, fromSchedule)
				to.SetSchedule(ctx, toSchedule)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
	if !from.Streaming.IsNull() && !from.Streaming.IsUnknown() {
		if toStreaming, ok := to.GetStreaming(ctx); ok {
			if fromStreaming, ok := from.GetStreaming(ctx); ok {
				// Recursively sync the fields of Streaming
				toStreaming.SyncFieldsDuringCreateOrUpdate(ctx, fromStreaming)
				to.SetStreaming(ctx, toStreaming)
			}
		}
	}
	if !from.Timerange.IsNull() && !from.Timerange.IsUnknown() {
		if toTimerange, ok := to.GetTimerange(ctx); ok {
			if fromTimerange, ok := from.GetTimerange(ctx); ok {
				// Recursively sync the fields of Timerange
				toTimerange.SyncFieldsDuringCreateOrUpdate(ctx, fromTimerange)
				to.SetTimerange(ctx, toTimerange)
			}
		}
	}
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				// Recursively sync the fields of UpdatedBy
				toUpdatedBy.SyncFieldsDuringCreateOrUpdate(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
}

func (to *Rule) SyncFieldsDuringRead(ctx context.Context, from Rule) {
	if !from.Annotations.IsNull() && !from.Annotations.IsUnknown() && to.Annotations.IsNull() && len(from.Annotations.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Annotations, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Annotations = from.Annotations
	}
	if !from.Batch.IsNull() && !from.Batch.IsUnknown() {
		if toBatch, ok := to.GetBatch(ctx); ok {
			if fromBatch, ok := from.GetBatch(ctx); ok {
				toBatch.SyncFieldsDuringRead(ctx, fromBatch)
				to.SetBatch(ctx, toBatch)
			}
		}
	}
	if !from.CreatedBy.IsNull() && !from.CreatedBy.IsUnknown() {
		if toCreatedBy, ok := to.GetCreatedBy(ctx); ok {
			if fromCreatedBy, ok := from.GetCreatedBy(ctx); ok {
				toCreatedBy.SyncFieldsDuringRead(ctx, fromCreatedBy)
				to.SetCreatedBy(ctx, toCreatedBy)
			}
		}
	}
	if !from.Mitre.IsNull() && !from.Mitre.IsUnknown() && to.Mitre.IsNull() && len(from.Mitre.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Mitre, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Mitre = from.Mitre
	}
	if !from.Mitre.IsNull() && !from.Mitre.IsUnknown() {
		if toMitre, ok := to.GetMitre(ctx); ok {
			if fromMitre, ok := from.GetMitre(ctx); ok {
				for i := range toMitre {
					if i < len(fromMitre) {
						toMitre[i].SyncFieldsDuringRead(ctx, fromMitre[i])
					}
				}
				to.SetMitre(ctx, toMitre)
			}
		}
	}
	if !from.OriginalContentPack.IsNull() && !from.OriginalContentPack.IsUnknown() {
		if toOriginalContentPack, ok := to.GetOriginalContentPack(ctx); ok {
			if fromOriginalContentPack, ok := from.GetOriginalContentPack(ctx); ok {
				toOriginalContentPack.SyncFieldsDuringRead(ctx, fromOriginalContentPack)
				to.SetOriginalContentPack(ctx, toOriginalContentPack)
			}
		}
	}
	if !from.Output.IsNull() && !from.Output.IsUnknown() {
		if toOutput, ok := to.GetOutput(ctx); ok {
			if fromOutput, ok := from.GetOutput(ctx); ok {
				toOutput.SyncFieldsDuringRead(ctx, fromOutput)
				to.SetOutput(ctx, toOutput)
			}
		}
	}
	if !from.Owner.IsNull() && !from.Owner.IsUnknown() {
		if toOwner, ok := to.GetOwner(ctx); ok {
			if fromOwner, ok := from.GetOwner(ctx); ok {
				toOwner.SyncFieldsDuringRead(ctx, fromOwner)
				to.SetOwner(ctx, toOwner)
			}
		}
	}
	if !from.References.IsNull() && !from.References.IsUnknown() && to.References.IsNull() && len(from.References.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for References, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.References = from.References
	}
	if !from.Schedule.IsNull() && !from.Schedule.IsUnknown() {
		if toSchedule, ok := to.GetSchedule(ctx); ok {
			if fromSchedule, ok := from.GetSchedule(ctx); ok {
				toSchedule.SyncFieldsDuringRead(ctx, fromSchedule)
				to.SetSchedule(ctx, toSchedule)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
	if !from.Streaming.IsNull() && !from.Streaming.IsUnknown() {
		if toStreaming, ok := to.GetStreaming(ctx); ok {
			if fromStreaming, ok := from.GetStreaming(ctx); ok {
				toStreaming.SyncFieldsDuringRead(ctx, fromStreaming)
				to.SetStreaming(ctx, toStreaming)
			}
		}
	}
	if !from.Timerange.IsNull() && !from.Timerange.IsUnknown() {
		if toTimerange, ok := to.GetTimerange(ctx); ok {
			if fromTimerange, ok := from.GetTimerange(ctx); ok {
				toTimerange.SyncFieldsDuringRead(ctx, fromTimerange)
				to.SetTimerange(ctx, toTimerange)
			}
		}
	}
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				toUpdatedBy.SyncFieldsDuringRead(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
}

func (m Rule) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["annotations"] = attrs["annotations"].SetOptional()
	attrs["batch"] = attrs["batch"].SetOptional()
	attrs["catalog_name"] = attrs["catalog_name"].SetRequired()
	attrs["catalog_name"] = attrs["catalog_name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["category"] = attrs["category"].SetOptional()
	attrs["compute_workspace_id"] = attrs["compute_workspace_id"].SetComputed()
	attrs["content_resource_id"] = attrs["content_resource_id"].SetOptional()
	attrs["content_resource_id"] = attrs["content_resource_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["created_by"] = attrs["created_by"].SetComputed()
	attrs["deduplication"] = attrs["deduplication"].SetOptional()
	attrs["deduplication_time_window"] = attrs["deduplication_time_window"].SetOptional()
	attrs["description"] = attrs["description"].SetOptional()
	attrs["effective_catalog_name"] = attrs["effective_catalog_name"].SetComputed()
	attrs["effective_rule_name"] = attrs["effective_rule_name"].SetComputed()
	attrs["effective_run_as_principal"] = attrs["effective_run_as_principal"].SetComputed()
	attrs["effective_schema_name"] = attrs["effective_schema_name"].SetComputed()
	attrs["etag"] = attrs["etag"].SetComputed()
	attrs["fidelity"] = attrs["fidelity"].SetRequired()
	attrs["mitre"] = attrs["mitre"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["objective"] = attrs["objective"].SetOptional()
	attrs["original_content_pack"] = attrs["original_content_pack"].SetComputed()
	attrs["output"] = attrs["output"].SetRequired()
	attrs["owner"] = attrs["owner"].SetComputed()
	attrs["references"] = attrs["references"].SetOptional()
	attrs["rule_id"] = attrs["rule_id"].SetComputed()
	attrs["rule_name"] = attrs["rule_name"].SetRequired()
	attrs["run_as_principal"] = attrs["run_as_principal"].SetOptional()
	attrs["runbook"] = attrs["runbook"].SetOptional()
	attrs["schedule"] = attrs["schedule"].SetOptional()
	attrs["schema_name"] = attrs["schema_name"].SetRequired()
	attrs["schema_name"] = attrs["schema_name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["severity"] = attrs["severity"].SetRequired()
	attrs["status"] = attrs["status"].SetComputed()
	attrs["streaming"] = attrs["streaming"].SetOptional()
	attrs["suppress_until_time"] = attrs["suppress_until_time"].SetOptional()
	attrs["timerange"] = attrs["timerange"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()
	attrs["version"] = attrs["version"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Rule.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Rule) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"annotations":           reflect.TypeFor[types.String](),
		"batch":                 reflect.TypeFor[RuleInputBatch](),
		"created_by":            reflect.TypeFor[Principal](),
		"mitre":                 reflect.TypeFor[RuleMitreMapping](),
		"original_content_pack": reflect.TypeFor[ContentPackReference](),
		"output":                reflect.TypeFor[RuleOutput](),
		"owner":                 reflect.TypeFor[Principal](),
		"references":            reflect.TypeFor[types.String](),
		"schedule":              reflect.TypeFor[RuleSchedule](),
		"status":                reflect.TypeFor[ResourceStatus](),
		"streaming":             reflect.TypeFor[RuleInputStreaming](),
		"timerange":             reflect.TypeFor[RuleTimeRange](),
		"updated_by":            reflect.TypeFor[Principal](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Rule
// only implements ToObjectValue() and Type().
func (m Rule) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"annotations":                m.Annotations,
			"batch":                      m.Batch,
			"catalog_name":               m.CatalogName,
			"category":                   m.Category,
			"compute_workspace_id":       m.ComputeWorkspaceId,
			"content_resource_id":        m.ContentResourceId,
			"create_time":                m.CreateTime,
			"created_by":                 m.CreatedBy,
			"deduplication":              m.Deduplication,
			"deduplication_time_window":  m.DeduplicationTimeWindow,
			"description":                m.Description,
			"effective_catalog_name":     m.EffectiveCatalogName,
			"effective_rule_name":        m.EffectiveRuleName,
			"effective_run_as_principal": m.EffectiveRunAsPrincipal,
			"effective_schema_name":      m.EffectiveSchemaName,
			"etag":                       m.Etag,
			"fidelity":                   m.Fidelity,
			"mitre":                      m.Mitre,
			"name":                       m.Name,
			"objective":                  m.Objective,
			"original_content_pack":      m.OriginalContentPack,
			"output":                     m.Output,
			"owner":                      m.Owner,
			"references":                 m.References,
			"rule_id":                    m.RuleId,
			"rule_name":                  m.RuleName,
			"run_as_principal":           m.RunAsPrincipal,
			"runbook":                    m.Runbook,
			"schedule":                   m.Schedule,
			"schema_name":                m.SchemaName,
			"severity":                   m.Severity,
			"status":                     m.Status,
			"streaming":                  m.Streaming,
			"suppress_until_time":        m.SuppressUntilTime,
			"timerange":                  m.Timerange,
			"update_time":                m.UpdateTime,
			"updated_by":                 m.UpdatedBy,
			"version":                    m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Rule) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"annotations": basetypes.MapType{
				ElemType: types.StringType,
			},
			"batch":                      RuleInputBatch{}.Type(ctx),
			"catalog_name":               types.StringType,
			"category":                   types.StringType,
			"compute_workspace_id":       types.StringType,
			"content_resource_id":        types.StringType,
			"create_time":                timetypes.RFC3339{}.Type(ctx),
			"created_by":                 Principal{}.Type(ctx),
			"deduplication":              types.StringType,
			"deduplication_time_window":  types.StringType,
			"description":                types.StringType,
			"effective_catalog_name":     types.StringType,
			"effective_rule_name":        types.StringType,
			"effective_run_as_principal": types.StringType,
			"effective_schema_name":      types.StringType,
			"etag":                       types.StringType,
			"fidelity":                   types.StringType,
			"mitre": basetypes.ListType{
				ElemType: RuleMitreMapping{}.Type(ctx),
			},
			"name":                  types.StringType,
			"objective":             types.StringType,
			"original_content_pack": ContentPackReference{}.Type(ctx),
			"output":                RuleOutput{}.Type(ctx),
			"owner":                 Principal{}.Type(ctx),
			"references": basetypes.ListType{
				ElemType: types.StringType,
			},
			"rule_id":             types.StringType,
			"rule_name":           types.StringType,
			"run_as_principal":    types.StringType,
			"runbook":             types.StringType,
			"schedule":            RuleSchedule{}.Type(ctx),
			"schema_name":         types.StringType,
			"severity":            types.StringType,
			"status":              ResourceStatus{}.Type(ctx),
			"streaming":           RuleInputStreaming{}.Type(ctx),
			"suppress_until_time": timetypes.RFC3339{}.Type(ctx),
			"timerange":           RuleTimeRange{}.Type(ctx),
			"update_time":         timetypes.RFC3339{}.Type(ctx),
			"updated_by":          Principal{}.Type(ctx),
			"version":             types.Int64Type,
		},
	}
}

// GetAnnotations returns the value of the Annotations field in Rule as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetAnnotations(ctx context.Context) (map[string]types.String, bool) {
	if m.Annotations.IsNull() || m.Annotations.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Annotations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAnnotations sets the value of the Annotations field in Rule.
func (m *Rule) SetAnnotations(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["annotations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Annotations = types.MapValueMust(t, vs)
}

// GetBatch returns the value of the Batch field in Rule as
// a RuleInputBatch value.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetBatch(ctx context.Context) (RuleInputBatch, bool) {
	var e RuleInputBatch
	if m.Batch.IsNull() || m.Batch.IsUnknown() {
		return e, false
	}
	var v RuleInputBatch
	d := m.Batch.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBatch sets the value of the Batch field in Rule.
func (m *Rule) SetBatch(ctx context.Context, v RuleInputBatch) {
	vs := v.ToObjectValue(ctx)
	m.Batch = vs
}

// GetCreatedBy returns the value of the CreatedBy field in Rule as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetCreatedBy(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.CreatedBy.IsNull() || m.CreatedBy.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.CreatedBy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCreatedBy sets the value of the CreatedBy field in Rule.
func (m *Rule) SetCreatedBy(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.CreatedBy = vs
}

// GetMitre returns the value of the Mitre field in Rule as
// a slice of RuleMitreMapping values.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetMitre(ctx context.Context) ([]RuleMitreMapping, bool) {
	if m.Mitre.IsNull() || m.Mitre.IsUnknown() {
		return nil, false
	}
	var v []RuleMitreMapping
	d := m.Mitre.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMitre sets the value of the Mitre field in Rule.
func (m *Rule) SetMitre(ctx context.Context, v []RuleMitreMapping) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["mitre"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Mitre = types.ListValueMust(t, vs)
}

// GetOriginalContentPack returns the value of the OriginalContentPack field in Rule as
// a ContentPackReference value.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetOriginalContentPack(ctx context.Context) (ContentPackReference, bool) {
	var e ContentPackReference
	if m.OriginalContentPack.IsNull() || m.OriginalContentPack.IsUnknown() {
		return e, false
	}
	var v ContentPackReference
	d := m.OriginalContentPack.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOriginalContentPack sets the value of the OriginalContentPack field in Rule.
func (m *Rule) SetOriginalContentPack(ctx context.Context, v ContentPackReference) {
	vs := v.ToObjectValue(ctx)
	m.OriginalContentPack = vs
}

// GetOutput returns the value of the Output field in Rule as
// a RuleOutput value.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetOutput(ctx context.Context) (RuleOutput, bool) {
	var e RuleOutput
	if m.Output.IsNull() || m.Output.IsUnknown() {
		return e, false
	}
	var v RuleOutput
	d := m.Output.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOutput sets the value of the Output field in Rule.
func (m *Rule) SetOutput(ctx context.Context, v RuleOutput) {
	vs := v.ToObjectValue(ctx)
	m.Output = vs
}

// GetOwner returns the value of the Owner field in Rule as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetOwner(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.Owner.IsNull() || m.Owner.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.Owner.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOwner sets the value of the Owner field in Rule.
func (m *Rule) SetOwner(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.Owner = vs
}

// GetReferences returns the value of the References field in Rule as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetReferences(ctx context.Context) ([]types.String, bool) {
	if m.References.IsNull() || m.References.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.References.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetReferences sets the value of the References field in Rule.
func (m *Rule) SetReferences(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["references"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.References = types.ListValueMust(t, vs)
}

// GetSchedule returns the value of the Schedule field in Rule as
// a RuleSchedule value.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetSchedule(ctx context.Context) (RuleSchedule, bool) {
	var e RuleSchedule
	if m.Schedule.IsNull() || m.Schedule.IsUnknown() {
		return e, false
	}
	var v RuleSchedule
	d := m.Schedule.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSchedule sets the value of the Schedule field in Rule.
func (m *Rule) SetSchedule(ctx context.Context, v RuleSchedule) {
	vs := v.ToObjectValue(ctx)
	m.Schedule = vs
}

// GetStatus returns the value of the Status field in Rule as
// a ResourceStatus value.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetStatus(ctx context.Context) (ResourceStatus, bool) {
	var e ResourceStatus
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v ResourceStatus
	d := m.Status.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetStatus sets the value of the Status field in Rule.
func (m *Rule) SetStatus(ctx context.Context, v ResourceStatus) {
	vs := v.ToObjectValue(ctx)
	m.Status = vs
}

// GetStreaming returns the value of the Streaming field in Rule as
// a RuleInputStreaming value.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetStreaming(ctx context.Context) (RuleInputStreaming, bool) {
	var e RuleInputStreaming
	if m.Streaming.IsNull() || m.Streaming.IsUnknown() {
		return e, false
	}
	var v RuleInputStreaming
	d := m.Streaming.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetStreaming sets the value of the Streaming field in Rule.
func (m *Rule) SetStreaming(ctx context.Context, v RuleInputStreaming) {
	vs := v.ToObjectValue(ctx)
	m.Streaming = vs
}

// GetTimerange returns the value of the Timerange field in Rule as
// a RuleTimeRange value.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetTimerange(ctx context.Context) (RuleTimeRange, bool) {
	var e RuleTimeRange
	if m.Timerange.IsNull() || m.Timerange.IsUnknown() {
		return e, false
	}
	var v RuleTimeRange
	d := m.Timerange.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTimerange sets the value of the Timerange field in Rule.
func (m *Rule) SetTimerange(ctx context.Context, v RuleTimeRange) {
	vs := v.ToObjectValue(ctx)
	m.Timerange = vs
}

// GetUpdatedBy returns the value of the UpdatedBy field in Rule as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *Rule) GetUpdatedBy(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.UpdatedBy.IsNull() || m.UpdatedBy.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.UpdatedBy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetUpdatedBy sets the value of the UpdatedBy field in Rule.
func (m *Rule) SetUpdatedBy(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.UpdatedBy = vs
}

// Per-catalog rule-related config. Singleton. Name format:
// `catalogs/{catalog}/ruleConfig`.
type RuleConfig struct {
	// Schema name of the registered folder (in this catalog) that a new rule is
	// placed in when the request does not specify a schema. Must name a schema
	// registered as a folder. Omit to clear. Reads return the value as
	// supplied; the folder's current schema name is reported in
	// `effective_default_folder`.
	DefaultFolder types.String `tfsdk:"default_folder"`
	// Default schedule for rules that don't specify one.
	DefaultSchedule types.Object `tfsdk:"default_schedule"`
	// Default duration string for signal deduplication when a rule doesn't
	// override it — compact day/hour/minute/second components, e.g. `5d`,
	// `1h`. Reads return the value as supplied; there is no server default, so
	// it is unset until set. An empty value clears it.
	DefaultSignalCollationWindow types.String `tfsdk:"default_signal_collation_window"`
	// Available detection categories a rule can be tagged with. Reads return
	// the value as supplied. When empty, rules can be tagged with the default
	// categories: `Static Signature`, `Fuzzy Signature`, `Behavioral`,
	// `Statistical`, and `Learning (AI/ML)`. The categories in effect are
	// reported in `effective_detection_categories`.
	DetectionCategories types.List `tfsdk:"detection_categories"`
	// The current schema name of the `default_folder` folder. Tracks UC schema
	// renames. Unset when no default is configured, or when the folder's schema
	// no longer exists or is not visible to the caller.
	EffectiveDefaultFolder types.String `tfsdk:"effective_default_folder"`
	// The detection categories in effect: `detection_categories` when set,
	// otherwise the default categories.
	EffectiveDetectionCategories types.List `tfsdk:"effective_detection_categories"`
	// Opaque entity tag for optimistic concurrency. Returned on every read;
	// pass it back as the Update request's `etag` to make the update
	// conditional on the resource being unchanged.
	Etag types.String `tfsdk:"etag"`

	Name types.String `tfsdk:"name"`

	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`

	UpdatedBy types.Object `tfsdk:"updated_by"`
	// Monotonic version, bumped on each update. Informational; use `etag` for
	// optimistic concurrency.
	Version types.Int64 `tfsdk:"version"`
}

func (to *RuleConfig) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RuleConfig) {
	if !from.DefaultSchedule.IsNull() && !from.DefaultSchedule.IsUnknown() {
		if toDefaultSchedule, ok := to.GetDefaultSchedule(ctx); ok {
			if fromDefaultSchedule, ok := from.GetDefaultSchedule(ctx); ok {
				// Recursively sync the fields of DefaultSchedule
				toDefaultSchedule.SyncFieldsDuringCreateOrUpdate(ctx, fromDefaultSchedule)
				to.SetDefaultSchedule(ctx, toDefaultSchedule)
			}
		}
	}
	if !from.DetectionCategories.IsNull() && !from.DetectionCategories.IsUnknown() && to.DetectionCategories.IsNull() && len(from.DetectionCategories.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DetectionCategories, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DetectionCategories = from.DetectionCategories
	}
	if !from.EffectiveDetectionCategories.IsNull() && !from.EffectiveDetectionCategories.IsUnknown() && to.EffectiveDetectionCategories.IsNull() && len(from.EffectiveDetectionCategories.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for EffectiveDetectionCategories, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.EffectiveDetectionCategories = from.EffectiveDetectionCategories
	}
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				// Recursively sync the fields of UpdatedBy
				toUpdatedBy.SyncFieldsDuringCreateOrUpdate(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
}

func (to *RuleConfig) SyncFieldsDuringRead(ctx context.Context, from RuleConfig) {
	if !from.DefaultSchedule.IsNull() && !from.DefaultSchedule.IsUnknown() {
		if toDefaultSchedule, ok := to.GetDefaultSchedule(ctx); ok {
			if fromDefaultSchedule, ok := from.GetDefaultSchedule(ctx); ok {
				toDefaultSchedule.SyncFieldsDuringRead(ctx, fromDefaultSchedule)
				to.SetDefaultSchedule(ctx, toDefaultSchedule)
			}
		}
	}
	if !from.DetectionCategories.IsNull() && !from.DetectionCategories.IsUnknown() && to.DetectionCategories.IsNull() && len(from.DetectionCategories.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DetectionCategories, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DetectionCategories = from.DetectionCategories
	}
	if !from.EffectiveDetectionCategories.IsNull() && !from.EffectiveDetectionCategories.IsUnknown() && to.EffectiveDetectionCategories.IsNull() && len(from.EffectiveDetectionCategories.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for EffectiveDetectionCategories, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.EffectiveDetectionCategories = from.EffectiveDetectionCategories
	}
	if !from.UpdatedBy.IsNull() && !from.UpdatedBy.IsUnknown() {
		if toUpdatedBy, ok := to.GetUpdatedBy(ctx); ok {
			if fromUpdatedBy, ok := from.GetUpdatedBy(ctx); ok {
				toUpdatedBy.SyncFieldsDuringRead(ctx, fromUpdatedBy)
				to.SetUpdatedBy(ctx, toUpdatedBy)
			}
		}
	}
}

func (m RuleConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["default_folder"] = attrs["default_folder"].SetOptional()
	attrs["default_schedule"] = attrs["default_schedule"].SetOptional()
	attrs["default_signal_collation_window"] = attrs["default_signal_collation_window"].SetOptional()
	attrs["detection_categories"] = attrs["detection_categories"].SetOptional()
	attrs["effective_default_folder"] = attrs["effective_default_folder"].SetComputed()
	attrs["effective_detection_categories"] = attrs["effective_detection_categories"].SetComputed()
	attrs["etag"] = attrs["etag"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()
	attrs["version"] = attrs["version"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RuleConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RuleConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"default_schedule":               reflect.TypeFor[RuleSchedule](),
		"detection_categories":           reflect.TypeFor[types.String](),
		"effective_detection_categories": reflect.TypeFor[types.String](),
		"updated_by":                     reflect.TypeFor[Principal](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RuleConfig
// only implements ToObjectValue() and Type().
func (m RuleConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"default_folder":                  m.DefaultFolder,
			"default_schedule":                m.DefaultSchedule,
			"default_signal_collation_window": m.DefaultSignalCollationWindow,
			"detection_categories":            m.DetectionCategories,
			"effective_default_folder":        m.EffectiveDefaultFolder,
			"effective_detection_categories":  m.EffectiveDetectionCategories,
			"etag":                            m.Etag,
			"name":                            m.Name,
			"update_time":                     m.UpdateTime,
			"updated_by":                      m.UpdatedBy,
			"version":                         m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RuleConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"default_folder":                  types.StringType,
			"default_schedule":                RuleSchedule{}.Type(ctx),
			"default_signal_collation_window": types.StringType,
			"detection_categories": basetypes.ListType{
				ElemType: types.StringType,
			},
			"effective_default_folder": types.StringType,
			"effective_detection_categories": basetypes.ListType{
				ElemType: types.StringType,
			},
			"etag":        types.StringType,
			"name":        types.StringType,
			"update_time": timetypes.RFC3339{}.Type(ctx),
			"updated_by":  Principal{}.Type(ctx),
			"version":     types.Int64Type,
		},
	}
}

// GetDefaultSchedule returns the value of the DefaultSchedule field in RuleConfig as
// a RuleSchedule value.
// If the field is unknown or null, the boolean return value is false.
func (m *RuleConfig) GetDefaultSchedule(ctx context.Context) (RuleSchedule, bool) {
	var e RuleSchedule
	if m.DefaultSchedule.IsNull() || m.DefaultSchedule.IsUnknown() {
		return e, false
	}
	var v RuleSchedule
	d := m.DefaultSchedule.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDefaultSchedule sets the value of the DefaultSchedule field in RuleConfig.
func (m *RuleConfig) SetDefaultSchedule(ctx context.Context, v RuleSchedule) {
	vs := v.ToObjectValue(ctx)
	m.DefaultSchedule = vs
}

// GetDetectionCategories returns the value of the DetectionCategories field in RuleConfig as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RuleConfig) GetDetectionCategories(ctx context.Context) ([]types.String, bool) {
	if m.DetectionCategories.IsNull() || m.DetectionCategories.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.DetectionCategories.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDetectionCategories sets the value of the DetectionCategories field in RuleConfig.
func (m *RuleConfig) SetDetectionCategories(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["detection_categories"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DetectionCategories = types.ListValueMust(t, vs)
}

// GetEffectiveDetectionCategories returns the value of the EffectiveDetectionCategories field in RuleConfig as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RuleConfig) GetEffectiveDetectionCategories(ctx context.Context) ([]types.String, bool) {
	if m.EffectiveDetectionCategories.IsNull() || m.EffectiveDetectionCategories.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.EffectiveDetectionCategories.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveDetectionCategories sets the value of the EffectiveDetectionCategories field in RuleConfig.
func (m *RuleConfig) SetEffectiveDetectionCategories(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["effective_detection_categories"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.EffectiveDetectionCategories = types.ListValueMust(t, vs)
}

// GetUpdatedBy returns the value of the UpdatedBy field in RuleConfig as
// a Principal value.
// If the field is unknown or null, the boolean return value is false.
func (m *RuleConfig) GetUpdatedBy(ctx context.Context) (Principal, bool) {
	var e Principal
	if m.UpdatedBy.IsNull() || m.UpdatedBy.IsUnknown() {
		return e, false
	}
	var v Principal
	d := m.UpdatedBy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetUpdatedBy sets the value of the UpdatedBy field in RuleConfig.
func (m *RuleConfig) SetUpdatedBy(ctx context.Context, v Principal) {
	vs := v.ToObjectValue(ctx)
	m.UpdatedBy = vs
}

// Input for a scheduled detection (also known as batch detection).
type RuleInputBatch struct {
	// Custom-notebook user function. The output is used as input data for the
	// rule.
	Custom types.Object `tfsdk:"custom"`
	// SQL query evaluated as the rule input.
	Sql types.Object `tfsdk:"sql"`
	// SQL warehouse that runs this scheduled detection.
	WarehouseId types.String `tfsdk:"warehouse_id"`
}

func (to *RuleInputBatch) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RuleInputBatch) {
	if !from.Custom.IsNull() && !from.Custom.IsUnknown() {
		if toCustom, ok := to.GetCustom(ctx); ok {
			if fromCustom, ok := from.GetCustom(ctx); ok {
				// Recursively sync the fields of Custom
				toCustom.SyncFieldsDuringCreateOrUpdate(ctx, fromCustom)
				to.SetCustom(ctx, toCustom)
			}
		}
	}
	if !from.Sql.IsNull() && !from.Sql.IsUnknown() {
		if toSql, ok := to.GetSql(ctx); ok {
			if fromSql, ok := from.GetSql(ctx); ok {
				// Recursively sync the fields of Sql
				toSql.SyncFieldsDuringCreateOrUpdate(ctx, fromSql)
				to.SetSql(ctx, toSql)
			}
		}
	}
}

func (to *RuleInputBatch) SyncFieldsDuringRead(ctx context.Context, from RuleInputBatch) {
	if !from.Custom.IsNull() && !from.Custom.IsUnknown() {
		if toCustom, ok := to.GetCustom(ctx); ok {
			if fromCustom, ok := from.GetCustom(ctx); ok {
				toCustom.SyncFieldsDuringRead(ctx, fromCustom)
				to.SetCustom(ctx, toCustom)
			}
		}
	}
	if !from.Sql.IsNull() && !from.Sql.IsUnknown() {
		if toSql, ok := to.GetSql(ctx); ok {
			if fromSql, ok := from.GetSql(ctx); ok {
				toSql.SyncFieldsDuringRead(ctx, fromSql)
				to.SetSql(ctx, toSql)
			}
		}
	}
}

func (m RuleInputBatch) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["custom"] = attrs["custom"].SetOptional()
	attrs["sql"] = attrs["sql"].SetOptional()
	attrs["warehouse_id"] = attrs["warehouse_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RuleInputBatch.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RuleInputBatch) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"custom": reflect.TypeFor[RuleInputCustomNotebook](),
		"sql":    reflect.TypeFor[RuleInputBatchSql](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RuleInputBatch
// only implements ToObjectValue() and Type().
func (m RuleInputBatch) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"custom":       m.Custom,
			"sql":          m.Sql,
			"warehouse_id": m.WarehouseId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RuleInputBatch) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"custom":       RuleInputCustomNotebook{}.Type(ctx),
			"sql":          RuleInputBatchSql{}.Type(ctx),
			"warehouse_id": types.StringType,
		},
	}
}

// GetCustom returns the value of the Custom field in RuleInputBatch as
// a RuleInputCustomNotebook value.
// If the field is unknown or null, the boolean return value is false.
func (m *RuleInputBatch) GetCustom(ctx context.Context) (RuleInputCustomNotebook, bool) {
	var e RuleInputCustomNotebook
	if m.Custom.IsNull() || m.Custom.IsUnknown() {
		return e, false
	}
	var v RuleInputCustomNotebook
	d := m.Custom.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCustom sets the value of the Custom field in RuleInputBatch.
func (m *RuleInputBatch) SetCustom(ctx context.Context, v RuleInputCustomNotebook) {
	vs := v.ToObjectValue(ctx)
	m.Custom = vs
}

// GetSql returns the value of the Sql field in RuleInputBatch as
// a RuleInputBatchSql value.
// If the field is unknown or null, the boolean return value is false.
func (m *RuleInputBatch) GetSql(ctx context.Context) (RuleInputBatchSql, bool) {
	var e RuleInputBatchSql
	if m.Sql.IsNull() || m.Sql.IsUnknown() {
		return e, false
	}
	var v RuleInputBatchSql
	d := m.Sql.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSql sets the value of the Sql field in RuleInputBatch.
func (m *RuleInputBatch) SetSql(ctx context.Context, v RuleInputBatchSql) {
	vs := v.ToObjectValue(ctx)
	m.Sql = vs
}

// SQL query input for a scheduled detection.
type RuleInputBatchSql struct {
	// Default catalog used to resolve unqualified identifiers in `query`. If
	// unset, the rule's `catalog_name` is used.
	DefaultCatalogName types.String `tfsdk:"default_catalog_name"`
	// Default schema used to resolve unqualified identifiers in `query`. If
	// unset, the rule's `schema_name` is used.
	DefaultSchemaName types.String `tfsdk:"default_schema_name"`
	// SQL query evaluated as the rule input.
	Query types.String `tfsdk:"query"`
}

func (to *RuleInputBatchSql) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RuleInputBatchSql) {
}

func (to *RuleInputBatchSql) SyncFieldsDuringRead(ctx context.Context, from RuleInputBatchSql) {
}

func (m RuleInputBatchSql) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["default_catalog_name"] = attrs["default_catalog_name"].SetOptional()
	attrs["default_schema_name"] = attrs["default_schema_name"].SetOptional()
	attrs["query"] = attrs["query"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RuleInputBatchSql.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RuleInputBatchSql) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RuleInputBatchSql
// only implements ToObjectValue() and Type().
func (m RuleInputBatchSql) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"default_catalog_name": m.DefaultCatalogName,
			"default_schema_name":  m.DefaultSchemaName,
			"query":                m.Query,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RuleInputBatchSql) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"default_catalog_name": types.StringType,
			"default_schema_name":  types.StringType,
			"query":                types.StringType,
		},
	}
}

// Reference to a custom-user-function notebook for scheduled detection input.
type RuleInputCustomNotebook struct {
	// Fully-qualified notebook path, or a path relative to the configured base
	// notebook directory.
	Notebook types.String `tfsdk:"notebook"`
	// Optional arguments supplied when invoking the custom function.
	Options types.Map `tfsdk:"options"`
}

func (to *RuleInputCustomNotebook) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RuleInputCustomNotebook) {
	if !from.Options.IsNull() && !from.Options.IsUnknown() && to.Options.IsNull() && len(from.Options.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Options, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Options = from.Options
	}
}

func (to *RuleInputCustomNotebook) SyncFieldsDuringRead(ctx context.Context, from RuleInputCustomNotebook) {
	if !from.Options.IsNull() && !from.Options.IsUnknown() && to.Options.IsNull() && len(from.Options.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Options, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Options = from.Options
	}
}

func (m RuleInputCustomNotebook) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["notebook"] = attrs["notebook"].SetRequired()
	attrs["options"] = attrs["options"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RuleInputCustomNotebook.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RuleInputCustomNotebook) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"options": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RuleInputCustomNotebook
// only implements ToObjectValue() and Type().
func (m RuleInputCustomNotebook) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"notebook": m.Notebook,
			"options":  m.Options,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RuleInputCustomNotebook) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"notebook": types.StringType,
			"options": basetypes.MapType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetOptions returns the value of the Options field in RuleInputCustomNotebook as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RuleInputCustomNotebook) GetOptions(ctx context.Context) (map[string]types.String, bool) {
	if m.Options.IsNull() || m.Options.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Options.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOptions sets the value of the Options field in RuleInputCustomNotebook.
func (m *RuleInputCustomNotebook) SetOptions(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Options = types.MapValueMust(t, vs)
}

// Native V2 streaming input for a detection rule: one Delta table and one
// stateless row predicate. The complete source row is preserved as event
// context.
type RuleInputStreaming struct {
	// Row predicate that selects matching rows.
	Predicate types.Object `tfsdk:"predicate"`
	// Source table whose rows are evaluated.
	Source types.Object `tfsdk:"source"`
}

func (to *RuleInputStreaming) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RuleInputStreaming) {
	if !from.Predicate.IsNull() && !from.Predicate.IsUnknown() {
		if toPredicate, ok := to.GetPredicate(ctx); ok {
			if fromPredicate, ok := from.GetPredicate(ctx); ok {
				// Recursively sync the fields of Predicate
				toPredicate.SyncFieldsDuringCreateOrUpdate(ctx, fromPredicate)
				to.SetPredicate(ctx, toPredicate)
			}
		}
	}
	if !from.Source.IsNull() && !from.Source.IsUnknown() {
		if toSource, ok := to.GetSource(ctx); ok {
			if fromSource, ok := from.GetSource(ctx); ok {
				// Recursively sync the fields of Source
				toSource.SyncFieldsDuringCreateOrUpdate(ctx, fromSource)
				to.SetSource(ctx, toSource)
			}
		}
	}
}

func (to *RuleInputStreaming) SyncFieldsDuringRead(ctx context.Context, from RuleInputStreaming) {
	if !from.Predicate.IsNull() && !from.Predicate.IsUnknown() {
		if toPredicate, ok := to.GetPredicate(ctx); ok {
			if fromPredicate, ok := from.GetPredicate(ctx); ok {
				toPredicate.SyncFieldsDuringRead(ctx, fromPredicate)
				to.SetPredicate(ctx, toPredicate)
			}
		}
	}
	if !from.Source.IsNull() && !from.Source.IsUnknown() {
		if toSource, ok := to.GetSource(ctx); ok {
			if fromSource, ok := from.GetSource(ctx); ok {
				toSource.SyncFieldsDuringRead(ctx, fromSource)
				to.SetSource(ctx, toSource)
			}
		}
	}
}

func (m RuleInputStreaming) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["predicate"] = attrs["predicate"].SetRequired()
	attrs["source"] = attrs["source"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RuleInputStreaming.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RuleInputStreaming) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"predicate": reflect.TypeFor[StreamingPredicate](),
		"source":    reflect.TypeFor[StreamingSource](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RuleInputStreaming
// only implements ToObjectValue() and Type().
func (m RuleInputStreaming) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"predicate": m.Predicate,
			"source":    m.Source,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RuleInputStreaming) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"predicate": StreamingPredicate{}.Type(ctx),
			"source":    StreamingSource{}.Type(ctx),
		},
	}
}

// GetPredicate returns the value of the Predicate field in RuleInputStreaming as
// a StreamingPredicate value.
// If the field is unknown or null, the boolean return value is false.
func (m *RuleInputStreaming) GetPredicate(ctx context.Context) (StreamingPredicate, bool) {
	var e StreamingPredicate
	if m.Predicate.IsNull() || m.Predicate.IsUnknown() {
		return e, false
	}
	var v StreamingPredicate
	d := m.Predicate.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPredicate sets the value of the Predicate field in RuleInputStreaming.
func (m *RuleInputStreaming) SetPredicate(ctx context.Context, v StreamingPredicate) {
	vs := v.ToObjectValue(ctx)
	m.Predicate = vs
}

// GetSource returns the value of the Source field in RuleInputStreaming as
// a StreamingSource value.
// If the field is unknown or null, the boolean return value is false.
func (m *RuleInputStreaming) GetSource(ctx context.Context) (StreamingSource, bool) {
	var e StreamingSource
	if m.Source.IsNull() || m.Source.IsUnknown() {
		return e, false
	}
	var v StreamingSource
	d := m.Source.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSource sets the value of the Source field in RuleInputStreaming.
func (m *RuleInputStreaming) SetSource(ctx context.Context, v StreamingSource) {
	vs := v.ToObjectValue(ctx)
	m.Source = vs
}

// MITRE ATT&CK mapping for a detection rule.
type RuleMitreMapping struct {
	// Human-readable MITRE sub-technique name.
	SubTechnique types.String `tfsdk:"sub_technique"`
	// MITRE sub-technique ID, such as `T1078.001`.
	SubTechniqueId types.String `tfsdk:"sub_technique_id"`
	// Adversary objective during this attack, such as `Command and Control`.
	Tactic types.String `tfsdk:"tactic"`
	// Structured framework that organizes adversary behaviors, such as
	// `mitre-attack`.
	Taxonomy types.String `tfsdk:"taxonomy"`
	// Human-readable MITRE technique name.
	Technique types.String `tfsdk:"technique"`
	// MITRE technique ID, such as `T1078`.
	TechniqueId types.String `tfsdk:"technique_id"`
}

func (to *RuleMitreMapping) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RuleMitreMapping) {
}

func (to *RuleMitreMapping) SyncFieldsDuringRead(ctx context.Context, from RuleMitreMapping) {
}

func (m RuleMitreMapping) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["sub_technique"] = attrs["sub_technique"].SetOptional()
	attrs["sub_technique_id"] = attrs["sub_technique_id"].SetOptional()
	attrs["tactic"] = attrs["tactic"].SetOptional()
	attrs["taxonomy"] = attrs["taxonomy"].SetOptional()
	attrs["technique"] = attrs["technique"].SetOptional()
	attrs["technique_id"] = attrs["technique_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RuleMitreMapping.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RuleMitreMapping) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RuleMitreMapping
// only implements ToObjectValue() and Type().
func (m RuleMitreMapping) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"sub_technique":    m.SubTechnique,
			"sub_technique_id": m.SubTechniqueId,
			"tactic":           m.Tactic,
			"taxonomy":         m.Taxonomy,
			"technique":        m.Technique,
			"technique_id":     m.TechniqueId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RuleMitreMapping) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"sub_technique":    types.StringType,
			"sub_technique_id": types.StringType,
			"tactic":           types.StringType,
			"taxonomy":         types.StringType,
			"technique":        types.StringType,
			"technique_id":     types.StringType,
		},
	}
}

// What to record in each signal that this rule generates.
type RuleOutput struct {
	// Key/value context to record from the input row. Values may contain SQL
	// expressions in braces.
	Context types.Map `tfsdk:"context"`
	// If true, also record every column of the triggering input row. Custom
	// context wins on key collision.
	DefaultContext types.Bool `tfsdk:"default_context"`
	// Column in the rule output that holds the event timestamp.
	EventTimeColumn types.String `tfsdk:"event_time_column"`
	// Signal summary. May contain SQL expressions in braces that the server
	// substitutes from the input row.
	Summary types.String `tfsdk:"summary"`
}

func (to *RuleOutput) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RuleOutput) {
	if !from.Context.IsNull() && !from.Context.IsUnknown() && to.Context.IsNull() && len(from.Context.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Context, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Context = from.Context
	}
}

func (to *RuleOutput) SyncFieldsDuringRead(ctx context.Context, from RuleOutput) {
	if !from.Context.IsNull() && !from.Context.IsUnknown() && to.Context.IsNull() && len(from.Context.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Context, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Context = from.Context
	}
}

func (m RuleOutput) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["context"] = attrs["context"].SetOptional()
	attrs["default_context"] = attrs["default_context"].SetOptional()
	attrs["event_time_column"] = attrs["event_time_column"].SetOptional()
	attrs["summary"] = attrs["summary"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RuleOutput.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RuleOutput) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"context": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RuleOutput
// only implements ToObjectValue() and Type().
func (m RuleOutput) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"context":           m.Context,
			"default_context":   m.DefaultContext,
			"event_time_column": m.EventTimeColumn,
			"summary":           m.Summary,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RuleOutput) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"context": basetypes.MapType{
				ElemType: types.StringType,
			},
			"default_context":   types.BoolType,
			"event_time_column": types.StringType,
			"summary":           types.StringType,
		},
	}
}

// GetContext returns the value of the Context field in RuleOutput as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RuleOutput) GetContext(ctx context.Context) (map[string]types.String, bool) {
	if m.Context.IsNull() || m.Context.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Context.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetContext sets the value of the Context field in RuleOutput.
func (m *RuleOutput) SetContext(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["context"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Context = types.MapValueMust(t, vs)
}

// Defines when a detection rule executes.
//
// A scheduled detection sets exactly one of `at_least_every` or
// `cron_expression`. A streaming rule runs continuously and sets no timing; it
// accepts only `enabled`, and an omitted schedule means enabled. The server
// rejects any other combination. `enabled` is orthogonal to the timing.
type RuleSchedule struct {
	// Defines the minimum cadence as a duration string. It may contain
	// components for days, hours, minutes, and seconds (e.g. `5d`, `5d3h`,
	// `3d2h5m12s`, `12m16s`).
	AtLeastEvery types.String `tfsdk:"at_least_every"`
	// Defines the schedule using a Quartz cron expression.
	CronExpression types.String `tfsdk:"cron_expression"`
	// Deprecated: use the rule's top-level `enabled`. Whether the rule is
	// active; defaults to true. While both are accepted, the two always hold
	// the same value.
	Enabled types.Bool `tfsdk:"enabled"`
}

func (to *RuleSchedule) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RuleSchedule) {
}

func (to *RuleSchedule) SyncFieldsDuringRead(ctx context.Context, from RuleSchedule) {
}

func (m RuleSchedule) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["at_least_every"] = attrs["at_least_every"].SetOptional()
	attrs["cron_expression"] = attrs["cron_expression"].SetOptional()
	attrs["enabled"] = attrs["enabled"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RuleSchedule.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RuleSchedule) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RuleSchedule
// only implements ToObjectValue() and Type().
func (m RuleSchedule) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"at_least_every":  m.AtLeastEvery,
			"cron_expression": m.CronExpression,
			"enabled":         m.Enabled,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RuleSchedule) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"at_least_every":  types.StringType,
			"cron_expression": types.StringType,
			"enabled":         types.BoolType,
		},
	}
}

// Time-range configuration for a scheduled detection.
type RuleTimeRange struct {
	// Extends the start of the execution time range by a compact duration with
	// integer days, hours, minutes, and seconds in that order, such as `1h30m`
	// or `15m`. Zero duration disables extension. Unset or empty uses a fixed
	// `15m` at execution time. Only the start moves; the end is unchanged. Has
	// no effect on a detection query that does not use `IN_TIMERANGE`. Values
	// must fit signed 64-bit microseconds.
	ExtendLookback types.String `tfsdk:"extend_lookback"`
}

func (to *RuleTimeRange) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RuleTimeRange) {
}

func (to *RuleTimeRange) SyncFieldsDuringRead(ctx context.Context, from RuleTimeRange) {
}

func (m RuleTimeRange) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["extend_lookback"] = attrs["extend_lookback"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RuleTimeRange.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RuleTimeRange) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RuleTimeRange
// only implements ToObjectValue() and Type().
func (m RuleTimeRange) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"extend_lookback": m.ExtendLookback,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RuleTimeRange) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"extend_lookback": types.StringType,
		},
	}
}

// Defines when a recurring job executes.
//
// Exactly one of the timing modes (`at_least_every`, `cron_expression`,
// `continuous`, `file_arrival`) must be set; combining them or setting none is
// rejected by the server. `compute_group` and `enabled` are orthogonal to the
// timing.
type Schedule struct {
	// Duration string defining the minimum cadence. May contain components for
	// days, hours, minutes, seconds (e.g. `5d`, `5d3h`, `3d2h5m12s`, `12m16s`).
	AtLeastEvery types.String `tfsdk:"at_least_every"`
	// `dedicated`, `inherited`, `automatic`, or a custom group name. Reads
	// return the value as supplied. A rule whose schedule omits it runs on
	// `dedicated`.
	ComputeGroup types.String `tfsdk:"compute_group"`
	// Run continuously (sentinel — must be `true` when set in this branch).
	Continuous types.Bool `tfsdk:"continuous"`
	// Quartz cron expression.
	CronExpression types.String `tfsdk:"cron_expression"`
	// Whether the job is scheduled to run. Defaults to true.
	Enabled types.Bool `tfsdk:"enabled"`
	// Run when new files arrive at the datasource's location. Only Auto Loader
	// datasource schedules accept this timing. The source must be a Unity
	// Catalog volume or external location. The request is rejected when
	// Lakewatch finds file events unavailable on that external location. A
	// successful request doesn't prove that file events are delivered. It
	// cannot be combined with `autoloader.queue_url` or
	// `autoloader.aws_secret_scope`. If file events stop working later, the
	// Jobs file arrival trigger lists the folder to decide when to start a run,
	// and Lakewatch raises an alert on the datasource. Exceeding the folder's
	// listing limit fails the check, so no run starts until a check succeeds.
	// Auto Loader keeps discovering files as it did when the datasource was
	// saved, so a run that reads file events can fail until they work again.
	FileArrival types.Object `tfsdk:"file_arrival"`
}

func (to *Schedule) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Schedule) {
	if !from.FileArrival.IsNull() && !from.FileArrival.IsUnknown() {
		if toFileArrival, ok := to.GetFileArrival(ctx); ok {
			if fromFileArrival, ok := from.GetFileArrival(ctx); ok {
				// Recursively sync the fields of FileArrival
				toFileArrival.SyncFieldsDuringCreateOrUpdate(ctx, fromFileArrival)
				to.SetFileArrival(ctx, toFileArrival)
			}
		}
	}
}

func (to *Schedule) SyncFieldsDuringRead(ctx context.Context, from Schedule) {
	if !from.FileArrival.IsNull() && !from.FileArrival.IsUnknown() {
		if toFileArrival, ok := to.GetFileArrival(ctx); ok {
			if fromFileArrival, ok := from.GetFileArrival(ctx); ok {
				toFileArrival.SyncFieldsDuringRead(ctx, fromFileArrival)
				to.SetFileArrival(ctx, toFileArrival)
			}
		}
	}
}

func (m Schedule) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["at_least_every"] = attrs["at_least_every"].SetOptional()
	attrs["compute_group"] = attrs["compute_group"].SetOptional()
	attrs["continuous"] = attrs["continuous"].SetOptional()
	attrs["cron_expression"] = attrs["cron_expression"].SetOptional()
	attrs["enabled"] = attrs["enabled"].SetOptional()
	attrs["file_arrival"] = attrs["file_arrival"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Schedule.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Schedule) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file_arrival": reflect.TypeFor[FileArrivalSchedule](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Schedule
// only implements ToObjectValue() and Type().
func (m Schedule) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"at_least_every":  m.AtLeastEvery,
			"compute_group":   m.ComputeGroup,
			"continuous":      m.Continuous,
			"cron_expression": m.CronExpression,
			"enabled":         m.Enabled,
			"file_arrival":    m.FileArrival,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Schedule) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"at_least_every":  types.StringType,
			"compute_group":   types.StringType,
			"continuous":      types.BoolType,
			"cron_expression": types.StringType,
			"enabled":         types.BoolType,
			"file_arrival":    FileArrivalSchedule{}.Type(ctx),
		},
	}
}

// GetFileArrival returns the value of the FileArrival field in Schedule as
// a FileArrivalSchedule value.
// If the field is unknown or null, the boolean return value is false.
func (m *Schedule) GetFileArrival(ctx context.Context) (FileArrivalSchedule, bool) {
	var e FileArrivalSchedule
	if m.FileArrival.IsNull() || m.FileArrival.IsUnknown() {
		return e, false
	}
	var v FileArrivalSchedule
	d := m.FileArrival.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFileArrival sets the value of the FileArrival field in Schedule.
func (m *Schedule) SetFileArrival(ctx context.Context, v FileArrivalSchedule) {
	vs := v.ToObjectValue(ctx)
	m.FileArrival = vs
}

// ServiceNow destination. Alerts are delivered to the instance's Table API,
// authorized by an OAuth 2.0 client-credentials token minted from the
// registered application's client ID and secret.
type ServiceNowExportConfig struct {
	// OAuth client ID of the registered ServiceNow application. An identifier
	// rather than secret material — ServiceNow shows it on the application
	// record — so it is stored and read back verbatim.
	ClientId types.String `tfsdk:"client_id"`
	// Three-level Unity Catalog name (`catalog.schema.secret`) of the secret
	// holding the OAuth client secret. Only the name is stored; the secret is
	// read when an alert is exported, so rotating it takes effect without
	// editing this config.
	ClientSecretUcSecret types.String `tfsdk:"client_secret_uc_secret"`
	// ServiceNow instance ID — the host label only, not the full URL. For an
	// instance reachable at `https://acme.service-now.com`, this is `acme`.
	InstanceId types.String `tfsdk:"instance_id"`
}

func (to *ServiceNowExportConfig) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ServiceNowExportConfig) {
}

func (to *ServiceNowExportConfig) SyncFieldsDuringRead(ctx context.Context, from ServiceNowExportConfig) {
}

func (m ServiceNowExportConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["client_id"] = attrs["client_id"].SetRequired()
	attrs["client_secret_uc_secret"] = attrs["client_secret_uc_secret"].SetRequired()
	attrs["instance_id"] = attrs["instance_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ServiceNowExportConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ServiceNowExportConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ServiceNowExportConfig
// only implements ToObjectValue() and Type().
func (m ServiceNowExportConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"client_id":               m.ClientId,
			"client_secret_uc_secret": m.ClientSecretUcSecret,
			"instance_id":             m.InstanceId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ServiceNowExportConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"client_id":               types.StringType,
			"client_secret_uc_secret": types.StringType,
			"instance_id":             types.StringType,
		},
	}
}

// Stateless row predicate for a streaming detection rule.
type StreamingPredicate struct {
	// A SQL expression suitable for a WHERE clause, not a SELECT query.
	// Evaluated per input row; only stateless, row-local expressions are
	// accepted.
	Expression types.String `tfsdk:"expression"`
}

func (to *StreamingPredicate) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from StreamingPredicate) {
}

func (to *StreamingPredicate) SyncFieldsDuringRead(ctx context.Context, from StreamingPredicate) {
}

func (m StreamingPredicate) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["expression"] = attrs["expression"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in StreamingPredicate.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m StreamingPredicate) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StreamingPredicate
// only implements ToObjectValue() and Type().
func (m StreamingPredicate) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"expression": m.Expression,
		})
}

// Type implements basetypes.ObjectValuable.
func (m StreamingPredicate) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"expression": types.StringType,
		},
	}
}

// Source Delta table for a streaming detection rule.
type StreamingSource struct {
	// Fully-qualified Unity Catalog table in `catalog.schema.table` form.
	Table types.String `tfsdk:"table"`
}

func (to *StreamingSource) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from StreamingSource) {
}

func (to *StreamingSource) SyncFieldsDuringRead(ctx context.Context, from StreamingSource) {
}

func (m StreamingSource) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["table"] = attrs["table"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in StreamingSource.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m StreamingSource) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StreamingSource
// only implements ToObjectValue() and Type().
func (m StreamingSource) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"table": m.Table,
		})
}

// Type implements basetypes.ObjectValuable.
func (m StreamingSource) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"table": types.StringType,
		},
	}
}

// A fully-qualified Unity Catalog table reference by catalog / schema / table
// name.
type TableName struct {
	// Name of the parent Unity Catalog catalog.
	CatalogName types.String `tfsdk:"catalog_name"`
	// Name of the parent Unity Catalog schema.
	SchemaName types.String `tfsdk:"schema_name"`
	// Unity Catalog table name.
	TableName types.String `tfsdk:"table_name"`
}

func (to *TableName) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from TableName) {
}

func (to *TableName) SyncFieldsDuringRead(ctx context.Context, from TableName) {
}

func (m TableName) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalog_name"] = attrs["catalog_name"].SetOptional()
	attrs["schema_name"] = attrs["schema_name"].SetOptional()
	attrs["table_name"] = attrs["table_name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in TableName.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m TableName) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, TableName
// only implements ToObjectValue() and Type().
func (m TableName) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog_name": m.CatalogName,
			"schema_name":  m.SchemaName,
			"table_name":   m.TableName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m TableName) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog_name": types.StringType,
			"schema_name":  types.StringType,
			"table_name":   types.StringType,
		},
	}
}

// Tines destination. Alerts are delivered to a Tines webhook action, authorized
// by a secret sent in the `Authorization` header.
type TinesExportConfig struct {
	// Whether a later change to an already-exported alert is delivered too, as
	// a second `lakewatch.alert.updated` event to the same webhook action (a
	// close is such an update, carrying a terminal `alert_state`). Creation
	// export is unaffected either way.
	//
	// Opt-in, and unset means off: Tines is an event transport rather than a
	// system whose record is edited in place, so an update is an extra event
	// the receiving story has to correlate to the alert it already handled. A
	// destination configured before this event existed must not start receiving
	// more without its owner asking.
	ExportUpdates types.Bool `tfsdk:"export_updates"`
	// Three-level Unity Catalog name (`catalog.schema.secret`) of the secret
	// holding the Tines webhook secret. Only the name is stored; the secret is
	// read when an alert is exported, so rotating it takes effect without
	// editing this config. Required: without it the destination would be an
	// unauthenticated endpoint.
	WebhookSecretUcSecret types.String `tfsdk:"webhook_secret_uc_secret"`
	// Tines webhook action URL, typically of the form
	// `https://<tenant>.tines.com/webhook/<path>`. Any HTTPS host is accepted,
	// so that a Tines tenant on a custom domain works.
	//
	// The secret is sent as a header, so it must not be embedded in the URL: a
	// trailing secret path segment (`/webhook/<path>/<secret>`) and a `secret`
	// query parameter are both rejected. API-path-prefix URLs
	// (`/api/public/...`) are not supported.
	WebhookUri types.String `tfsdk:"webhook_uri"`
}

func (to *TinesExportConfig) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from TinesExportConfig) {
}

func (to *TinesExportConfig) SyncFieldsDuringRead(ctx context.Context, from TinesExportConfig) {
}

func (m TinesExportConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["export_updates"] = attrs["export_updates"].SetOptional()
	attrs["webhook_secret_uc_secret"] = attrs["webhook_secret_uc_secret"].SetRequired()
	attrs["webhook_uri"] = attrs["webhook_uri"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in TinesExportConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m TinesExportConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, TinesExportConfig
// only implements ToObjectValue() and Type().
func (m TinesExportConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"export_updates":           m.ExportUpdates,
			"webhook_secret_uc_secret": m.WebhookSecretUcSecret,
			"webhook_uri":              m.WebhookUri,
		})
}

// Type implements basetypes.ObjectValuable.
func (m TinesExportConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"export_updates":           types.BoolType,
			"webhook_secret_uc_secret": types.StringType,
			"webhook_uri":              types.StringType,
		},
	}
}

// Ingests data through a managed connector that uses a Unity Catalog
// connection. Mutually exclusive with `autoloader` and `existing_table`.
type UnityCatalogConnection struct {
	// Free-form key-value configuration for the managed ingestion pipeline.
	Configuration types.Map `tfsdk:"configuration"`
	// Name of the Unity Catalog connection to ingest through.
	ConnectionName types.String `tfsdk:"connection_name"`
	// Connector type of the connection, such as `SLACK_AUDIT_LOGS`. Resolved by
	// the server from `connection_name` through Unity Catalog; not accepted as
	// input.
	Connector types.String `tfsdk:"connector"`
	// The start time ingestion uses: the supplied `start_time`, or the creation
	// time when it was omitted. Always populated.
	EffectiveStartTime timetypes.RFC3339 `tfsdk:"effective_start_time"`
	// Whether to ingest retained history, supported by `box_audit_logs` and
	// `crowdstrike_event_stream`. New datasources default to false and start at
	// first ingestion; true backfills retained events. Existing datasources
	// without a stored choice keep the connector's default. Cannot be changed
	// after creation.
	IngestHistoricalData types.Bool `tfsdk:"ingest_historical_data"`
	// Earliest source event time to ingest. Leave unset to start at creation
	// time, with no history backfilled. Rejected if in the future, beyond the
	// connector's history window, or for a connector without start-time
	// support. Takes effect only at first start and cannot be changed. Reads
	// return the value as supplied; the start time ingestion uses is reported
	// in `effective_start_time`.
	StartTime timetypes.RFC3339 `tfsdk:"start_time"`
}

func (to *UnityCatalogConnection) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UnityCatalogConnection) {
	if !from.Configuration.IsNull() && !from.Configuration.IsUnknown() && to.Configuration.IsNull() && len(from.Configuration.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configuration, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configuration = from.Configuration
	}
}

func (to *UnityCatalogConnection) SyncFieldsDuringRead(ctx context.Context, from UnityCatalogConnection) {
	if !from.Configuration.IsNull() && !from.Configuration.IsUnknown() && to.Configuration.IsNull() && len(from.Configuration.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configuration, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configuration = from.Configuration
	}
}

func (m UnityCatalogConnection) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["configuration"] = attrs["configuration"].SetOptional()
	attrs["connection_name"] = attrs["connection_name"].SetRequired()
	attrs["connector"] = attrs["connector"].SetComputed()
	attrs["effective_start_time"] = attrs["effective_start_time"].SetComputed()
	attrs["ingest_historical_data"] = attrs["ingest_historical_data"].SetOptional()
	attrs["start_time"] = attrs["start_time"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UnityCatalogConnection.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UnityCatalogConnection) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"configuration": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UnityCatalogConnection
// only implements ToObjectValue() and Type().
func (m UnityCatalogConnection) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"configuration":          m.Configuration,
			"connection_name":        m.ConnectionName,
			"connector":              m.Connector,
			"effective_start_time":   m.EffectiveStartTime,
			"ingest_historical_data": m.IngestHistoricalData,
			"start_time":             m.StartTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UnityCatalogConnection) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"configuration": basetypes.MapType{
				ElemType: types.StringType,
			},
			"connection_name":        types.StringType,
			"connector":              types.StringType,
			"effective_start_time":   timetypes.RFC3339{}.Type(ctx),
			"ingest_historical_data": types.BoolType,
			"start_time":             timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetConfiguration returns the value of the Configuration field in UnityCatalogConnection as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *UnityCatalogConnection) GetConfiguration(ctx context.Context) (map[string]types.String, bool) {
	if m.Configuration.IsNull() || m.Configuration.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Configuration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetConfiguration sets the value of the Configuration field in UnityCatalogConnection.
func (m *UnityCatalogConnection) SetConfiguration(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["configuration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Configuration = types.MapValueMust(t, vs)
}

type UpdateAlertConfigRequest struct {
	AlertConfig types.Object `tfsdk:"alert_config"`
	// Optimistic-concurrency precondition: if set and it does not match the
	// resource's current `etag`, the update is rejected as a conflict (HTTP
	// 409).
	Etag types.String `tfsdk:"-"`

	Name types.String `tfsdk:"-"`
	// The field mask must be a single string, with multiple fields separated by
	// commas (no spaces). The field path is relative to the resource object,
	// using a dot (`.`) to navigate sub-fields (e.g., `author.given_name`).
	// Specification of elements in sequence or map fields is not allowed, as
	// only the entire collection field can be specified. Field names must
	// exactly match the resource field names.
	//
	// A field mask of `*` indicates full replacement. It’s recommended to
	// always explicitly list the fields being updated and avoid using `*`
	// wildcards, as it can lead to unintended results if the API changes in the
	// future.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateAlertConfigRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateAlertConfigRequest) {
	if !from.AlertConfig.IsNull() && !from.AlertConfig.IsUnknown() {
		if toAlertConfig, ok := to.GetAlertConfig(ctx); ok {
			if fromAlertConfig, ok := from.GetAlertConfig(ctx); ok {
				// Recursively sync the fields of AlertConfig
				toAlertConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromAlertConfig)
				to.SetAlertConfig(ctx, toAlertConfig)
			}
		}
	}
}

func (to *UpdateAlertConfigRequest) SyncFieldsDuringRead(ctx context.Context, from UpdateAlertConfigRequest) {
	if !from.AlertConfig.IsNull() && !from.AlertConfig.IsUnknown() {
		if toAlertConfig, ok := to.GetAlertConfig(ctx); ok {
			if fromAlertConfig, ok := from.GetAlertConfig(ctx); ok {
				toAlertConfig.SyncFieldsDuringRead(ctx, fromAlertConfig)
				to.SetAlertConfig(ctx, toAlertConfig)
			}
		}
	}
}

func (m UpdateAlertConfigRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["alert_config"] = attrs["alert_config"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()
	attrs["etag"] = attrs["etag"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateAlertConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateAlertConfigRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"alert_config": reflect.TypeFor[AlertConfig](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateAlertConfigRequest
// only implements ToObjectValue() and Type().
func (m UpdateAlertConfigRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"alert_config": m.AlertConfig,
			"etag":         m.Etag,
			"name":         m.Name,
			"update_mask":  m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateAlertConfigRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"alert_config": AlertConfig{}.Type(ctx),
			"etag":         types.StringType,
			"name":         types.StringType,
			"update_mask":  types.StringType,
		},
	}
}

// GetAlertConfig returns the value of the AlertConfig field in UpdateAlertConfigRequest as
// a AlertConfig value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateAlertConfigRequest) GetAlertConfig(ctx context.Context) (AlertConfig, bool) {
	var e AlertConfig
	if m.AlertConfig.IsNull() || m.AlertConfig.IsUnknown() {
		return e, false
	}
	var v AlertConfig
	d := m.AlertConfig.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAlertConfig sets the value of the AlertConfig field in UpdateAlertConfigRequest.
func (m *UpdateAlertConfigRequest) SetAlertConfig(ctx context.Context, v AlertConfig) {
	vs := v.ToObjectValue(ctx)
	m.AlertConfig = vs
}

type UpdateCommonConfigRequest struct {
	CommonConfig types.Object `tfsdk:"common_config"`
	// Optimistic-concurrency precondition: if set and it does not match the
	// resource's current `etag`, the update is rejected as a conflict (HTTP
	// 409).
	Etag types.String `tfsdk:"-"`

	Name types.String `tfsdk:"-"`
	// The field mask must be a single string, with multiple fields separated by
	// commas (no spaces). The field path is relative to the resource object,
	// using a dot (`.`) to navigate sub-fields (e.g., `author.given_name`).
	// Specification of elements in sequence or map fields is not allowed, as
	// only the entire collection field can be specified. Field names must
	// exactly match the resource field names.
	//
	// A field mask of `*` indicates full replacement. It’s recommended to
	// always explicitly list the fields being updated and avoid using `*`
	// wildcards, as it can lead to unintended results if the API changes in the
	// future.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateCommonConfigRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateCommonConfigRequest) {
	if !from.CommonConfig.IsNull() && !from.CommonConfig.IsUnknown() {
		if toCommonConfig, ok := to.GetCommonConfig(ctx); ok {
			if fromCommonConfig, ok := from.GetCommonConfig(ctx); ok {
				// Recursively sync the fields of CommonConfig
				toCommonConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromCommonConfig)
				to.SetCommonConfig(ctx, toCommonConfig)
			}
		}
	}
}

func (to *UpdateCommonConfigRequest) SyncFieldsDuringRead(ctx context.Context, from UpdateCommonConfigRequest) {
	if !from.CommonConfig.IsNull() && !from.CommonConfig.IsUnknown() {
		if toCommonConfig, ok := to.GetCommonConfig(ctx); ok {
			if fromCommonConfig, ok := from.GetCommonConfig(ctx); ok {
				toCommonConfig.SyncFieldsDuringRead(ctx, fromCommonConfig)
				to.SetCommonConfig(ctx, toCommonConfig)
			}
		}
	}
}

func (m UpdateCommonConfigRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["common_config"] = attrs["common_config"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()
	attrs["etag"] = attrs["etag"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateCommonConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateCommonConfigRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"common_config": reflect.TypeFor[CommonConfig](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateCommonConfigRequest
// only implements ToObjectValue() and Type().
func (m UpdateCommonConfigRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"common_config": m.CommonConfig,
			"etag":          m.Etag,
			"name":          m.Name,
			"update_mask":   m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateCommonConfigRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"common_config": CommonConfig{}.Type(ctx),
			"etag":          types.StringType,
			"name":          types.StringType,
			"update_mask":   types.StringType,
		},
	}
}

// GetCommonConfig returns the value of the CommonConfig field in UpdateCommonConfigRequest as
// a CommonConfig value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateCommonConfigRequest) GetCommonConfig(ctx context.Context) (CommonConfig, bool) {
	var e CommonConfig
	if m.CommonConfig.IsNull() || m.CommonConfig.IsUnknown() {
		return e, false
	}
	var v CommonConfig
	d := m.CommonConfig.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCommonConfig sets the value of the CommonConfig field in UpdateCommonConfigRequest.
func (m *UpdateCommonConfigRequest) SetCommonConfig(ctx context.Context, v CommonConfig) {
	vs := v.ToObjectValue(ctx)
	m.CommonConfig = vs
}

type UpdateDatasourceConfigRequest struct {
	DatasourceConfig types.Object `tfsdk:"datasource_config"`
	// Optimistic-concurrency precondition: if set and it does not match the
	// resource's current `etag`, the update is rejected as a conflict (HTTP
	// 409).
	Etag types.String `tfsdk:"-"`

	Name types.String `tfsdk:"-"`
	// The field mask must be a single string, with multiple fields separated by
	// commas (no spaces). The field path is relative to the resource object,
	// using a dot (`.`) to navigate sub-fields (e.g., `author.given_name`).
	// Specification of elements in sequence or map fields is not allowed, as
	// only the entire collection field can be specified. Field names must
	// exactly match the resource field names.
	//
	// A field mask of `*` indicates full replacement. It’s recommended to
	// always explicitly list the fields being updated and avoid using `*`
	// wildcards, as it can lead to unintended results if the API changes in the
	// future.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateDatasourceConfigRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateDatasourceConfigRequest) {
	if !from.DatasourceConfig.IsNull() && !from.DatasourceConfig.IsUnknown() {
		if toDatasourceConfig, ok := to.GetDatasourceConfig(ctx); ok {
			if fromDatasourceConfig, ok := from.GetDatasourceConfig(ctx); ok {
				// Recursively sync the fields of DatasourceConfig
				toDatasourceConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromDatasourceConfig)
				to.SetDatasourceConfig(ctx, toDatasourceConfig)
			}
		}
	}
}

func (to *UpdateDatasourceConfigRequest) SyncFieldsDuringRead(ctx context.Context, from UpdateDatasourceConfigRequest) {
	if !from.DatasourceConfig.IsNull() && !from.DatasourceConfig.IsUnknown() {
		if toDatasourceConfig, ok := to.GetDatasourceConfig(ctx); ok {
			if fromDatasourceConfig, ok := from.GetDatasourceConfig(ctx); ok {
				toDatasourceConfig.SyncFieldsDuringRead(ctx, fromDatasourceConfig)
				to.SetDatasourceConfig(ctx, toDatasourceConfig)
			}
		}
	}
}

func (m UpdateDatasourceConfigRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["datasource_config"] = attrs["datasource_config"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()
	attrs["etag"] = attrs["etag"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateDatasourceConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateDatasourceConfigRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"datasource_config": reflect.TypeFor[DatasourceConfig](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateDatasourceConfigRequest
// only implements ToObjectValue() and Type().
func (m UpdateDatasourceConfigRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"datasource_config": m.DatasourceConfig,
			"etag":              m.Etag,
			"name":              m.Name,
			"update_mask":       m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateDatasourceConfigRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"datasource_config": DatasourceConfig{}.Type(ctx),
			"etag":              types.StringType,
			"name":              types.StringType,
			"update_mask":       types.StringType,
		},
	}
}

// GetDatasourceConfig returns the value of the DatasourceConfig field in UpdateDatasourceConfigRequest as
// a DatasourceConfig value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateDatasourceConfigRequest) GetDatasourceConfig(ctx context.Context) (DatasourceConfig, bool) {
	var e DatasourceConfig
	if m.DatasourceConfig.IsNull() || m.DatasourceConfig.IsUnknown() {
		return e, false
	}
	var v DatasourceConfig
	d := m.DatasourceConfig.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDatasourceConfig sets the value of the DatasourceConfig field in UpdateDatasourceConfigRequest.
func (m *UpdateDatasourceConfigRequest) SetDatasourceConfig(ctx context.Context, v DatasourceConfig) {
	vs := v.ToObjectValue(ctx)
	m.DatasourceConfig = vs
}

type UpdateDatasourceRequest struct {
	Datasource types.Object `tfsdk:"datasource"`
	// Optimistic-concurrency precondition: if set to a non-empty value that
	// does not match the resource's current `etag`, the update is rejected as a
	// conflict (HTTP 409). Omit this field or send an empty string to update
	// unconditionally.
	Etag types.String `tfsdk:"-"`
	// Resource name of the datasource, in the format
	// `datasources/{datasource_id}`. Unlike the datasource's Unity Catalog
	// location (`catalog_name`, `schema_name`, and `datasource_name`), the name
	// does not change when the datasource or its catalog or schema is renamed
	// in Unity Catalog.
	Name types.String `tfsdk:"-"`
	// The field mask must be a single string, with multiple fields separated by
	// commas (no spaces). The field path is relative to the resource object,
	// using a dot (`.`) to navigate sub-fields (e.g., `author.given_name`).
	// Specification of elements in sequence or map fields is not allowed, as
	// only the entire collection field can be specified. Field names must
	// exactly match the resource field names.
	//
	// A field mask of `*` indicates full replacement. It’s recommended to
	// always explicitly list the fields being updated and avoid using `*`
	// wildcards, as it can lead to unintended results if the API changes in the
	// future.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateDatasourceRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateDatasourceRequest) {
	if !from.Datasource.IsNull() && !from.Datasource.IsUnknown() {
		if toDatasource, ok := to.GetDatasource(ctx); ok {
			if fromDatasource, ok := from.GetDatasource(ctx); ok {
				// Recursively sync the fields of Datasource
				toDatasource.SyncFieldsDuringCreateOrUpdate(ctx, fromDatasource)
				to.SetDatasource(ctx, toDatasource)
			}
		}
	}
}

func (to *UpdateDatasourceRequest) SyncFieldsDuringRead(ctx context.Context, from UpdateDatasourceRequest) {
	if !from.Datasource.IsNull() && !from.Datasource.IsUnknown() {
		if toDatasource, ok := to.GetDatasource(ctx); ok {
			if fromDatasource, ok := from.GetDatasource(ctx); ok {
				toDatasource.SyncFieldsDuringRead(ctx, fromDatasource)
				to.SetDatasource(ctx, toDatasource)
			}
		}
	}
}

func (m UpdateDatasourceRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["datasource"] = attrs["datasource"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()
	attrs["etag"] = attrs["etag"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateDatasourceRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateDatasourceRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"datasource": reflect.TypeFor[Datasource](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateDatasourceRequest
// only implements ToObjectValue() and Type().
func (m UpdateDatasourceRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"datasource":  m.Datasource,
			"etag":        m.Etag,
			"name":        m.Name,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateDatasourceRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"datasource":  Datasource{}.Type(ctx),
			"etag":        types.StringType,
			"name":        types.StringType,
			"update_mask": types.StringType,
		},
	}
}

// GetDatasource returns the value of the Datasource field in UpdateDatasourceRequest as
// a Datasource value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateDatasourceRequest) GetDatasource(ctx context.Context) (Datasource, bool) {
	var e Datasource
	if m.Datasource.IsNull() || m.Datasource.IsUnknown() {
		return e, false
	}
	var v Datasource
	d := m.Datasource.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDatasource sets the value of the Datasource field in UpdateDatasourceRequest.
func (m *UpdateDatasourceRequest) SetDatasource(ctx context.Context, v Datasource) {
	vs := v.ToObjectValue(ctx)
	m.Datasource = vs
}

type UpdateRuleConfigRequest struct {
	// Optimistic-concurrency precondition: if set and it does not match the
	// resource's current `etag`, the update is rejected as a conflict (HTTP
	// 409).
	Etag types.String `tfsdk:"-"`

	Name types.String `tfsdk:"-"`

	RuleConfig types.Object `tfsdk:"rule_config"`
	// The field mask must be a single string, with multiple fields separated by
	// commas (no spaces). The field path is relative to the resource object,
	// using a dot (`.`) to navigate sub-fields (e.g., `author.given_name`).
	// Specification of elements in sequence or map fields is not allowed, as
	// only the entire collection field can be specified. Field names must
	// exactly match the resource field names.
	//
	// A field mask of `*` indicates full replacement. It’s recommended to
	// always explicitly list the fields being updated and avoid using `*`
	// wildcards, as it can lead to unintended results if the API changes in the
	// future.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateRuleConfigRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateRuleConfigRequest) {
	if !from.RuleConfig.IsNull() && !from.RuleConfig.IsUnknown() {
		if toRuleConfig, ok := to.GetRuleConfig(ctx); ok {
			if fromRuleConfig, ok := from.GetRuleConfig(ctx); ok {
				// Recursively sync the fields of RuleConfig
				toRuleConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromRuleConfig)
				to.SetRuleConfig(ctx, toRuleConfig)
			}
		}
	}
}

func (to *UpdateRuleConfigRequest) SyncFieldsDuringRead(ctx context.Context, from UpdateRuleConfigRequest) {
	if !from.RuleConfig.IsNull() && !from.RuleConfig.IsUnknown() {
		if toRuleConfig, ok := to.GetRuleConfig(ctx); ok {
			if fromRuleConfig, ok := from.GetRuleConfig(ctx); ok {
				toRuleConfig.SyncFieldsDuringRead(ctx, fromRuleConfig)
				to.SetRuleConfig(ctx, toRuleConfig)
			}
		}
	}
}

func (m UpdateRuleConfigRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["rule_config"] = attrs["rule_config"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()
	attrs["etag"] = attrs["etag"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateRuleConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateRuleConfigRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"rule_config": reflect.TypeFor[RuleConfig](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateRuleConfigRequest
// only implements ToObjectValue() and Type().
func (m UpdateRuleConfigRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"etag":        m.Etag,
			"name":        m.Name,
			"rule_config": m.RuleConfig,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateRuleConfigRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"etag":        types.StringType,
			"name":        types.StringType,
			"rule_config": RuleConfig{}.Type(ctx),
			"update_mask": types.StringType,
		},
	}
}

// GetRuleConfig returns the value of the RuleConfig field in UpdateRuleConfigRequest as
// a RuleConfig value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateRuleConfigRequest) GetRuleConfig(ctx context.Context) (RuleConfig, bool) {
	var e RuleConfig
	if m.RuleConfig.IsNull() || m.RuleConfig.IsUnknown() {
		return e, false
	}
	var v RuleConfig
	d := m.RuleConfig.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRuleConfig sets the value of the RuleConfig field in UpdateRuleConfigRequest.
func (m *UpdateRuleConfigRequest) SetRuleConfig(ctx context.Context, v RuleConfig) {
	vs := v.ToObjectValue(ctx)
	m.RuleConfig = vs
}

type UpdateRuleRequest struct {
	// Optimistic-concurrency token from the latest read. A non-empty token that
	// does not match the current `etag` rejects the update as a conflict (HTTP
	// 409). Omit this field or provide an empty string to update
	// unconditionally.
	Etag types.String `tfsdk:"-"`
	// Resource name, in the form `rules/{rule_id}`. Assigned by the server on
	// create; required on update.
	Name types.String `tfsdk:"-"`
	// The rule with its new field values. `rule.name` identifies the rule to
	// update.
	Rule types.Object `tfsdk:"rule"`
	// The set of fields to update. Only fields named in the mask are modified.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateRuleRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateRuleRequest) {
	if !from.Rule.IsNull() && !from.Rule.IsUnknown() {
		if toRule, ok := to.GetRule(ctx); ok {
			if fromRule, ok := from.GetRule(ctx); ok {
				// Recursively sync the fields of Rule
				toRule.SyncFieldsDuringCreateOrUpdate(ctx, fromRule)
				to.SetRule(ctx, toRule)
			}
		}
	}
}

func (to *UpdateRuleRequest) SyncFieldsDuringRead(ctx context.Context, from UpdateRuleRequest) {
	if !from.Rule.IsNull() && !from.Rule.IsUnknown() {
		if toRule, ok := to.GetRule(ctx); ok {
			if fromRule, ok := from.GetRule(ctx); ok {
				toRule.SyncFieldsDuringRead(ctx, fromRule)
				to.SetRule(ctx, toRule)
			}
		}
	}
}

func (m UpdateRuleRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["rule"] = attrs["rule"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()
	attrs["etag"] = attrs["etag"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateRuleRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateRuleRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"rule": reflect.TypeFor[Rule](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateRuleRequest
// only implements ToObjectValue() and Type().
func (m UpdateRuleRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"etag":        m.Etag,
			"name":        m.Name,
			"rule":        m.Rule,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateRuleRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"etag":        types.StringType,
			"name":        types.StringType,
			"rule":        Rule{}.Type(ctx),
			"update_mask": types.StringType,
		},
	}
}

// GetRule returns the value of the Rule field in UpdateRuleRequest as
// a Rule value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateRuleRequest) GetRule(ctx context.Context) (Rule, bool) {
	var e Rule
	if m.Rule.IsNull() || m.Rule.IsUnknown() {
		return e, false
	}
	var v Rule
	d := m.Rule.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRule sets the value of the Rule field in UpdateRuleRequest.
func (m *UpdateRuleRequest) SetRule(ctx context.Context, v Rule) {
	vs := v.ToObjectValue(ctx)
	m.Rule = vs
}

type WebhookExportConfig struct {
	// Whether a later change to an already-exported alert is delivered too, as
	// a second `lakewatch.alert.updated` event to the same webhook URL (a close
	// is such an update, carrying a terminal `alert_state`). Creation export is
	// unaffected either way.
	//
	// Opt-in, and unset means off: a webhook is an event transport rather than
	// a system whose record is edited in place, so an update is an extra event
	// the receiving consumer has to correlate to the alert it already handled.
	// A destination configured before this event existed must not start
	// receiving more without its owner asking.
	ExportUpdates types.Bool `tfsdk:"export_updates"`
	// Webhook destination the server POSTs payloads to, in plaintext. Userinfo
	// (`user:password@`) is sent as HTTP Basic auth, but anyone who can read
	// this config sees it: prefer `basic_auth_uc_secret`. Userinfo is refused
	// when `basic_auth_uc_secret` is set, and may be refused in a workspace
	// that no longer accepts it.
	Url types.String `tfsdk:"url"`
}

func (to *WebhookExportConfig) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from WebhookExportConfig) {
}

func (to *WebhookExportConfig) SyncFieldsDuringRead(ctx context.Context, from WebhookExportConfig) {
}

func (m WebhookExportConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["export_updates"] = attrs["export_updates"].SetOptional()
	attrs["url"] = attrs["url"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in WebhookExportConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m WebhookExportConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, WebhookExportConfig
// only implements ToObjectValue() and Type().
func (m WebhookExportConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"export_updates": m.ExportUpdates,
			"url":            m.Url,
		})
}

// Type implements basetypes.ObjectValuable.
func (m WebhookExportConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"export_updates": types.BoolType,
			"url":            types.StringType,
		},
	}
}
