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

type DevHandlerBuilder struct {
	*HandlerBuilder
	entryPointGenerator   *EntryPointGenerator
	propsTypeDefGenerator *PropsTypeDefGenerator
	workdir               string
	reloadPath            string
}

func (dhb *DevHandlerBuilder) EntryPointGenerator() *EntryPointGenerator {
	return dhb.entryPointGenerator
}

func (dhb *DevHandlerBuilder) PropsTypeDefGenerator() *PropsTypeDefGenerator {
	return dhb.propsTypeDefGenerator
}

type DevOption func(*devConfig)

type devConfig struct {
	workdir    string
	viteServer string
	reloadPath string
}

func WithWorkdir(dir string) DevOption {
	return func(c *devConfig) {
		c.workdir = dir
	}
}

func WithViteServer(url string) DevOption {
	return func(c *devConfig) {
		c.viteServer = url
	}
}

func WithReloadPath(path string) DevOption {
	return func(c *devConfig) {
		c.reloadPath = path
	}
}

func NewDevHandlerBuilder(
	entryPointTmpl string,
	htmlTemplate, defaultTitle string,
	opts ...DevOption,
) (*DevHandlerBuilder, error) {
	cfg := &devConfig{
		workdir:    "tmp/govite",
		viteServer: "http://localhost:5173",
		reloadPath: "/__govite/reload",
	}
	for _, opt := range opts {
		opt(cfg)
	}

	if err := os.RemoveAll(cfg.workdir); err != nil {
		return nil, fmt.Errorf("failed to clean workdir: %w", err)
	}
	if err := os.MkdirAll(cfg.workdir, os.ModePerm); err != nil {
		return nil, fmt.Errorf("failed to create workdir: %w", err)
	}

	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		return nil, err
	}

	epg := newEntryPointGenerator(cfg.workdir, entryPointTmpl)
	ptg := NewPropsTypeDefGenerator()

	return &DevHandlerBuilder{
		HandlerBuilder: &HandlerBuilder{
			rendererCreator: &devRendererCreator{
				entryPointGenerator:   epg,
				propsTypeDefGenerator: ptg,
				htmlTemplate:          tmpl,
				defaultTitle:          defaultTitle,
				viteServer:            cfg.viteServer,
				workdir:               cfg.workdir,
				reloadPath:            cfg.reloadPath,
			},
		},
		entryPointGenerator:   epg,
		propsTypeDefGenerator: ptg,
		workdir:               cfg.workdir,
		reloadPath:            cfg.reloadPath,
	}, nil
}

type devRendererCreator struct {
	entryPointGenerator   *EntryPointGenerator
	propsTypeDefGenerator *PropsTypeDefGenerator

	htmlTemplate *template.Template
	defaultTitle string

	viteServer string
	workdir    string
	reloadPath string
}

func (rc *devRendererCreator) Create(handler pageHandler) (Renderer, error) {
	err := rc.entryPointGenerator.Generate(handler.EntryPoint())
	if err != nil {
		return nil, err
	}

	pt := reflect.TypeOf(handler)
	m, ok := pt.MethodByName("DescribeProps")
	if !ok {
		return nil, fmt.Errorf("page handler %T does not implement DescribeProps method", handler)
	}

	rc.propsTypeDefGenerator.RegisterPropsType(m.Type.In(1))

	return &devRenderer{
		entryPoint:   handler.EntryPoint(),
		htmlTemplate: rc.htmlTemplate,
		defaultTitle: rc.defaultTitle,
		viteServer:   rc.viteServer,
		workdir:      rc.workdir,
		reloadScript: buildReloadScript(rc.reloadPath),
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
