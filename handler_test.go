package govite

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// fakeRendererFactory is a test double for [RendererFactory].
type fakeRendererFactory struct {
	createErr error
	renderer  *fakeRenderer

	// gotHandler records the handler passed to Create for assertions.
	gotHandler PageHandlerInfo
}

func (f *fakeRendererFactory) Create(handler PageHandlerInfo) (Renderer, error) {
	f.gotHandler = handler
	if f.createErr != nil {
		return nil, f.createErr
	}
	return f.renderer, nil
}

// fakeRenderer is a test double for [Renderer].
type fakeRenderer struct {
	body      []byte
	renderErr error

	called   bool
	gotProps any
	gotDoc   *Document
}

func (f *fakeRenderer) Render(props any, doc *Document) ([]byte, error) {
	f.called = true
	f.gotProps = props
	f.gotDoc = doc
	if f.renderErr != nil {
		return nil, f.renderErr
	}
	return f.body, nil
}

// failingResponseWriter wraps [httptest.ResponseRecorder] and makes Write fail.
type failingResponseWriter struct {
	*httptest.ResponseRecorder
	writeErr error
}

func (w *failingResponseWriter) Write([]byte) (int, error) {
	return 0, w.writeErr
}

type testProps struct {
	Message string `json:"message"`
}

type testInput struct {
	ID int `path:"id"`
}

// TestPageHandlerInfo は [PageHandler] のアクセサ（[PageHandlerInfo] としての振る舞い）だけを
// HTTP や RendererFactory を介さずに検証します。
func TestPageHandlerInfo(t *testing.T) {
	h := NewPageHandler(PageHandlerConfig[testInput, testProps]{
		EntryPoint: "page/index.tsx",
		HandleFunc: func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error) {
			return testProps{}, nil
		},
	})

	if got, want := h.EntryPoint(), "page/index.tsx"; got != want {
		t.Errorf("EntryPoint() = %q, want %q", got, want)
	}
	if got, want := h.PropsType(), reflect.TypeFor[testProps](); got != want {
		t.Errorf("PropsType() = %v, want %v", got, want)
	}
	if got, want := h.InputType(), reflect.TypeFor[testInput](); got != want {
		t.Errorf("InputType() = %v, want %v", got, want)
	}
}

// TestHandler は [HandlerFactory.Handler] が返す [http.HandlerFunc] の、
// 1リクエストに対する分岐（正常系・redirect・各種エラー）をテーブル駆動で検証します。
func TestHandler(t *testing.T) {
	tests := []struct {
		name string

		renderBody []byte
		renderErr  error
		handleFunc func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error)

		configureRequest func(r *http.Request)
		writeErr         error
		noOnError        bool

		wantStatus           int
		wantContentType      string
		wantBody             string
		wantLocation         string
		wantHandleFuncCalled bool
		wantRenderCalled     bool
		wantOnErrorCalled    bool
		wantOnErrorMsg       string
	}{
		{
			name:       "success",
			renderBody: []byte("<html>ok</html>"),
			handleFunc: func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error) {
				return testProps{Message: "hello"}, nil
			},
			wantStatus:           http.StatusOK,
			wantContentType:      "text/html",
			wantBody:             "<html>ok</html>",
			wantHandleFuncCalled: true,
			wantRenderCalled:     true,
		},
		{
			name: "res.SetStatusCode changes the status code",
			handleFunc: func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error) {
				res.SetStatusCode(http.StatusTeapot)
				return testProps{}, nil
			},
			wantStatus:           http.StatusTeapot,
			wantHandleFuncCalled: true,
			wantRenderCalled:     true,
		},
		{
			name: "res.Redirect skips rendering",
			handleFunc: func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error) {
				res.Redirect("/login", http.StatusFound)
				return testProps{}, nil
			},
			wantStatus:           http.StatusFound,
			wantLocation:         "/login",
			wantHandleFuncCalled: true,
			wantRenderCalled:     false,
		},
		{
			name: "input decode failure returns 400 without calling HandleFunc",
			handleFunc: func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error) {
				return testProps{}, nil
			},
			configureRequest:     func(r *http.Request) { r.SetPathValue("id", "not-a-number") },
			wantStatus:           http.StatusBadRequest,
			wantHandleFuncCalled: false,
			wantRenderCalled:     false,
			wantOnErrorCalled:    true,
		},
		{
			name: "HandleFunc error returns 500 without rendering",
			handleFunc: func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error) {
				return testProps{}, errors.New("handleFunc failed")
			},
			wantStatus:           http.StatusInternalServerError,
			wantHandleFuncCalled: true,
			wantRenderCalled:     false,
			wantOnErrorCalled:    true,
			wantOnErrorMsg:       "handleFunc failed",
		},
		{
			name:      "render error returns 500",
			renderErr: errors.New("render failed"),
			handleFunc: func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error) {
				return testProps{}, nil
			},
			wantStatus:           http.StatusInternalServerError,
			wantHandleFuncCalled: true,
			wantRenderCalled:     true,
			wantOnErrorCalled:    true,
			wantOnErrorMsg:       "render failed",
		},
		{
			name:       "write failure still reports onError",
			renderBody: []byte("ok"),
			handleFunc: func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error) {
				return testProps{}, nil
			},
			writeErr:             errors.New("write failed"),
			wantStatus:           http.StatusOK, // headers are written before Write is attempted
			wantHandleFuncCalled: true,
			wantRenderCalled:     true,
			wantOnErrorCalled:    true,
			wantOnErrorMsg:       "write failed",
		},
		{
			name: "onError unset does not panic",
			handleFunc: func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error) {
				return testProps{}, errors.New("boom")
			},
			noOnError:            true,
			wantStatus:           http.StatusInternalServerError,
			wantHandleFuncCalled: true,
			wantRenderCalled:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			renderer := &fakeRenderer{body: tt.renderBody, renderErr: tt.renderErr}
			hf := NewHandlerFactory(&fakeRendererFactory{renderer: renderer})

			var onErrCalled bool
			var onErrErr error
			if !tt.noOnError {
				hf.SetOnError(func(err error) {
					onErrCalled = true
					onErrErr = err
				})
			}

			var handleFuncCalled bool
			h := NewPageHandler(PageHandlerConfig[testInput, testProps]{
				HandleFunc: func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error) {
					handleFuncCalled = true
					return tt.handleFunc(ctx, in, res, doc)
				},
			})
			handlerFunc := hf.Handler(h)

			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.configureRequest != nil {
				tt.configureRequest(r)
			}

			rec := httptest.NewRecorder()
			var w http.ResponseWriter = rec
			if tt.writeErr != nil {
				w = &failingResponseWriter{ResponseRecorder: rec, writeErr: tt.writeErr}
			}

			handlerFunc(w, r)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantContentType != "" {
				if got := rec.Header().Get("Content-Type"); got != tt.wantContentType {
					t.Errorf("Content-Type = %q, want %q", got, tt.wantContentType)
				}
			}
			if tt.wantBody != "" {
				if got := rec.Body.String(); got != tt.wantBody {
					t.Errorf("body = %q, want %q", got, tt.wantBody)
				}
			}
			if tt.wantLocation != "" {
				if got := rec.Header().Get("Location"); got != tt.wantLocation {
					t.Errorf("Location = %q, want %q", got, tt.wantLocation)
				}
			}
			if handleFuncCalled != tt.wantHandleFuncCalled {
				t.Errorf("HandleFunc called = %v, want %v", handleFuncCalled, tt.wantHandleFuncCalled)
			}
			if renderer.called != tt.wantRenderCalled {
				t.Errorf("Render called = %v, want %v", renderer.called, tt.wantRenderCalled)
			}
			if onErrCalled != tt.wantOnErrorCalled {
				t.Errorf("onError called = %v, want %v", onErrCalled, tt.wantOnErrorCalled)
			}
			if tt.wantOnErrorMsg != "" {
				if onErrErr == nil {
					t.Errorf("onError got = nil, want error with message %q", tt.wantOnErrorMsg)
				} else if got := onErrErr.Error(); got != tt.wantOnErrorMsg {
					t.Errorf("onError message = %q, want %q", got, tt.wantOnErrorMsg)
				}
			}
		})
	}
}

// TestHandlerCreateUsesPageHandlerInfo は RendererFactory.Create に渡される
// PageHandlerInfo が PageHandler 自身の EntryPoint/PropsType/InputType と一致することを検証します。
func TestHandlerCreateUsesPageHandlerInfo(t *testing.T) {
	rf := &fakeRendererFactory{renderer: &fakeRenderer{}}
	hf := NewHandlerFactory(rf)

	h := NewPageHandler(PageHandlerConfig[testInput, testProps]{
		EntryPoint: "page/index.tsx",
		HandleFunc: func(ctx context.Context, in testInput, res *Response, doc *Document) (testProps, error) {
			return testProps{}, nil
		},
	})
	hf.Handler(h)

	if rf.gotHandler == nil {
		t.Fatal("RendererFactory.Create was not called")
	}
	if got, want := rf.gotHandler.EntryPoint(), h.EntryPoint(); got != want {
		t.Errorf("Create() got EntryPoint() = %q, want %q", got, want)
	}
	if got, want := rf.gotHandler.PropsType(), h.PropsType(); got != want {
		t.Errorf("Create() got PropsType() = %v, want %v", got, want)
	}
	if got, want := rf.gotHandler.InputType(), h.InputType(); got != want {
		t.Errorf("Create() got InputType() = %v, want %v", got, want)
	}
}

// TestHandlerPassesPropsAndHeadToRenderer は HandleFunc が返した props と、
// HandleFunc が書き換えた Document が、そのまま Renderer.Render に渡されることを検証します。
func TestHandlerPassesPropsAndHeadToRenderer(t *testing.T) {
	renderer := &fakeRenderer{}
	hf := NewHandlerFactory(&fakeRendererFactory{renderer: renderer})

	wantProps := testProps{Message: "hello"}
	h := NewPageHandler(PageHandlerConfig[struct{}, testProps]{
		HandleFunc: func(ctx context.Context, in struct{}, res *Response, doc *Document) (testProps, error) {
			doc.SetTitle("hi")
			return wantProps, nil
		},
	})

	hf.Handler(h)(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	if !renderer.called {
		t.Fatal("Renderer.Render was not called")
	}
	if renderer.gotProps != wantProps {
		t.Errorf("Render() got props = %v, want %v", renderer.gotProps, wantProps)
	}
	if title, ok := renderer.gotDoc.Title(); !ok || title != "hi" {
		t.Errorf("Render() got doc.Title() = (%q, %v), want (%q, true)", title, ok, "hi")
	}
}

func TestHandlerCreateErrorPanics(t *testing.T) {
	hf := NewHandlerFactory(&fakeRendererFactory{createErr: errors.New("boom")})

	h := NewPageHandler(PageHandlerConfig[struct{}, testProps]{
		HandleFunc: func(ctx context.Context, in struct{}, res *Response, doc *Document) (testProps, error) {
			return testProps{}, nil
		},
	})

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected Handler() to panic when RendererFactory.Create fails")
		}
	}()
	hf.Handler(h)
}
