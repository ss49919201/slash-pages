# slash-pages
Slash Pages 🐤

## 起動方法

Go と、接続できる MySQL が必要です。

```sh
export MYSQL_DSN='user:password@tcp(127.0.0.1:3306)/slash_pages'
go run .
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
