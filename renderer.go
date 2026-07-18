package govite

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"reflect"
	"strings"
)

type renderCreatorContextKey struct{}

// DevOption は [WithRenderCreatorForDev] の動作をカスタマイズするオプションです。
type DevOption func(*devConfig)

type devConfig struct {
	viteServer string
	workdir    string
	reloadPath string
}

// WithViteServer は Vite 開発サーバーの URL を変更します。
// デフォルトは "http://localhost:5173" です。
func WithViteServer(url string) DevOption {
	return func(c *devConfig) {
		c.viteServer = url
	}
}

// WithWorkdir はエントリーポイントファイルの出力先ディレクトリを変更します。
// デフォルトは "tmp" です。
func WithWorkdir(dir string) DevOption {
	return func(c *devConfig) {
		c.workdir = dir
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

// WithRenderCreatorForDev は開発モードのレンダラーファクトリーを ctx に付与します。
// ファクトリーは初回使用時にエントリーポイントファイルと TypeScript の型定義を生成します。
// htmlTemplate はページの骨格となる Go HTML テンプレート、defaultTitle はデフォルトのページタイトルです。
func WithRenderCreatorForDev(ctx context.Context, htmlTemplate, defaultTitle string, opts ...DevOption) (context.Context, error) {
	cfg := &devConfig{
		viteServer: "http://localhost:5173",
		workdir:    "tmp",
		reloadPath: defaultReloadPath,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		return nil, err
	}

	return context.WithValue(ctx, renderCreatorContextKey{}, newDevRendererCreator(tmpl, defaultTitle, cfg.viteServer, cfg.workdir, cfg.reloadPath)), nil
}

// WithRenderCreatorForProd は本番モードのレンダラーファクトリーを ctx に付与します。
// htmlTemplate はページの骨格となる Go HTML テンプレート、defaultTitle はデフォルトのページタイトル、
// m はハッシュ付きアセット URL の解決に使用する Vite ビルドの [Manifest] です。
func WithRenderCreatorForProd(ctx context.Context, htmlTemplate, defaultTitle string, m Manifest) (context.Context, error) {
	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		return nil, err
	}

	return context.WithValue(ctx, renderCreatorContextKey{}, newProdRendererCreator(tmpl, defaultTitle, m)), nil
}

// RenderCreatorFromContext は [WithRenderCreatorForDev] または [WithRenderCreatorForProd] によって
// ctx に格納されたレンダラーファクトリーを取り出します。
// ファクトリーが見つからない場合、または格納された値の型が不正な場合はエラーを返します。
func RenderCreatorFromContext(ctx context.Context) (func(ctx context.Context, handler pageHandler) (Renderer, error), error) {
	value := ctx.Value(renderCreatorContextKey{})
	if value == nil {
		return nil, errors.New("no render creator found in context")
	}
	renderCreator, ok := value.(func(ctx context.Context, handler pageHandler) (Renderer, error))
	if !ok {
		return nil, errors.New("invalid render creator type")
	}

	return renderCreator, nil
}

// Renderer は指定した props でページをレンダリングし、HTML バイト列を返します。
type Renderer interface {
	Render(ctx context.Context, props any) ([]byte, error)
}

type pageHandler interface {
	EntryPoint() string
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
	AppProps   template.JS
	Title      string
	ViteServer string
	Workdir    string
	EntryPoint string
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
		AppProps:   template.JS(propsJSON),
		Title:      title,
		ViteServer: r.viteServer,
		Workdir:    r.workdir,
		EntryPoint: r.entryPoint,
	}

	var buf bytes.Buffer
	if err := r.htmlTemplate.Execute(&buf, data); err != nil {
		return nil, err
	}

	buf.WriteString(r.reloadScript)

	return buf.Bytes(), nil
}

type prodRenderer struct {
	htmlTemplate   *template.Template
	defaultTitle   string
	styleSheets    template.HTML
	modules        template.HTML
	preloadModules template.HTML
}

type prodRendererData struct {
	AppProps       template.JS
	Title          string
	StyleSheets    template.HTML
	Modules        template.HTML
	PreloadModules template.HTML
}

func newProdRendererCreator(htmlTemplate *template.Template, defaultTitle string, m Manifest) func(ctx context.Context, handler pageHandler) (Renderer, error) {
	return func(ctx context.Context, handler pageHandler) (Renderer, error) {
		chunk := m.EntryPoint(handler.EntryPoint())
		if chunk == nil {
			return nil, fmt.Errorf("entry point chunk not found: %s", handler.EntryPoint())
		}

		return &prodRenderer{
			htmlTemplate:   htmlTemplate,
			defaultTitle:   defaultTitle,
			styleSheets:    buildURLTags(`<link rel="stylesheet" href="/`, `">`, m.StyleSheets(chunk.Src)...),
			modules:        buildURLTags(`<script type="module" src="/`, `"></script>`, m.Module(chunk.Src)),
			preloadModules: buildURLTags(`<link rel="modulepreload" href="/`, `">`, m.PreloadModules(chunk.Src)...),
		}, nil
	}
}

func buildURLTags(tagPrefix, tagSuffix string, urls ...string) template.HTML {
	if len(urls) == 0 || urls[0] == "" {
		return ""
	}

	sb := strings.Builder{}
	for _, url := range urls {
		sb.WriteString(tagPrefix)
		sb.WriteString(url)
		sb.WriteString(tagSuffix)
	}
	return template.HTML(sb.String())
}

func (r *prodRenderer) Render(ctx context.Context, props any) ([]byte, error) {
	propsJSON, err := json.Marshal(props)
	if err != nil {
		return nil, err
	}

	title, ok := TitleFromContext(ctx)
	if !ok {
		title = r.defaultTitle
	}

	data := prodRendererData{
		AppProps:       template.JS(propsJSON),
		Title:          title,
		StyleSheets:    r.styleSheets,
		Modules:        r.modules,
		PreloadModules: r.preloadModules,
	}

	var buf bytes.Buffer
	if err := r.htmlTemplate.Execute(&buf, data); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
