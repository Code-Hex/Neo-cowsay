package cowsay

import (
	"context"
	"errors"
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
	newPerl          = perl.New
	basePerlOnce     sync.Once
	basePerl         *perl.Perl
	basePerlErr      error
	basePerlMu       sync.Mutex
	cloneUnsupported bool
)

func newPerlInstance(script string) (*perl.Perl, error) {
	p, err := newPerl(perl.Config{})
	if err != nil {
		return nil, err
	}
	res, err := p.Eval(context.Background(), script)
	if err != nil {
		_ = p.Close()
		return nil, err
	}
	if res.Error != nil {
		_ = p.Close()
		return nil, res.Error
	}
	return p, nil
}

func cloneBasePerl() (*perl.Perl, error) {
	basePerlMu.Lock()
	defer basePerlMu.Unlock()
	if cloneUnsupported {
		return nil, errors.ErrUnsupported
	}
	p, err := basePerl.Clone()
	if errors.Is(err, errors.ErrUnsupported) {
		cloneUnsupported = true
	}
	return p, err
}

func getPerlInstance() (*perl.Perl, error) {
	basePerlOnce.Do(func() {
		basePerl, basePerlErr = newPerlInstance(evalCowScript)
	})
	if basePerlErr != nil {
		return nil, basePerlErr
	}
	p, err := cloneBasePerl()
	if errors.Is(err, errors.ErrUnsupported) {
		return newPerlInstance(evalCowScript)
	}
	return p, err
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
	s, err := perl.As[perl.ScalarValue](vals[0])
	if err != nil {
		return "", fmt.Errorf("unexpected cowfile return value: %w", err)
	}
	// Perl heredocs include a trailing newline; strip the single trailing
	// newline to match GetCow's existing output format.
	return strings.TrimSuffix(s.String(), "\n"), nil
}
