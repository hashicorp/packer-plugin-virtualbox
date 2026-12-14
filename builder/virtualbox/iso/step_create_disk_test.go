// Copyright IBM Corp. 2013, 2025
// SPDX-License-Identifier: MPL-2.0

package iso

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	vboxcommon "github.com/hashicorp/packer-plugin-virtualbox/builder/virtualbox/common"
)

func TestStepCreateDisk_UsesDiskFormat(t *testing.T) {
	for _, format := range []string{"VDI", "VMDK", "VHD"} {
		t.Run(format, func(t *testing.T) {
			config := &Config{DiskFormat: format, DiskSize: 1024, VMName: "vm", HardDriveInterface: "ide"}
			config.OutputDir = "out"
			driver := new(vboxcommon.DriverMock)

			state := new(multistep.BasicStateBag)
			state.Put("config", config)
			state.Put("driver", driver)
			state.Put("ui", packersdk.TestUi(t))
			state.Put("vmName", "vm")

			if action := new(stepCreateDisk).Run(context.Background(), state); action != multistep.ActionContinue {
				t.Fatalf("step halted: %v", state.Get("error"))
			}

			create := driver.VBoxManageCalls[0]
			if create[0] != "createhd" {
				t.Fatalf("first call should be createhd, got %v", create)
			}
			wantPath := filepath.Join("out", "vm."+map[string]string{"VDI": "vdi", "VMDK": "vmdk", "VHD": "vhd"}[format])
			if got := argAfter(create, "--filename"); got != wantPath {
				t.Errorf("--filename: got %q, want %q", got, wantPath)
			}
			if got := argAfter(create, "--format"); got != format {
				t.Errorf("--format: got %q, want %q", got, format)
			}
		})
	}
}

func argAfter(args []string, flag string) string {
	for i := 0; i < len(args)-1; i++ {
		if args[i] == flag {
			return args[i+1]
		}
	}
	return ""
}
