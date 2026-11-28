package cowsay

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
)

// Cow struct!!
type Cow struct {
	eyes            string
	tongue          string
	typ             *CowFile
	thoughts        rune
	thinking        bool
	ballonWidth     int
	disableWordWrap bool

	buf strings.Builder
}

// New returns pointer of Cow struct that made by options
func New(options ...Option) (*Cow, error) {
	cow := &Cow{
		eyes:     "oo",
		tongue:   "  ",
		thoughts: '\\',
		typ: &CowFile{
			Name:         "default",
			BasePath:     "cows",
			LocationType: InBinary,
		},
		ballonWidth: 40,
	}
	for _, o := range options {
		if err := o(cow); err != nil {
			return nil, err
		}
	}
	return cow, nil
}

// Say returns string that said by cow
func (cow *Cow) Say(phrase string) (string, error) {
	mow, err := cow.GetCow()
	if err != nil {
		return "", err
	}
	return cow.Balloon(phrase) + mow, nil
}

// Clone returns a copy of cow.
//
// If any options are specified, they will be reflected.
func (cow *Cow) Clone(options ...Option) (*Cow, error) {
	ret := new(Cow)
	*ret = *cow
	ret.buf.Reset()
	for _, o := range options {
		if err := o(ret); err != nil {
			return nil, err
		}
	}
	return ret, nil
}

// Option defined for Options
type Option func(*Cow) error

// Eyes specifies eyes
// The specified string will always be adjusted to be equal to two characters.
func Eyes(s string) Option {
	return func(c *Cow) error {
		c.eyes = adjustTo2Chars(s)
		return nil
	}
}

// Tongue specifies tongue
// The specified string will always be adjusted to be less than or equal to two characters.
func Tongue(s string) Option {
	return func(c *Cow) error {
		c.tongue = adjustTo2Chars(s)
		return nil
	}
}

func adjustTo2Chars(s string) string {
	if len(s) >= 2 {
		return s[:2]
	}
	if len(s) == 1 {
		return s + " "
	}
	return "  "
}

func containCows(target string) (*CowFile, error) {
	cowPaths, err := Cows()
	if err != nil {
		return nil, err
	}
	for _, cowPath := range cowPaths {
		cowfile, ok := cowPath.Lookup(target)
		if ok {
			return cowfile, nil
		}
	}
	return nil, nil
}

// NotFound is indicated not found the cowfile.
type NotFound struct {
	Cowfile string
}

var _ error = (*NotFound)(nil)

func (n *NotFound) Error() string {
	return fmt.Sprintf("not found %q cowfile", n.Cowfile)
}

func resolveCowFilePath(s string) (*CowFile, bool) {
	if info, err := os.Stat(s); err == nil && !info.IsDir() {
		name := strings.TrimSuffix(filepath.Base(s), ".cow")
		return &CowFile{
			Name:         name,
			BasePath:     filepath.Dir(s),
			LocationType: InDirectory,
		}, true
	}
	if !strings.HasSuffix(s, ".cow") {
		if info, err := os.Stat(s + ".cow"); err == nil && !info.IsDir() {
			return &CowFile{
				Name:         filepath.Base(s),
				BasePath:     filepath.Dir(s),
				LocationType: InDirectory,
			}, true
		}
	}
	return nil, false
}

// Type specify name or path of the cowfile
func Type(s string) Option {
	if s == "" {
		s = "default"
	}
	return func(c *Cow) error {
		if strings.ContainsRune(s, '/') || strings.ContainsRune(s, os.PathSeparator) {
			if cowfile, ok := resolveCowFilePath(s); ok {
				c.typ = cowfile
				return nil
			}
			return &NotFound{Cowfile: s}
		}
		cowfile, err := containCows(s)
		if err != nil {
			return err
		}
		if cowfile != nil {
			c.typ = cowfile
			return nil
		}
		if cowfile, ok := resolveCowFilePath(s); ok {
			c.typ = cowfile
			return nil
		}
		return &NotFound{Cowfile: s}
	}
}

// Thinking enables thinking mode
func Thinking() Option {
	return func(c *Cow) error {
		c.thinking = true
		return nil
	}
}

// Thoughts Thoughts allows you to specify
// the rune that will be drawn between
// the speech bubbles and the cow
func Thoughts(thoughts rune) Option {
	return func(c *Cow) error {
		c.thoughts = thoughts
		return nil
	}
}

// Random specifies something .cow from cows directory
func Random() Option {
	pick, err := pickCow()
	return func(c *Cow) error {
		if err != nil {
			return err
		}
		c.typ = pick
		return nil
	}
}

func pickCow() (*CowFile, error) {
	cowPaths, err := Cows()
	if err != nil {
		return nil, err
	}
	cowPath := cowPaths[rand.IntN(len(cowPaths))]

	n := len(cowPath.CowFiles)
	cowfile := cowPath.CowFiles[rand.IntN(n)]
	return &CowFile{
		Name:         cowfile,
		BasePath:     cowPath.Name,
		LocationType: cowPath.LocationType,
	}, nil
}

// BallonWidth specifies ballon size
func BallonWidth(size uint) Option {
	return func(c *Cow) error {
		c.ballonWidth = int(size)
		return nil
	}
}

// DisableWordWrap disables word wrap.
// Ignoring width of the ballon.
func DisableWordWrap() Option {
	return func(c *Cow) error {
		c.disableWordWrap = true
		return nil
	}
}
