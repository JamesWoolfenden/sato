package arm

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sato/src/satoerrors"
)

// A resource name from an untrusted ARM template must not make Parse write
// outside the destination (GHSA-prgx-fhgv-v466).
func TestParse_resourceNameStaysInDestination(t *testing.T) {
	t.Parallel()

	names := map[string]string{
		"dot dot slash":  "../escaped",
		"deep traversal": "../../escaped",
		"slash":          "sub/escaped",
		"backslash":      `..\escaped`,
	}

	for label, name := range names {
		t.Run(label, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			dest := filepath.Join(root, "dest", "out")

			template := `{
  "$schema": "https://schema.management.azure.com/schemas/2019-04-01/deploymentTemplate.json#",
  "contentVersion": "1.0.0.0",
  "parameters": {},
  "variables": {},
  "outputs": {},
  "resources": [
    {
      "type": "Microsoft.Network/publicIPAddresses",
      "apiVersion": "2020-05-01",
      "name": ` + jsonString(name) + `,
      "location": "westeurope",
      "properties": {"publicIPAllocationMethod": "Dynamic"}
    }
  ]
}`
			file := filepath.Join(root, "template.json")
			if err := os.WriteFile(file, []byte(template), 0o600); err != nil {
				t.Fatal(err)
			}

			// Parse sanitises names when it generates resource IDs, so the unsafe name never
			// reaches the writer; whatever happens, nothing may land outside dest.
			_ = Parse(file, dest)

			assertConfined(t, root, dest, file)
		})
	}
}

// assertConfined fails if any file under root, other than keep, lies outside dest.
func assertConfined(t *testing.T, root, dest, keep string) {
	t.Helper()

	walkErr := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() || p == keep {
			return nil
		}

		rel, relErr := filepath.Rel(dest, p)
		if relErr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			t.Errorf("file written outside destination: %s", p)
		}

		return nil
	})
	if walkErr != nil {
		t.Fatal(walkErr)
	}
}

// ParseResources aborts with an UnsafePathError when a resource name would escape
// the destination; this pins the abort (rather than skip-and-warn) behaviour.
func TestParseResources_unsafeNameAborts(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"../escaped", "../../escaped", "sub/escaped", `..\escaped`} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			dest := filepath.Join(root, "dest", "out")

			result := map[string]interface{}{
				"resources": []interface{}{
					map[string]interface{}{
						"type":     "Microsoft.Network/publicIPAddresses",
						"name":     "pip",
						"location": "westeurope",
						"resource": name,
					},
				},
			}

			_, err := ParseResources(result, funcMap, dest)
			if err == nil {
				t.Fatal("ParseResources() returned nil for an unsafe resource name")
			}

			var unsafe *satoerrors.UnsafePathError
			if !errors.As(err, &unsafe) {
				t.Errorf("ParseResources() error = %v, want an UnsafePathError", err)
			}

			assertConfined(t, root, dest, "")
		})
	}
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)

	return string(b)
}
