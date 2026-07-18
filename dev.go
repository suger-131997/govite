package govite

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"reflect"
)

// Dev は開発モードの共通設定を保持し、エントリーポイント生成・レンダラー・ライブリロードを提供します。
type Dev struct {
	workdir    string
	viteServer string
	reloadPath string
}

// DevOption は [NewDev] の動作をカスタマイズするオプションです。
type DevOption func(*Dev)

// WithWorkdir はエントリーポイントファイルの出力先ディレクトリを変更します。
// デフォルトは "tmp/govite" です。
func WithWorkdir(dir string) DevOption {
	return func(d *Dev) {
		d.workdir = dir
	}
}

// WithViteServer は Vite 開発サーバーの URL を変更します。
// デフォルトは "http://localhost:5173" です。
func WithViteServer(url string) DevOption {
	return func(d *Dev) {
		d.viteServer = url
	}
}

// WithReloadPath はライブリロード用 SSE エンドポイントのパスを変更します。
// デフォルトは "/__govite/reload" です。
// [Dev.ReloadHandler] をマウントするパスと一致させてください。
func WithReloadPath(path string) DevOption {
	return func(d *Dev) {
		d.reloadPath = path
	}
}

// NewDev は開発モードの設定を生成します。
// workdir の初期化（削除と再作成）を行います。
func NewDev(opts ...DevOption) (*Dev, error) {
	d := &Dev{
		workdir:    "tmp/govite",
		viteServer: "http://localhost:5173",
		reloadPath: defaultReloadPath,
	}
	for _, opt := range opts {
		opt(d)
	}

	if err := os.RemoveAll(d.workdir); err != nil {
		return nil, fmt.Errorf("failed to clean workdir: %w", err)
	}
	if err := os.MkdirAll(d.workdir, os.ModePerm); err != nil {
		return nil, fmt.Errorf("failed to create workdir: %w", err)
	}

	return d, nil
}

// Workdir はエントリーポイントファイルの出力先ディレクトリを返します。
func (d *Dev) Workdir() string {
	return d.workdir
}

// NewEntryPointGenerator は Dev の workdir を使用して新しい [EntryPointGenerator] を生成します。
func (d *Dev) NewEntryPointGenerator(entryPointTmpl string) *EntryPointGenerator {
	return newEntryPointGenerator(d.workdir, entryPointTmpl)
}

// WithRenderCreator は開発モードのレンダラーファクトリーを ctx に付与します。
// htmlTemplate はページの骨格となる Go HTML テンプレート、defaultTitle はデフォルトのページタイトルです。
func (d *Dev) WithRenderCreator(ctx context.Context, htmlTemplate, defaultTitle string) (context.Context, error) {
	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		return nil, err
	}

	return context.WithValue(ctx, renderCreatorContextKey{}, newDevRendererCreator(tmpl, defaultTitle, d.viteServer, d.workdir, d.reloadPath)), nil
}

// ReloadHandler は開発モード用のライブリロード SSE エンドポイントを返します。
// Go サーバーが再起動するとブラウザ側の接続が切断され、自動的にリロードされます。
func (d *Dev) ReloadHandler() http.Handler {
	return devReloadHandler()
}

type devRenderer struct {
	entryPoint   string
	htmlTemplate *template.Template
	defaultTitle string

	viteServer   string
	workdir      string
	reloadScript string
}

type devRendererData struct {
	AppProps     template.JS
	Title        string
	ViteServer   string
	Workdir      string
	EntryPoint   string
	ReloadScript template.HTML
}

func newDevRendererCreator(htmlTemplate *template.Template, defaultTitle, viteServer, workdir, reloadPath string) func(ctx context.Context, handler pageHandler) (Renderer, error) {
	return func(ctx context.Context, handler pageHandler) (Renderer, error) {
		entryPointGenerator, err := EntryPointGeneratorFromContext(ctx)
		if err != nil {
			return nil, err
		}

		err = entryPointGenerator.Generate(handler.EntryPoint())
		if err != nil {
			return nil, err
		}

		propsTypeGenerator, err := PropsTypeDefGeneratorFromContext(ctx)
		if err != nil {
			return nil, err
		}

		pt := reflect.TypeOf(handler)
		m, ok := pt.MethodByName("DescribeProps")
		if !ok {
			return nil, fmt.Errorf("page handler %T does not implement DescribeProps method", handler)
		}

		propsTypeGenerator.RegisterPropsType(m.Type.In(1))

		return &devRenderer{
			entryPoint:   handler.EntryPoint(),
			htmlTemplate: htmlTemplate,
			defaultTitle: defaultTitle,
			viteServer:   viteServer,
			workdir:      workdir,
			reloadScript: buildReloadScript(reloadPath),
		}, nil
	}
}

func (r *devRenderer) Render(ctx context.Context, props any) ([]byte, error) {
	propsJSON, err := json.Marshal(props)
	if err != nil {
		return nil, err
	}

	title, ok := TitleFromContext(ctx)
	if !ok {
		title = r.defaultTitle
	}

	data := devRendererData{
		AppProps:     template.JS(propsJSON),
		Title:        title,
		ViteServer:   r.viteServer,
		Workdir:      r.workdir,
		EntryPoint:   r.entryPoint,
		ReloadScript: template.HTML(r.reloadScript),
	}

	var buf bytes.Buffer
	if err := r.htmlTemplate.Execute(&buf, data); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
