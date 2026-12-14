package desktop

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/chromedp/chromedp"
)

// ErrInvalidAppURL indicates that an app-window URL is not an absolute HTTP(S) URL.
var ErrInvalidAppURL = errors.New("invalid app-window URL")

// ValidateAppURL accepts absolute HTTP(S) URLs with a host and no surrounding whitespace.
func ValidateAppURL(raw string) error {
	if strings.TrimSpace(raw) != raw || raw == "" {
		return fmt.Errorf("%w: expected an absolute HTTP(S) URL", ErrInvalidAppURL)
	}
	u, err := url.Parse(raw)
	if err != nil || !u.IsAbs() || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("%w: expected an absolute HTTP(S) URL", ErrInvalidAppURL)
	}
	return nil
}

// OpenAppWindow opens url in a visible Chromium app window and waits until the
// window is closed or ctx is canceled. Chrome or Chromium must be installed and
// discoverable by chromedp (or configured through its standard environment
// mechanisms). Supported desktop platforms are Windows, macOS, and Linux.
func OpenAppWindow(ctx context.Context, rawURL string) error {
	return openAppWindow(ctx, rawURL, runChromiumAppWindow)
}

type appWindowRunner func(context.Context, string) error

func openAppWindow(ctx context.Context, rawURL string, run appWindowRunner) error {
	if ctx == nil {
		return errors.New("app-window context is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ValidateAppURL(rawURL); err != nil {
		return err
	}
	return run(ctx, rawURL)
}

func runChromiumAppWindow(ctx context.Context, rawURL string) error {
	allocCtx, cancelAllocator := chromedp.NewExecAllocator(ctx, append(chromedp.DefaultExecAllocatorOptions[:], chromedp.Flag("app", rawURL), chromedp.Flag("headless", false))...)
	defer cancelAllocator()
	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()

	if _, err := chromedp.Run(browserCtx, chromedp.Navigate(rawURL)); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("launch Chromium app window: %w", err)
	}
	closed, err := chromedp.Detached(browserCtx)
	if err != nil {
		return fmt.Errorf("observe Chromium app window: %w", err)
	}
	return waitForAppWindow(ctx, closed)
}

func waitForAppWindow(ctx context.Context, closed <-chan struct{}) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-closed:
		if err := ctx.Err(); err != nil {
			return err
		}
		return nil
	}
}
