package filestore

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// sink is an Output that counts what a test needs to see and fails where it is told to.
type sink struct {
	bytes.Buffer
	max                           int
	writeErr, commitErr, stuckErr error
	committed, discarded          bool
}

func (s *sink) Write(p []byte) (int, error) {
	if s.writeErr != nil && s.Len() > 0 {
		return 0, s.writeErr
	}
	if s.max > 0 && len(p) > s.max {
		p = p[:s.max]
	}
	return s.Buffer.Write(p)
}
func (s *sink) Commit() error  { s.committed = s.commitErr == nil; return s.commitErr }
func (s *sink) Discard() error { s.discarded = true; return s.stuckErr }

func TestPut_WritesAllOrNothing(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789abcdef"), 262144/16)
	broken := errors.New("disk full")
	for name, tc := range map[string]struct {
		out *sink
		// live says yes this many times; -1 is always.
		live int
		want error
		code apperror.Code
	}{
		"whole":                  {out: &sink{}, live: -1},
		"short writes":           {out: &sink{max: 1000}, live: -1},
		"never live":             {out: &sink{}, want: context.Canceled},
		"stopped half way":       {out: &sink{}, live: 3, want: context.Canceled},
		"stopped before the end": {out: &sink{}, live: 16, want: context.Canceled},
		"write fails":            {out: &sink{writeErr: broken}, live: -1, code: apperror.DownloadFailed},
		"close fails":            {out: &sink{commitErr: broken}, live: -1, code: apperror.DownloadFailed},
		"stopped and stuck":      {out: &sink{stuckErr: broken}, live: 3, code: apperror.DownloadUncertain},
		"fails and stuck":        {out: &sink{writeErr: broken, stuckErr: broken}, live: -1, code: apperror.DownloadUncertain},
	} {
		t.Run(name, func(t *testing.T) {
			asked := 0
			err := Put(tc.out, data, func() bool { asked++; return tc.live < 0 || asked <= tc.live })
			switch {
			case tc.want != nil && !errors.Is(err, tc.want), tc.code != "" && !apperror.Is(err, tc.code), tc.want == nil && tc.code == "" && err != nil:
				t.Fatalf("got %v", err)
			}
			if done := err == nil; tc.out.committed != done || tc.out.discarded == done {
				t.Errorf("committed %v, discarded %v after %v", tc.out.committed, tc.out.discarded, err)
			}
			if err == nil && !bytes.Equal(tc.out.Bytes(), data) {
				t.Errorf("%d bytes written, not the same as the %d given", tc.out.Len(), len(data))
			}
			if tc.live == 0 && tc.out.Len() > 0 {
				t.Error("a stopped download wrote its first byte")
			}
		})
	}
}

func TestSafeName(t *testing.T) {
	for _, name := range []string{"id_rsa", "key.pem", ".env", "Résumé 演示.txt", "🗝 key", "a..b", "com", "console.log", "COM10", "lpt.txt", "nullable", strings.Repeat("a", 255)} {
		if !SafeName(name) {
			t.Errorf("%q is refused", name)
		}
	}
	for _, name := range []string{
		"", ".", "..", "a/b", `a\b`, "/a", `C:\a`, "a:b", "a:$DATA", "a\x00b", "a\nb", "a\x7f", "a.", "a ", " a", "a?", "a*", "<a>", `"a"`, "a|b",
		"CON", "con", "nul.txt", "Aux.tar.gz", "COM1", "com¹.txt", "LPT9.key", "NUL .txt", "CONIN$",
		"a\u202egnp.exe", "\u2066a", "\ufeffa", "a\u2028b", "bad\xffname", strings.Repeat("a", 256),
	} {
		if SafeName(name) {
			t.Errorf("%q is allowed", name)
		}
	}
}

func TestOfVault(t *testing.T) {
	for _, name := range []string{"Pwd.sandi", "pwd.SANDI", "Pwd.sandi.bak", "Pwd.sandi.tmp", ".Pwd.sandi.tmp-0a1b", "Pwd.sandi.pre-v2-20261230.bak"} {
		if !ofVault(name, "Pwd.sandi") {
			t.Errorf("%q is not taken as the vault's", name)
		}
	}
	for _, name := range []string{"Pwd.sandi2", "Pwd", "key.pem", "x.Pwd.sandi"} {
		if ofVault(name, "Pwd.sandi") {
			t.Errorf("%q is taken as the vault's", name)
		}
	}
}

// trickle gives one piece per read and then end.
type trickle struct {
	pieces [][]byte
	end    error
}

func (r *trickle) Read(p []byte) (int, error) {
	if len(r.pieces) == 0 {
		return 0, r.end
	}
	n := copy(p, r.pieces[0])
	r.pieces[0] = r.pieces[0][n:]
	if len(r.pieces[0]) == 0 {
		r.pieces = r.pieces[1:]
	}
	return n, nil
}

func TestReadWhole(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stopped, stop := context.WithCancel(ctx)
	stop()
	defer cancel()
	for name, tc := range map[string]struct {
		ctx    context.Context
		pieces []string
		end    error
		want   string
		code   apperror.Code
		stop   bool
	}{
		"one byte":             {pieces: []string{"a"}, end: io.EOF, want: "a"},
		"short reads":          {pieces: []string{"ab", "", "c", "", "", "d"}, end: io.EOF, want: "abcd"},
		"exactly the limit":    {pieces: []string{"abcdefgh"}, end: io.EOF, want: "abcdefgh"},
		"one byte over":        {pieces: []string{"abcdefghi"}, end: io.EOF, code: apperror.EntrySecretTooLarge},
		"over and never ends":  {pieces: []string{"abcdefgh", "ijklmnop"}, code: apperror.EntrySecretTooLarge},
		"empty":                {end: io.EOF, code: apperror.EntrySecretRequired},
		"breaks off":           {pieces: []string{"abc"}, end: io.ErrUnexpectedEOF, code: apperror.EntryFileUnreadable},
		"read error":           {pieces: []string{"abc"}, end: errors.New("gone"), code: apperror.EntryFileUnreadable},
		"never gives anything": {end: nil, code: apperror.EntryFileUnreadable},
		"stopped":              {ctx: stopped, pieces: []string{"abc"}, end: io.EOF, stop: true},
	} {
		t.Run(name, func(t *testing.T) {
			r := &trickle{end: tc.end}
			for _, p := range tc.pieces {
				r.pieces = append(r.pieces, []byte(p))
			}
			use := ctx
			if tc.ctx != nil {
				use = tc.ctx
			}
			got, err := readWhole(use, r, 8)
			if string(got) != tc.want || tc.code != "" && !apperror.Is(err, tc.code) || tc.stop && !errors.Is(err, context.Canceled) || tc.want != "" && err != nil {
				t.Errorf("got %q, %v", got, err)
			}
		})
	}
}
