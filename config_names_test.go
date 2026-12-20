// Step H-5 (hardening, F1): the names that reach kubectl as arguments must be plain Kubernetes names
// Simple description: a value such as --kubeconfig=FILE must be refused, ordinary names must still pass
package main

import "testing" // testing runs the checks

// TestNamesRefuseOptionLikeValues checks every setting that reaches kubectl as an argument
func TestNamesRefuseOptionLikeValues(t *testing.T) {
	// One row per setting: how to set it, the values that must be refused and the values that must pass
	cases := []struct {
		name string                    // the setting name
		set  func(c *Config, v string) // sets the value
		bad  []string                  // values that must be refused
		good []string                  // values that must pass
	}{
		{"namespace", func(c *Config, v string) { c.Namespace = v }, []string{"--kubeconfig=/tmp/x", "-n", "a b", "UPPER", "a;b", ""}, []string{"gpu-operator", "ns1", "a.b-c"}},
		{"configMapName", func(c *Config, v string) { c.ConfigMapName = v }, []string{"--kubeconfig=/tmp/x", "-n", "a b", "UPPER", "a;b", ""}, []string{"time-slicing-config", "cm1", "a.b-c"}},
		{"daemonSetName", func(c *Config, v string) { c.DaemonSetName = v }, []string{"--kubeconfig=/tmp/x", "-n", "a b", "UPPER", "a;b", ""}, []string{"nvidia-device-plugin-daemonset", "ds1"}},
		{"configMapKey", func(c *Config, v string) { c.ConfigMapKey = v }, []string{"--kubeconfig=/tmp/x", "-x", "a b", "a;b", ""}, []string{"any", "slots_1", "a.b-c"}},
		{"resourceName", func(c *Config, v string) { c.ResourceName = v }, []string{"--kubeconfig=/tmp/x", "-x", "a b", "a;b", ""}, []string{"nvidia.com/gpu", "gpu", "nvidia.com/gpu.shared"}},
		{"vllmSelector", func(c *Config, v string) { c.VllmSelector = v }, []string{"--kubeconfig=/tmp/x", "-l", "  -x", "a\nb", ""}, []string{"app=vllm", "a=b,c=d"}},
	}
	// Check every row
	for _, row := range cases {
		// Each refused value must make validate fail
		for _, v := range row.bad {
			// Start from the defaults and change one setting
			cfg := defaultConfig()
			row.set(&cfg, v)
			// A value that passes would be a hole
			if cfg.validate() == nil {
				t.Fatalf("%s: %q was accepted but must be refused", row.name, v)
			}
		}
		// Each good value must pass
		for _, v := range row.good {
			// Start from the defaults and change one setting
			cfg := defaultConfig()
			row.set(&cfg, v)
			// A refused good value would break a working installation
			if err := cfg.validate(); err != nil {
				t.Fatalf("%s: %q was refused but must pass: %v", row.name, v, err)
			}
		}
	}
	// The defaults themselves must pass
	if err := defaultConfig().validate(); err != nil {
		t.Fatalf("the default settings were refused: %v", err)
	}
}
