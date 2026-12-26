package typhon

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type countedReadCloser struct {
	io.Reader
	closes int
	err    error
}

func (c *countedReadCloser) Close() error {
	c.closes++
	return c.err
}

func TestDoneReaderClosesUnderlyingBodyOnce(t *testing.T) {
	for _, tc := range []struct {
		name   string
		length int64
	}{
		{"known length", 4}, {"unknown length", -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			closeErr := errors.New("close failed")
			body := &countedReadCloser{Reader: strings.NewReader("test"), err: closeErr}
			r := newDoneReader(body, tc.length)
			data, err := io.ReadAll(r)
			if err != nil || string(data) != "test" {
				t.Fatalf("read %q, %v", data, err)
			}
			select {
			case <-r.closed:
			default:
				t.Fatal("expected completion after reading the body")
			}
			if err := r.Close(); err != closeErr {
				t.Fatalf("Close returned %v, want %v", err, closeErr)
			}
			if body.closes != 1 {
				t.Fatalf("underlying Close called %d times, want 1", body.closes)
			}
		})
	}
}
