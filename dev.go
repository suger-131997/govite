package govite

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"reflect"
)

// DevOption は [Dev] の動作をカスタマイズするオプションです。
type DevOption func(*devConfig)

type devConfig struct {
	workdir    string
	viteServer string
	reloadPath string
}

// WithWorkdir はエントリーポイントファイルの出力先ディレクトリを変更します。
// デフォルトは "tmp/govite" です。
func WithWorkdir(dir string) DevOption {
	return func(c *devConfig) {
		c.workdir = dir
	}
}

// WithViteServer は Vite 開発サーバーの URL を変更します。
// デフォルトは "http://localhost:5173" です。
func WithViteServer(url string) DevOption {
	return func(c *devConfig) {
		c.viteServer = url
	}
}

// WithReloadPath はライブリロード用 SSE エンドポイントのパスを変更します。
// デフォルトは "/__govite/reload" です。
// [DevReloadHandler] をマウントするパスと一致させてください。
func WithReloadPath(path string) DevOption {
	return func(c *devConfig) {
		c.reloadPath = path
	}
}

// Dev は開発モードの [HandlerFactory]、[EntryPointGenerator]、[PropsTypeDefGenerator] を生成します。
// workdir の初期化（削除と再作成）を行い、HTML テンプレートをパースしてレンダラーを構成します。
func Dev(
	entryPointTmpl string,
	htmlTemplate, defaultTitle string,
	opts ...DevOption,
) (*HandlerFactory, *EntryPointGenerator, *PropsTypeDefGenerator, error) {
	cfg := &devConfig{
		workdir:    "tmp/govite",
		viteServer: "http://localhost:5173",
		reloadPath: "/__govite/reload",
	}
	for _, opt := range opts {
		opt(cfg)
	}

	if err := os.RemoveAll(cfg.workdir); err != nil {
		return nil, nil, nil, fmt.Errorf("failed to clean workdir: %w", err)
	}
	if err := os.MkdirAll(cfg.workdir, os.ModePerm); err != nil {
		return nil, nil, nil, fmt.Errorf("failed to create workdir: %w", err)
	}

	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		return nil, nil, nil, err
	}

	entryPointGen := newEntryPointGenerator(cfg.workdir, entryPointTmpl)
	propsTypeDefGen := newPropsTypeDefGenerator()

	hf := &HandlerFactory{
		rendererFactory: &devRendererFactory{
			entryPointGenerator:   entryPointGen,
			propsTypeDefGenerator: propsTypeDefGen,
			htmlTemplate:          tmpl,
			defaultTitle:          defaultTitle,
			viteServer:            cfg.viteServer,
			workdir:               cfg.workdir,
			reloadPath:            cfg.reloadPath,
		},
	}

	return hf, entryPointGen, propsTypeDefGen, nil
}

type devRendererFactory struct {
	entryPointGenerator   *EntryPointGenerator
	propsTypeDefGenerator *PropsTypeDefGenerator

	htmlTemplate *template.Template
	defaultTitle string

	viteServer string
	workdir    string
	reloadPath string
}

func (rf *devRendererFactory) Create(handler pageHandler) (Renderer, error) {
	err := rf.entryPointGenerator.Generate(handler.EntryPoint())
	if err != nil {
		return nil, err
	}

	handlerType := reflect.TypeOf(handler)
	method, ok := handlerType.MethodByName("DescribeProps")
	if !ok {
		return nil, fmt.Errorf("page handler %T does not implement DescribeProps method", handler)
	}

	rf.propsTypeDefGenerator.RegisterPropsType(method.Type.In(1))

	return &devRenderer{
		entryPoint:   handler.EntryPoint(),
		htmlTemplate: rf.htmlTemplate,
		defaultTitle: rf.defaultTitle,
		viteServer:   rf.viteServer,
		workdir:      rf.workdir,
		reloadScript: buildReloadScript(rf.reloadPath),
	}, nil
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
