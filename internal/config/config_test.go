package config

import "testing"

func TestSplitTypeName(t *testing.T) {
	cases := []struct {
		typeName, file, name string
	}{
		{"Config", "", "Config"},
		{"My.Type.Name", "", "My.Type.Name"},
		{"src/config.ts#Config", "src/config.ts", "Config"},
		{"src/config.ts#NS.Config", "src/config.ts", "NS.Config"},
		// Only the last "#" separates: a TypeScript name cannot contain one,
		// a file path can.
		{"a#b/config.ts#Config", "a#b/config.ts", "Config"},
		{"src/config.ts#", "src/config.ts", ""},
		{"", "", ""},
	}
	for _, tc := range cases {
		file, name := SplitTypeName(tc.typeName)
		if file != tc.file || name != tc.name {
			t.Errorf("SplitTypeName(%q) = (%q, %q), want (%q, %q)", tc.typeName, file, name, tc.file, tc.name)
		}
	}
}
