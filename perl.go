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
	basePerlOnce     sync.Once
	basePerl         *perl.Perl
	basePerlErr      error
	basePerlMu       sync.Mutex
	cloneUnsupported bool
)

func newPerlInstance() (*perl.Perl, error) {
	p, err := perl.New(perl.Config{})
	if err != nil {
		return nil, err
	}
	res, err := p.Eval(context.Background(), evalCowScript)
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

func getPerlInstance() (*perl.Perl, error) {
	basePerlOnce.Do(func() {
		basePerl, basePerlErr = newPerlInstance()
	})
	if basePerlErr != nil {
		return nil, basePerlErr
	}
	basePerlMu.Lock()
	unsupported := cloneUnsupported
	if !unsupported {
		cloned, err := basePerl.Clone()
		if err == nil {
			basePerlMu.Unlock()
			return cloned, nil
		}
		if errors.Is(err, errors.ErrUnsupported) {
			cloneUnsupported = true
			unsupported = true
		} else {
			basePerlMu.Unlock()
			return nil, err
		}
	}
	basePerlMu.Unlock()
	if unsupported {
		return newPerlInstance()
	}
	return nil, nil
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
