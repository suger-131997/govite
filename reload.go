package govite

import (
	"fmt"
	"net/http"
	"time"
)

// DevReloadHandler は開発モード用のライブリロード SSE エンドポイントを返します。
// Go サーバーが再起動するとブラウザ側の接続が切断され、自動的にリロードされます。
func DevReloadHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming not supported", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		fmt.Fprintf(w, "data: connected\n\n")
		flusher.Flush()

		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case <-ticker.C:
				fmt.Fprintf(w, ": heartbeat\n\n")
				flusher.Flush()
			}
		}
	})
}

func buildReloadScript(path string) string {
	return `<script>(function(){var c=false,e;function t(){e=new EventSource("` + path + `");e.onopen=function(){if(c){location.reload()}c=true};e.onerror=function(){e.close();setTimeout(t,500)}}addEventListener("pagehide",function(){if(e)e.close()});t()})()</script>`
}
