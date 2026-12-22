package libraries

import (
	"github.com/databricks/databricks-sdk-go/service/compute"
)

// NewLibraryFromInstanceState returns library from instance state for
// custom schema hash function. The thing is that for sets of types with
// optional subtypes resource.SerializeResourceForHash doesn't seem to
// predictably give consistent hashcode - that's why AWS launched
// TestAccClusterLibraryList is flaky. As an alternative, i tried reflect
// resource, but init of everything takes way more lines of code, than
// this thing. And this function is readable enough.
func NewLibraryFromInstanceState(i any) (lib compute.Library) {
	raw := i.(map[string]any)
	// set field value to "default value", if there's no raw map value
	lib.Jar, _ = raw["jar"].(string)
	lib.Egg, _ = raw["egg"].(string)
	lib.Whl, _ = raw["whl"].(string)
	// remember - nested blocks are lists for terraform
	pypiList, ok := raw["pypi"].([]any)
	if ok && len(pypiList) == 1 {
		lib.Pypi = &compute.PythonPyPiLibrary{}
		pypi := pypiList[0].(map[string]any)
		lib.Pypi.Package, _ = pypi["package"].(string)
		lib.Pypi.Repo, _ = pypi["repo"].(string)
	}
	mavenList, ok := raw["maven"].([]any)
	if ok && len(mavenList) == 1 {
		lib.Maven = &compute.MavenLibrary{}
		maven := mavenList[0].(map[string]any)
		lib.Maven.Coordinates, _ = maven["coordinates"].(string)
		lib.Maven.Repo, _ = maven["repo"].(string)
	}
	cranList, ok := raw["cran"].([]any)
	if ok && len(cranList) == 1 {
		lib.Cran = &compute.RCranLibrary{}
		cran := cranList[0].(map[string]any)
		lib.Cran.Package, _ = cran["package"].(string)
		lib.Cran.Repo, _ = cran["repo"].(string)
	}
	return lib
}
