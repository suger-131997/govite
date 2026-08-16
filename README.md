# govite

Go の `net/http` と React + Vite を統合するためのライブラリです。

- Go の HTTP ハンドラから React ページを配信
- Go の構造体からリフレクションで TypeScript 型を自動生成
- 型付きのプロップスを Go から React コンポーネントへ渡す
- パスパラメータ・クエリパラメータ・リクエストヘッダーを型付きの構造体として受け取る
- 開発時は Vite HMR、本番時は埋め込みアセットで配信

## 仕組み

1. Go 側で props の構造体・入力（パスパラメータ等）の構造体・ページハンドラを定義する
2. govite がエントリポイント（TSX）と TypeScript 型定義ファイルを自動生成する
3. Vite がフロントエンドをバンドルする（開発時: HMR、本番時: 最適化済みバンドル）
4. プロップスは JSON にシリアライズされ、`window.APP_PROPS` として HTML に埋め込まれる

## インストール

```bash
go get github.com/suger-131997/govite
```

## 使い方

### 1. ページハンドラを定義する

`govite.PageHandler[Input, Props]` は入力の型 `Input` と props の型 `Props` の2つを型引数に取ります。
`Input` を使わないページは `struct{}` を指定してください。

```go
package page

import (
    "context"

    "github.com/suger-131997/govite"
)

type IndexProps struct {
    Name string `json:"name"`
}

func NewIndexHandler() *govite.PageHandler[struct{}, IndexProps] {
    return govite.NewPageHandler[struct{}, IndexProps](govite.PageHandlerConfig[struct{}, IndexProps]{
        EntryPoint: "page/index.tsx",
        HandleFunc: func(ctx context.Context, in struct{}, res *govite.Response, doc *govite.Document) (IndexProps, error) {
            return IndexProps{Name: "世界"}, nil
        },
    })
}
```

`HandleFunc` は `(props, error)` を返します。`error` を返した場合、props は無視され
`500 Internal Server Error` が返ります（DB アクセス失敗など復帰できないエラー用です）。
`res.SetStatusCode(http.StatusNotFound)` のような意図した非 200 応答は `error` ではなく
`res`（[Response](#response--document)）で表現します。

#### パスパラメータ・クエリパラメータ・リクエストヘッダーを受け取る

`Input` の構造体フィールドに `path`/`query`/`header` タグを付けると、リクエストから該当する値が
自動的にデコードされます（1フィールドにつきタグは1つだけ指定してください。複数指定すると
開発モード（`dev.New`）ではルーティング登録時に panic します。本番モード（`govite.New`）では
この検証が行われず、`path` > `query` > `header` の優先順で黙って1つだけが採用されます）。
対応する値が存在しないフィールドはゼロ値のままになり、
値が存在するのに型へ変換できない場合（例: `path:"id"` に非数値が来た場合）は
`400 Bad Request` が返り、`HandleFunc` は呼ばれません。

```go
type UserProps struct {
    ID string `json:"id"`
}

type UserInput struct {
    ID string `path:"id"`
}

func NewUserHandler() *govite.PageHandler[UserInput, UserProps] {
    return govite.NewPageHandler[UserInput, UserProps](govite.PageHandlerConfig[UserInput, UserProps]{
        EntryPoint: "page/user.tsx",
        HandleFunc: func(ctx context.Context, in UserInput, res *govite.Response, doc *govite.Document) (UserProps, error) {
            return UserProps{ID: in.ID}, nil
        },
    })
}
```

```go
mux.HandleFunc("/users/{id}", hf.Handler(page.NewUserHandler()))
```

### 2. React コンポーネントを書く

型定義ファイルのパスは `types.<パッケージパス>.gen.d.ts` の形式で生成されます
（Props 型がモジュールのルートパッケージに定義されている場合は `types.gen.d.ts`）。

```tsx
// page/index.tsx
import type { IndexProps } from "~/types.page.gen.d.ts"

export default function IndexPage({ name }: IndexProps) {
    return <h1>こんにちは、{name}！</h1>
}
```

### 3. 開発用エントリポイントを作成する

開発モード向けの機能は `github.com/suger-131997/govite/dev` パッケージにまとまっています。
`dev.New` で開発モードの `HandlerFactory` を作成します。`HandlerFactory.Handler` にページハンドラを
渡すと `net/http.HandlerFunc` が得られます。

```go
package main

import (
    "log"
    "net/http"
    "os"

    "yourmodule/page"

    "github.com/suger-131997/govite/dev"
)

func main() {
    hf, entryPointGen, propsTypeDefGen, err := dev.New(dev.WithDefaultTitle("My App"))
    if err != nil {
        log.Fatal(err)
    }
    hf.SetOnError(func(err error) {
        log.Printf("govite error: %v", err)
    })

    mux := http.NewServeMux()
    mux.Handle("/__govite/reload", dev.ReloadHandler())
    mux.HandleFunc("/", hf.Handler(page.NewIndexHandler()))

    if err := entryPointGen.GenerateConfig(); err != nil {
        log.Fatal(err)
    }
    if err := propsTypeDefGen.Generate(); err != nil {
        log.Fatal(err)
    }

    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

### 4. 本番用エントリポイントを作成する

本番モード向けの機能は `govite` パッケージ自体にあります（`govite.New`）。開発専用の機能だけが
`github.com/suger-131997/govite/dev` に分かれている構成です。本番用の `main.go` では、
Vite のビルド成果物を埋め込み (`//go:embed`) で読み込みます。

```go
package main

import (
    "embed"
    "io/fs"
    "log"
    "net/http"

    "yourmodule/page"

    "github.com/suger-131997/govite"
)

//go:embed all:dist
var dist embed.FS

func main() {
    distFS, err := fs.Sub(dist, "dist")
    if err != nil {
        log.Fatal(err)
    }

    hf, err := govite.New(distFS, govite.WithDefaultTitle("My App"))
    if err != nil {
        log.Fatal(err)
    }
    hf.SetOnError(func(err error) {
        log.Printf("govite error: %v", err)
    })

    mux := http.NewServeMux()
    mux.HandleFunc("/", hf.Handler(page.NewIndexHandler()))

    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

### 5. Vite の設定

```ts
// vite.config.ts
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'
import entriesConfig from './entries.gen.json'

export default defineConfig({
  plugins: [
    react(),
  ],
  resolve: {
    alias: { '~': path.resolve(__dirname, "./") },
  },
  build: {
    outDir: path.resolve(__dirname, "./entrypoint/prod/dist"),
    manifest: true,
    rolldownOptions: {
      input: entriesConfig,
    },
  },
})
```

### 6. 開発サーバーの起動

`npm run dev` で Vite と Go サーバーを同時に起動します。`concurrently` などのツールを使って並列実行してください。

```json
{
  "scripts": {
    "dev": "concurrently -k \"vite\" \"go run entrypoint/dev/main.go\""
  }
}
```

Go ファイルの変更時に自動リスタートしたい場合は、[`air`](https://github.com/air-verse/air) などのツールと組み合わせてください。

```json
{
  "scripts": {
    "dev": "concurrently -k \"vite\" \"air -- -run entrypoint/dev/main.go\""
  }
}
```

govite は開発モードで自動的にライブリロード用スクリプトを HTML に埋め込みます。Go サーバーが再起動すると、ブラウザが自動でリロードされます。

## API リファレンス

### `Response` / `Document`

`HandleFunc` は `res *govite.Response` と `doc *govite.Document` を受け取ります。どちらも設定しなくても構いません。

```go
// HTTP レベルの応答制御
res.SetStatusCode(http.StatusNotFound)     // デフォルトは http.StatusOK
res.Redirect("/login", http.StatusFound)   // 呼ぶと HTML のレンダリングはスキップされる

// HTML <head> のメタデータ
doc.SetTitle("ページタイトル")              // 未設定時は dev.New/govite.New 呼び出し時のデフォルトタイトルを使用
```

### `Input` の `path`/`query`/`header` タグ

`Input` の構造体フィールドに以下のタグを付けると、リクエストから対応する値を取得して型変換します。
対応する `string`/`int` 系/`uint` 系/`float` 系/`bool` の型に変換できます。

```go
type ExampleInput struct {
    ID       int    `path:"id"`             // net/http.Request.PathValue("id")
    Page     int    `query:"page"`          // r.URL.Query().Get("page")
    APIToken string `header:"Authorization"` // r.Header.Get("Authorization")
}
```

- 1フィールドにつきタグは1つだけ指定してください。複数指定すると、開発モード（`dev.New`）では
  `HandlerFactory.Handler` の呼び出し時（= ルーティング登録時）に panic します。
  本番モード（`govite.New`）ではこの検証が行われず、`path` > `query` > `header` の優先順で
  黙って1つだけが採用されます。
- タグの付いていないフィールドはゼロ値のままです。
- 対応する値が存在しないフィールドもゼロ値のままです（エラーにはなりません）。
- 値は存在するがフィールドの型に変換できない場合、`HandleFunc` は呼ばれず `400 Bad Request` が返ります。

### エラー通知

`HandlerFactory.SetOnError` で、ライブラリ内でエラーが発生した際（`Input` のデコード失敗、
レンダリング失敗、レスポンス書き込み失敗）に呼ばれるコールバックを設定できます。未設定の場合、
エラーは通知されません（アプリ側でログ収集やアラート送信をしたい場合に設定してください）。

```go
hf.SetOnError(func(err error) {
    log.Printf("govite error: %v", err)
})
```

## サンプル

完全な動作例は [`_example/`](./_example) を参照してください。

### 開発サーバーの起動

```bash
cd _example
npm install
npm run dev
```

Vite が `:5173` で、Go サーバーが `:8080` で起動します。

### 本番ビルドと実行

```bash
cd _example
npm run build   # entries.gen.json と型定義を生成 → tsc → vite build → go build
npm run preview # ビルド済みバイナリを実行
```

### Cloud Run へのデプロイ

[`ko`](https://ko.build) を使ってイメージをビルドし、Cloud Run にデプロイします。

```bash
cd _example

# デフォルト設定でデプロイ（gcloud のデフォルトプロジェクトを使用）
make deploy

# プロジェクト・リージョン・サービス名・イメージリポジトリを指定する場合
make deploy \
  PROJECT_ID=my-project \
  REGION=us-central1 \
  SERVICE=my-service \
  KO_DOCKER_REPO=us-docker.pkg.dev/my-project/my-repo
```

`make deploy` は以下のステップを実行します。

1. `npm install` — npm パッケージのインストール
2. `go run entrypoint/dev/main.go -gen` — エントリポイント TSX と TypeScript 型定義を生成
3. `npx tsc -b` — TypeScript のコンパイル
4. `npx vite build` — フロントエンドアセットのビルド（`entrypoint/prod/dist/` に出力）
5. `ko build ./entrypoint/prod` — Go バイナリと埋め込みアセットをコンテナイメージとしてビルド・プッシュ
6. `gcloud run deploy` — Cloud Run へのデプロイ

## 要件

- Go 1.27+
- Node.js (npm)
