package cowsay

import (
	"errors"
	"strings"
	"testing"

	perl "github.com/goccy/go-perl"
	"github.com/google/go-cmp/cmp"
)

func legacyGetCow(src, thoughts, eyes, tongue string) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	r := strings.NewReplacer(
		"\\\\", "\\",
		"\\@", "@",
		"\\$", "$",
		"$eyes", eyes,
		"${eyes}", eyes,
		"$tongue", tongue,
		"${tongue}", tongue,
		"$thoughts", thoughts,
		"${thoughts}", thoughts,
	)
	newsrc := r.Replace(src)
	separate := strings.Split(newsrc, "\n")
	mow := make([]string, 0, len(separate))
	for _, line := range separate {
		if strings.Contains(line, "$the_cow = <<EOC") || strings.HasPrefix(line, "##") {
			continue
		}
		if strings.HasPrefix(line, "EOC") {
			break
		}
		mow = append(mow, line)
	}
	return strings.Join(mow, "\n")
}

func TestAllBuiltinCows(t *testing.T) {
	for _, name := range CowsInBinary() {
		name := name
		t.Run(name, func(t *testing.T) {
			cow, err := New(Type(name))
			if err != nil {
				t.Fatalf("New(Type(%q)) error: %v", name, err)
			}
			got, err := cow.GetCow()
			if err != nil {
				t.Fatalf("GetCow() error for %q: %v", name, err)
			}
			raw, err := cow.typ.ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			want := legacyGetCow(string(raw), string(cow.thoughts), cow.eyes, cow.tongue)
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("diff for %q (-legacy +perl):\n%s", name, diff)
			}
		})
	}
}

func TestEvalCow_PerlFeatures(t *testing.T) {
	t.Run("pokemonsay style with binmode, ANSI escapes, and unicode codepoints", func(t *testing.T) {
		src := `binmode STDOUT, ":utf8";
$the_cow =<<EOC;
   $thoughts
    $thoughts
\e[49m\e[38;5;236m\N{U+2584}\N{U+2580}\e[39m
EOC
`
		got, err := evalCow(src, `\`, "oo", "  ")
		if err != nil {
			t.Fatalf("evalCow() error: %v", err)
		}
		want := "   \\\n    \\\n\x1b[49m\x1b[38;5;236m\u2584\u2580\x1b[39m"
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("(-want +got)\n%s", diff)
		}
	})

	t.Run("perl variables and expressions before heredoc", func(t *testing.T) {
		src := `$x = "\e[49m  ";
$t = "$thoughts ";
$a = "\e[48;5;236m  ";
$u = "\N{U+2584}" x 3;
$the_cow = <<EOC;
$t$x$a$u
($eyes) [$tongue]
EOC
`
		got, err := evalCow(src, "o", "^^", "U ")
		if err != nil {
			t.Fatalf("evalCow() error: %v", err)
		}
		want := "o \x1b[49m  \x1b[48;5;236m  \u2584\u2584\u2584\n(^^) [U ]"
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("(-want +got)\n%s", diff)
		}
	})

	t.Run("isolation between evaluations", func(t *testing.T) {
		src1 := `$leaked = "LEAKED";
$the_cow = <<EOC;
$leaked
EOC
`
		got1, err := evalCow(src1, `\`, "oo", "  ")
		if err != nil {
			t.Fatalf("evalCow(src1) error: %v", err)
		}
		if got1 != "LEAKED" {
			t.Fatalf("got1 = %q, want %q", got1, "LEAKED")
		}

		src2 := `$the_cow = <<EOC;
[$leaked]
EOC
`
		got2, err := evalCow(src2, `\`, "oo", "  ")
		if err != nil {
			t.Fatalf("evalCow(src2) error: %v", err)
		}
		if got2 != "[]" {
			t.Fatalf("got2 = %q, want %q (state leaked across evaluations)", got2, "[]")
		}
	})

	t.Run("syntax error returns error", func(t *testing.T) {
		_, err := evalCow(`$the_cow = <<EOC;`, `\`, "oo", "  ")
		if err == nil {
			t.Fatal("expected error for invalid perl cowfile, got nil")
		}
	})

	t.Run("non-scalar the_cow returns error", func(t *testing.T) {
		_, err := evalCow(`$the_cow = [];`, `\`, "oo", "  ")
		if err == nil {
			t.Fatal("expected error for non-scalar $the_cow, got nil")
		}
	})

	t.Run("fallback without clone", func(t *testing.T) {
		basePerlMu.Lock()
		prev := cloneUnsupported
		cloneUnsupported = true
		basePerlMu.Unlock()
		defer func() {
			basePerlMu.Lock()
			cloneUnsupported = prev
			basePerlMu.Unlock()
		}()

		got, err := evalCow("$the_cow = <<EOC;\n$thoughts $eyes $tongue\nEOC\n", `\`, "oo", "U ")
		if err != nil {
			t.Fatalf("evalCow() with cloneUnsupported error: %v", err)
		}
		if got != `\ oo U ` {
			t.Fatalf("got %q, want %q", got, `\ oo U `)
		}
	})

	t.Run("newPerlInstance script error", func(t *testing.T) {
		_, err := newPerlInstance(`die "boom";`)
		if err == nil {
			t.Fatal("expected error from newPerlInstance, got nil")
		}
	})

	t.Run("newPerlInstance constructor error", func(t *testing.T) {
		orig := newPerl
		newPerl = func(perl.Config) (*perl.Perl, error) {
			return nil, errors.New("init error")
		}
		defer func() { newPerl = orig }()

		if _, err := newPerlInstance(evalCowScript); err == nil {
			t.Fatal("expected error from newPerlInstance, got nil")
		}
	})

	t.Run("evalCow returns error when base interpreter failed to initialize", func(t *testing.T) {
		// Ensure basePerlOnce has already run before mutating basePerlErr.
		if _, err := getPerlInstance(); err != nil {
			t.Fatalf("unexpected setup error: %v", err)
		}
		origErr := basePerlErr
		basePerlErr = errors.New("base init error")
		defer func() { basePerlErr = origErr }()

		if _, err := evalCow(`$the_cow = "hi";`, `\`, "oo", "  "); err == nil {
			t.Fatal("expected error from evalCow, got nil")
		}
	})

	t.Run("GetCow missing cowfile returns error", func(t *testing.T) {
		cow, err := New()
		if err != nil {
			t.Fatal(err)
		}
		cow.typ = &CowFile{
			Name:         "does-not-exist",
			BasePath:     "cows",
			LocationType: InBinary,
		}
		if _, err := cow.GetCow(); err == nil {
			t.Fatal("expected error for missing cowfile, got nil")
		}
	})
}
