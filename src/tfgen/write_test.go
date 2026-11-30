package tfgen

import (
	"os"
	"path/filepath"
	"testing"
)

//goland:noinspection GoLinter
func TestWrite(t *testing.T) {
	t.Parallel()

	type args struct {
		output   string
		location string
		name     string
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{"Pass", args{"variable \"a\" {}\n", "", "test"}, false},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			location := filepath.Join(t.TempDir(), tt.args.location)

			if err := Write(tt.args.output, location, tt.args.name); (err != nil) != tt.wantErr {
				t.Fatalf("Write() error = %v, wantErr %v", err, tt.wantErr)
			}

			got, err := os.ReadFile(filepath.Join(location, tt.args.name+".tf"))
			if err != nil {
				t.Fatalf("reading written file: %v", err)
			}

			if string(got) != tt.args.output {
				t.Errorf("written contents = %q, want %q", got, tt.args.output)
			}
		})
	}
}

func TestWrite_rejectsTraversal(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	dest := filepath.Join(root, "out")

	for _, name := range []string{"../escape", "../../escape", "a/b", `..\escape`} {
		if err := Write("content", dest, name); err == nil {
			t.Errorf("Write(name=%q) = nil, want error", name)
		}
	}

	if _, err := os.Stat(filepath.Join(root, "escape.tf")); err == nil {
		t.Error("Write escaped the destination directory")
	}
}
