package meta

import "testing"

func TestIPFamilyCLIVersion(t *testing.T) {
	version := GetVersion()
	if version.CLIAPIVersion != 13 || version.CLIAPIMinVersion != 8 {
		t.Fatalf("explicit family CLI API version/minimum = %d/%d, want 13/8", version.CLIAPIVersion, version.CLIAPIMinVersion)
	}
}
