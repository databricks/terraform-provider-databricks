package cluster

import (
	"github.com/databricks/databricks-sdk-go/service/compute"
)

// GetLibrariesToInstallAndUninstall returns install/uninstall lists given a cluster lib status
func GetLibrariesToInstallAndUninstall(cll []compute.Library, cls *compute.ClusterLibraryStatuses) ([]compute.Library, []compute.Library) {
	inConfig := map[string]compute.Library{}
	for _, lib := range cll {
		inConfig[lib.String()] = lib
	}
	inState := map[string]compute.Library{}
	for _, status := range cls.LibraryStatuses {
		lib := *status.Library
		inState[lib.String()] = lib
	}
	toInstall := compute.InstallLibraries{}
	toUninstall := compute.InstallLibraries{}
	for key, lib := range inConfig {
		_, exists := inState[key]
		if exists {
			continue
		}
		toInstall.Libraries = append(toInstall.Libraries, lib)
	}
	for key, lib := range inState {
		_, exists := inConfig[key]
		if exists {
			continue
		}
		toUninstall.Libraries = append(toUninstall.Libraries, lib)
	}
	toInstall.Sort()
	toUninstall.Sort()
	return toInstall.Libraries, toUninstall.Libraries
}
