# slash-pages
Slash Pages 🐤

## 起動方法

Go と、接続できる MySQL が必要です。

```sh
export MYSQL_DSN='user:password@tcp(127.0.0.1:3306)/slash_pages'
go run ./cmd/slash-pages
```

http://127.0.0.1:8080/ で開けます。

| 環境変数 | 必須 | 説明 |
| --- | --- | --- |
| `MYSQL_DSN` | はい | MySQL の接続先([書式](https://github.com/go-sql-driver/mysql#dsn-data-source-name))。UNIX ソケットなら `user:password@unix(/var/run/mysqld/mysqld.sock)/slash_pages` |
| `ADDR` | いいえ | 待ち受けアドレス。既定値は `127.0.0.1:8080` |

起動時に MySQL へ接続できなければ、エラーを出して終了します。

## テスト

```sh
go test ./...
```

`TEST_MYSQL_DSN` を設定すると、実際の MySQL への接続もテストします。

## デプロイ

`main` へマージすると image が GHCR に push され、VPS が 5 分ごとに確認して入れ替えます。手順は [deploy/README.md](deploy/README.md) を参照してください。

## ディレクトリ構成

```
cmd/slash-pages/    起動処理。設定、DB、サーバーを組み立てる
internal/
  config/           環境変数の読み込み
  database/         MySQL への接続
  server/           URL と機能の対応(routes.go)、HTTP サーバーの起動と停止
  view/             全ページ共通のレイアウトと描画処理
  home/             機能: ルートページ
deploy/             VPS 側のデプロイ処理と手順
```

- 機能ごとに `internal/` の下へパッケージを 1 つ作り、ハンドラー、テンプレート、その機能だけが使う DB 処理をまとめます。
- 機能のパッケージ同士は import しません。複数の機能で使う処理は、`view` のように役割を表す名前の共通パッケージへ移します。`util` や `common` は作りません。
- 共通パッケージ(`config`、`database`、`view`)は、機能のパッケージを import しません。

ページを追加するときは、`internal/about/` のようなパッケージを作り、`internal/server/routes.go` に URL を 1 行追加します。
