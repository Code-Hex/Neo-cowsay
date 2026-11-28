package cowsay

import (
	"context"
	"fmt"
	"strings"
	"sync"

	perl "github.com/goccy/go-perl"
)

const evalCowScript = `
sub __cowsay_eval {
    our ($thoughts, $eyes, $tongue, $the_cow);
    my ($src, $th, $ey, $to) = @_;
    $thoughts = $th;
    $eyes = $ey;
    $tongue = $to;
    $the_cow = '';
    eval $src;
    die $@ if $@;
    return $the_cow;
}
1;
`

var (
	basePerlOnce sync.Once
	basePerl     *perl.Perl
	basePerlErr  error
	basePerlMu   sync.Mutex
)

func getPerlInstance() (*perl.Perl, error) {
	basePerlOnce.Do(func() {
		p, err := perl.New(perl.Config{})
		if err != nil {
			basePerlErr = err
			return
		}
		res, err := p.Eval(context.Background(), evalCowScript)
		if err != nil {
			_ = p.Close()
			basePerlErr = err
			return
		}
		if res.Error != nil {
			_ = p.Close()
			basePerlErr = res.Error
			return
		}
		basePerl = p
	})
	if basePerlErr != nil {
		return nil, basePerlErr
	}
	basePerlMu.Lock()
	defer basePerlMu.Unlock()
	return basePerl.Clone()
}

func evalCow(src string, thoughts, eyes, tongue string) (string, error) {
	p, err := getPerlInstance()
	if err != nil {
		return "", fmt.Errorf("failed to initialize perl interpreter: %w", err)
	}
	defer p.Close()

	// Normalize CRLF to LF so Perl heredoc terminators work on Windows checkouts.
	normalized := strings.ReplaceAll(src, "\r\n", "\n")

	vals, err := p.Call(
		context.Background(),
		"__cowsay_eval",
		perl.ValueOf(normalized),
		perl.ValueOf(thoughts),
		perl.ValueOf(eyes),
		perl.ValueOf(tongue),
	)
	if err != nil {
		return "", fmt.Errorf("failed to evaluate cowfile: %w", err)
	}
	if len(vals) == 0 {
		return "", nil
	}
	s, err := perl.As[perl.ScalarValue](vals[0])
	if err != nil {
		return "", fmt.Errorf("unexpected cowfile return value: %w", err)
	}
	// Perl heredocs include a trailing newline; strip the single trailing
	// newline to match GetCow's existing output format.
	return strings.TrimSuffix(s.String(), "\n"), nil
}
