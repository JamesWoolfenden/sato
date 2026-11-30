package promote

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

type call struct {
	dir  string
	args []string
}

// fakeRunner swaps runStep for a recorder that fails on the call index failAt
// (-1 for never) with err.
func fakeRunner(t *testing.T, failAt int, err error) *[]call {
	t.Helper()

	var calls []call

	orig := runStep
	t.Cleanup(func() { runStep = orig })

	runStep = func(dir string, s []string) error {
		calls = append(calls, call{dir: dir, args: append([]string(nil), s...)})
		if len(calls)-1 == failAt {
			return err
		}

		return nil
	}

	return &calls
}

func TestOpenPR_sequence(t *testing.T) {
	calls := fakeRunner(t, -1, nil)

	if err := OpenPR("/repo", "aws_foo", "aws_bar"); err != nil {
		t.Fatal(err)
	}

	title := "promote: add aws_bar template (aws_foo)"
	want := [][]string{
		{"git", "checkout", "-b", "promote/aws_bar"},
		{"git", "add", "src/"},
		{"git", "commit", "-m", title},
		{"git", "push", "-u", "origin", "promote/aws_bar"},
		{"gh", "pr", "create", "--title", title, "--body",
			"Promotes AI-drafted template for `aws_foo` into the built-in lookup tables.", "--head", "promote/aws_bar"},
	}

	if len(*calls) != len(want) {
		t.Fatalf("got %d commands, want %d: %v", len(*calls), len(want), *calls)
	}

	for i, c := range *calls {
		if c.dir != "/repo" {
			t.Errorf("step %d dir = %q, want /repo", i, c.dir)
		}

		if !reflect.DeepEqual(c.args, want[i]) {
			t.Errorf("step %d = %v, want %v", i, c.args, want[i])
		}
	}
}

func TestOpenPR_failureStopsSequence(t *testing.T) {
	steps := []string{"git checkout", "git add", "git commit", "git push", "gh pr create"}

	for i, name := range steps {
		t.Run(name, func(t *testing.T) {
			cause := errors.New("boom")
			calls := fakeRunner(t, i, cause)

			err := OpenPR("/repo", "aws_foo", "aws_bar")
			if err == nil {
				t.Fatal("expected an error")
			}

			if !errors.Is(err, cause) {
				t.Errorf("error does not wrap the cause: %v", err)
			}

			if !strings.HasPrefix(err.Error(), name) {
				t.Errorf("error %q does not name the failing step %q", err, name)
			}

			if len(*calls) != i+1 {
				t.Errorf("ran %d commands, want %d (stop at failure)", len(*calls), i+1)
			}
		})
	}
}
