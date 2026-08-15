package dev

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestReloadHandler(t *testing.T) {
	t.Run("sends the initial SSE event and exits on context cancellation", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			r := httptest.NewRequest(http.MethodGet, "/__govite/reload", nil).WithContext(ctx)
			rec := httptest.NewRecorder()

			done := make(chan struct{})
			go func() {
				ReloadHandler().ServeHTTP(rec, r)
				close(done)
			}()

			// ハンドラーが最初の SSE イベントを送出し、select で durably block するまで待つ。
			synctest.Wait()

			if got, want := rec.Header().Get("Content-Type"), "text/event-stream"; got != want {
				t.Errorf("Content-Type = %q, want %q", got, want)
			}
			if got, want := rec.Header().Get("Cache-Control"), "no-cache"; got != want {
				t.Errorf("Cache-Control = %q, want %q", got, want)
			}
			if got, want := rec.Header().Get("Connection"), "keep-alive"; got != want {
				t.Errorf("Connection = %q, want %q", got, want)
			}
			if got, want := rec.Body.String(), "data: connected\n\n"; got != want {
				t.Errorf("body = %q, want %q", got, want)
			}

			cancel()
			synctest.Wait()

			select {
			case <-done:
			default:
				t.Fatal("ReloadHandler did not return after context cancellation")
			}
		})
	})

	t.Run("sends a heartbeat after the ticker interval elapses", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			r := httptest.NewRequest(http.MethodGet, "/__govite/reload", nil).WithContext(ctx)
			rec := httptest.NewRecorder()

			go func() {
				ReloadHandler().ServeHTTP(rec, r)
			}()

			// ハンドラーが最初の SSE イベントを送出し、select で durably block するまで待つ。
			// ここでは rec.Body を読まない — heartbeat 送出前後で同じ rec.Body を
			// またいで2回読むと、synctest.Wait() が保証する実行順序を race detector
			// (`go test -race`) が happens-before として認識できず、誤って data race
			// として検出されることがある（既知の未解決issue:
			// https://github.com/golang/go/issues/74352）。そのため「即読むケース」は
			// 上のサブテストに任せ、このサブテストでは heartbeat 送出後に rec.Body を
			// 一度だけ読む。
			synctest.Wait()

			// 仮想時計を heartbeat の間隔ぶん進める。time.Sleep 自体は「仮想時計が
			// その時刻に達した」時点で返るだけで、同じ時刻に起床する他の goroutine
			// （ここでは ticker.C を受け取る ReloadHandler 側）の実行完了までは
			// 保証しない。synctest.Wait() を続けて呼び、ハンドラーが heartbeat を
			// 書き込んで再び select で durably block するまで待ってから rec.Body を
			// 読むことで、rec.Body への書き込みと読み出しの競合を防ぐ。
			time.Sleep(30 * time.Second)
			synctest.Wait()

			if got, want := rec.Body.String(), "data: connected\n\n: heartbeat\n\n"; got != want {
				t.Errorf("body after heartbeat = %q, want %q", got, want)
			}
		})
	})

	t.Run("writer without Flusher support returns 500", func(t *testing.T) {
		w := &nonFlushingResponseWriter{}
		r := httptest.NewRequest(http.MethodGet, "/__govite/reload", nil)

		ReloadHandler().ServeHTTP(w, r)

		if w.status != http.StatusInternalServerError {
			t.Errorf("status = %d, want %d", w.status, http.StatusInternalServerError)
		}
	})
}

// nonFlushingResponseWriter is a minimal [http.ResponseWriter] that does not implement
// [http.Flusher], used to exercise ReloadHandler's "streaming not supported" branch.
type nonFlushingResponseWriter struct {
	header http.Header
	status int
}

func (w *nonFlushingResponseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *nonFlushingResponseWriter) Write(b []byte) (int, error) {
	return len(b), nil
}

func (w *nonFlushingResponseWriter) WriteHeader(status int) {
	w.status = status
}

func TestBuildReloadScript(t *testing.T) {
	got := buildReloadScript("/__govite/reload")

	if !strings.HasPrefix(got, "<script>") || !strings.HasSuffix(got, "</script>") {
		t.Errorf("buildReloadScript() = %q, want wrapped in <script>...</script>", got)
	}
	if !strings.Contains(got, `new EventSource("/__govite/reload")`) {
		t.Errorf("buildReloadScript() = %q, want to contain the reload path", got)
	}
}
