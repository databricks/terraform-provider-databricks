provider "databricks" {}
resource "databricks_group" "this" {
  display_name = "Updated group"
}
