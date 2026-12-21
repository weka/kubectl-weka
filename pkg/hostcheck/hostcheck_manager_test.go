package hostcheck

import (
	"testing"

	"github.com/weka/kubectl-weka/pkg/types"
)

func TestValidateWithModulesFailedCheckHasNoValidationError(t *testing.T) {
	r := NewHostCheckModuleRegistry()
	if err := r.RegisterModule(&WekaDirModule{}); err != nil {
		t.Fatal(err)
	}
	if err := r.RegisterCommand(&CommandHostCheckConfig{CommandName: "test", ModuleNames: []ModuleName{ModuleNameWekaDirectory}}); err != nil {
		t.Fatal(err)
	}
	hc := HostChecksMap{"n1": {WekaDirExists: true, WekaDirPath: "/opt/k8s-weka", WekaDirAvailBytes: 10 << 30}}

	results, err := r.ValidateWithModules("test", hc, nil)
	if err != nil {
		t.Fatal(err)
	}
	res := results["n1"][ModuleNameWekaDirectory]
	if res.Status != types.StatusFail {
		t.Fatalf("status = %v, want fail", res.Status)
	}
	if res.Error != "" {
		t.Errorf("a failed check that returned no error must leave Error empty, got %q", res.Error)
	}
}
