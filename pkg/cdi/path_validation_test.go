package cdi

import (
	"testing"
    oci "github.com/opencontainers/runtime-spec/specs-go"
	cdispecs "tags.cncf.io/container-device-interface/specs-go"
    "github.com/stretchr/testify/require"
)

func TestPathValidation(t *testing.T) {
	spec := &cdispecs.Spec{
		Version: "0.4.0",
		Kind:    "vendor.com/device",
		Devices: []cdispecs.Device{
			{
				Name: "dev1",
				ContainerEdits: cdispecs.ContainerEdits{
					Mounts: []*cdispecs.Mount{
						{
							HostPath:      "/tmp/host",
							ContainerPath: "../../etc/shadow",
						},
					},
					Hooks: []*cdispecs.Hook{
						{
							HookName: "createContainer",
							Path:     "relative/path/to/hook",
						},
					},
				},
			},
		},
	}

	s, err := newSpec(spec, "/tmp/spec.json", 0)
	if err == nil {
		t.Log("Validation PASSED for suspicious paths (potential defect)")
	} else {
		t.Logf("Validation FAILED: %v", err)
        return
	}

    ociSpec := &oci.Spec{
        Process: &oci.Process{},
    }
    // We need to request the device for it to be injected
    cache := &Cache{
        devices: map[string]*Device{},
    }
    dev, _ := newDevice(s, spec.Devices[0])
    cache.devices[dev.GetQualifiedName()] = dev

    _, err = cache.InjectDevices(ociSpec, dev.GetQualifiedName())
    require.NoError(t, err)

    if len(ociSpec.Mounts) > 0 {
        t.Logf("Injected Mount: %+v", ociSpec.Mounts[0])
    } else {
        t.Log("No mounts injected")
    }

    if ociSpec.Hooks != nil && len(ociSpec.Hooks.CreateContainer) > 0 {
        t.Logf("Injected Hook: %+v", ociSpec.Hooks.CreateContainer[0])
    } else {
        t.Log("No hooks injected")
    }
}
