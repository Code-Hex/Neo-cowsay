package cowsay

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestCow_Clone(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
		from *Cow
		want *Cow
	}{
		{
			name: "without options",
			opts: []Option{},
			from: func() *Cow {
				cow, _ := New()
				return cow
			}(),
			want: func() *Cow {
				cow, _ := New()
				return cow
			}(),
		},
		{
			name: "with some options",
			opts: []Option{},
			from: func() *Cow {
				cow, _ := New(
					Type("docker"),
					BallonWidth(60),
				)
				return cow
			}(),
			want: func() *Cow {
				cow, _ := New(
					Type("docker"),
					BallonWidth(60),
				)
				return cow
			}(),
		},
		{
			name: "clone and some options",
			opts: []Option{
				Thinking(),
				Thoughts('o'),
			},
			from: func() *Cow {
				cow, _ := New(
					Type("docker"),
					BallonWidth(60),
				)
				return cow
			}(),
			want: func() *Cow {
				cow, _ := New(
					Type("docker"),
					BallonWidth(60),
					Thinking(),
					Thoughts('o'),
				)
				return cow
			}(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.want.Clone(tt.opts...)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got,
				cmp.AllowUnexported(Cow{}),
				cmpopts.IgnoreFields(Cow{}, "buf")); diff != "" {
				t.Errorf("(-want, +got)\n%s", diff)
			}
		})
	}

	t.Run("random", func(t *testing.T) {
		cow, _ := New(
			Type(""),
			Thinking(),
			Thoughts('o'),
			Eyes("xx"),
			Tongue("u"),
			Random(),
		)

		cloned, _ := cow.Clone()

		if diff := cmp.Diff(cow, cloned,
			cmp.AllowUnexported(Cow{}),
			cmpopts.IgnoreFields(Cow{}, "buf")); diff != "" {
			t.Errorf("(-want, +got)\n%s", diff)
		}
	})

	t.Run("error", func(t *testing.T) {
		cow, err := New()
		if err != nil {
			t.Fatal(err)
		}

		wantErr := errors.New("error")
		_, err = cow.Clone(func(*Cow) error {
			return wantErr
		})
		if wantErr != err {
			t.Fatalf("want %v, but got %v", wantErr, err)
		}
	})
}

func Test_adjustTo2Chars(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{
			name: "empty",
			s:    "",
			want: "  ",
		},
		{
			name: "1 character",
			s:    "1",
			want: "1 ",
		},
		{
			name: "2 characters",
			s:    "12",
			want: "12",
		},
		{
			name: "3 characters",
			s:    "123",
			want: "12",
		},
	}
	for _, tt := range tests {
		t.Run(tt.s, func(t *testing.T) {
			if got := adjustTo2Chars(tt.s); got != tt.want {
				t.Errorf("adjustTo2Chars() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNotFound_Error(t *testing.T) {
	file := "test"
	n := &NotFound{
		Cowfile: file,
	}
	want := fmt.Sprintf("not found %q cowfile", file)
	if want != n.Error() {
		t.Fatalf("want %q but got %q", want, n.Error())
	}
}

func TestType_FilePath(t *testing.T) {
	relPath := filepath.Join("testdata", "testdir", "test.cow")
	absPath, err := filepath.Abs(relPath)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("relative path with .cow extension", func(t *testing.T) {
		got, err := Say("hello", Type(relPath))
		if err != nil {
			t.Fatalf("Say() error: %v", err)
		}
		if !strings.Contains(got, "^__^") {
			t.Fatalf("unexpected output:\n%s", got)
		}
	})

	t.Run("absolute path with .cow extension", func(t *testing.T) {
		got, err := Say("hello", Type(absPath))
		if err != nil {
			t.Fatalf("Say() error: %v", err)
		}
		if !strings.Contains(got, "^__^") {
			t.Fatalf("unexpected output:\n%s", got)
		}
	})

	t.Run("path without .cow extension", func(t *testing.T) {
		noExt := strings.TrimSuffix(absPath, ".cow")
		got, err := Say("hello", Type(noExt))
		if err != nil {
			t.Fatalf("Say() error: %v", err)
		}
		if !strings.Contains(got, "^__^") {
			t.Fatalf("unexpected output:\n%s", got)
		}
	})

	t.Run("file without .cow extension on disk", func(t *testing.T) {
		dir := t.TempDir()
		customPath := filepath.Join(dir, "custom")
		if err := os.WriteFile(customPath, []byte("$the_cow = <<EOC;\n$thoughts CUSTOM\nEOC\n"), 0644); err != nil {
			t.Fatal(err)
		}
		got, err := Say("hi", Type(customPath))
		if err != nil {
			t.Fatalf("Say() error: %v", err)
		}
		if !strings.Contains(got, `\ CUSTOM`) {
			t.Fatalf("unexpected output:\n%s", got)
		}
	})

	t.Run("nonexistent path returns NotFound", func(t *testing.T) {
		_, err := New(Type(filepath.Join("testdata", "does-not-exist.cow")))
		if _, ok := errors.AsType[*NotFound](err); !ok {
			t.Fatalf("expected *NotFound, got %v", err)
		}
	})

	t.Run("nonexistent cowfile name returns NotFound", func(t *testing.T) {
		_, err := New(Type("does-not-exist"))
		if _, ok := errors.AsType[*NotFound](err); !ok {
			t.Fatalf("expected *NotFound, got %v", err)
		}
	})

	t.Run("file in current directory without slash", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "local.cow"), []byte("$the_cow = <<EOC;\n$thoughts LOCAL\nEOC\n"), 0644); err != nil {
			t.Fatal(err)
		}
		origWd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chdir(dir); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chdir(origWd) }()

		got, err := Say("hi", Type("local.cow"))
		if err != nil {
			t.Fatalf("Say() error: %v", err)
		}
		if !strings.Contains(got, `\ LOCAL`) {
			t.Fatalf("unexpected output:\n%s", got)
		}
	})
}
