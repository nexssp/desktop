package desktop

import (
	"context"
	"errors"
	"testing"
)

func TestValidateAppURL(t *testing.T) {
	for _, raw := range []string{"http://localhost:3000/", "https://example.com/path?q=1"} {
		if err := ValidateAppURL(raw); err != nil {
			t.Errorf("ValidateAppURL(%q) = %v", raw, err)
		}
	}
	for _, raw := range []string{"", " /relative", "/relative", "file:///tmp/index.html", "ftp://example.com", "http:", "http://", " http://example.com"} {
		if err := ValidateAppURL(raw); !errors.Is(err, ErrInvalidAppURL) {
			t.Errorf("ValidateAppURL(%q) = %v, want ErrInvalidAppURL", raw, err)
		}
	}
}

func TestOpenAppWindowValidatesBeforeRunner(t *testing.T) {
	called := false
	err := openAppWindow(context.Background(), "/relative", func(context.Context, string) error {
		called = true
		return nil
	})
	if !errors.Is(err, ErrInvalidAppURL) || called {
		t.Fatalf("error = %v, runner called = %v", err, called)
	}
}

func TestOpenAppWindowPropagatesContextAndCloseResult(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	called := false
	err := openAppWindow(ctx, "https://example.com", func(got context.Context, raw string) error {
		called = raw == "https://example.com"
		if err := got.Err(); err != nil {
			return err
		}
		cancel()
		return context.Canceled
	})
	if !called || !errors.Is(err, context.Canceled) {
		t.Fatalf("runner called = %v, error = %v", called, err)
	}
}

func TestWaitForAppWindowCloseOrCancellation(t *testing.T) {
	closed := make(chan struct{})
	close(closed)
	if err := waitForAppWindow(context.Background(), closed); err != nil {
		t.Fatalf("closed window error = %v, want nil", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := waitForAppWindow(ctx, make(chan struct{})); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context error = %v, want context.Canceled", err)
	}
}
