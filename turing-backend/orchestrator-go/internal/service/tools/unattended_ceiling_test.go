package tools

import (
	"reflect"
	"testing"
)

// TestUnattendedReadToolsExactCeiling pins the seven exact (server, tool)
// pairs permitted on PRO-001 automatic runs (spec §7). Any new tool added to
// system or files must never enter this set automatically.
func TestUnattendedReadToolsExactCeiling(t *testing.T) {
	want := []PolicyDefault{
		{ServerName: "files", ToolName: "files.list", Policy: PolicySafe},
		{ServerName: "files", ToolName: "files.read", Policy: PolicySafe},
		{ServerName: "files", ToolName: "files.search", Policy: PolicySafe},
		{ServerName: "system", ToolName: "system.echo", Policy: PolicySafe},
		{ServerName: "system", ToolName: "system.health", Policy: PolicySafe},
		{ServerName: "system", ToolName: "system.info", Policy: PolicySafe},
		{ServerName: "system", ToolName: "system.time", Policy: PolicySafe},
	}
	got := UnattendedReadTools()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("UnattendedReadTools() = %+v, want exact 7 pairs %+v", got, want)
	}
	for _, entry := range want {
		if !IsUnattendedReadTool(entry.ServerName, entry.ToolName) {
			t.Errorf("IsUnattendedReadTool(%q, %q) = false, want true", entry.ServerName, entry.ToolName)
		}
	}
	for _, denied := range [][2]string{
		{"files", "files.create"},
		{"files", "files.update"},
		{"system", "system.future_tool"},
		{"thirdparty", "safe_read"},
		{"integrations", "github.get_issue"},
		{"memory", "memory.read"},
		{"team", "team.delegate"},
	} {
		if IsUnattendedReadTool(denied[0], denied[1]) {
			t.Errorf("IsUnattendedReadTool(%q, %q) = true, want false", denied[0], denied[1])
		}
	}
}
