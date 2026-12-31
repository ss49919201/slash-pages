# デプロイ

```
main へマージ ─→ GitHub Actions(publish.yml)がテストし、GHCR へ image を push
                                      ↑ 5 分ごとに確認
VPS: slash-pages-poll(poll.sh)が、image が変わっていればコンテナを入れ替える
```

デプロイ済みのバージョン(image ID)は、`poll.sh` がメモリ上の変数で管理します。ファイルには書きません。`poll.sh` を再起動したときは、稼働中のコンテナから読み直します。

## 初回の準備

### 1. image を公開する(GitHub)

`main` へのマージで最初の image が push されたあと、GitHub のプロフィール → Packages → `slash-pages` → Package settings → Change visibility で Public にします。新しいパッケージは、リポジトリが公開でも既定で非公開です。

- Public にすると、VPS は認証なしで pull できます。一度 Public にすると Private には戻せません。
- Private のまま使う場合は、`read:packages` 権限の Personal access token (classic) を作り、VPS で `sudo docker login ghcr.io -u ss49919201` を実行します。

### 2. 設定ファイルを置く(VPS)

systemd と curl がある amd64 の Linux が前提です。Docker は[公式手順](https://docs.docker.com/engine/install/)で入れます。

```sh
sudo install -d -m 700 /etc/slash-pages
sudo install -m 600 /dev/null /etc/slash-pages/app.env
sudoedit /etc/slash-pages/app.env
```

`app.env` の中身です。値は引用符で囲みません(Docker は引用符も値として扱います)。

```
MYSQL_DSN=user:password@tcp(127.0.0.1:3306)/slash_pages
```

コンテナはホストのネットワークを使うので、VPS 内の MySQL へは `127.0.0.1` でつながります。UNIX ソケットは使えません。

### 3. ポーリングを始める(VPS)

```sh
git clone https://github.com/ss49919201/slash-pages.git
cd slash-pages
sudo install -m 755 deploy/poll.sh /usr/local/bin/slash-pages-poll
sudo install -m 644 deploy/slash-pages-poll.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now slash-pages-poll
```

### 4. 確認する(VPS)

```sh
journalctl -u slash-pages-poll -f    # "deployed sha256:..." が出れば成功
curl http://127.0.0.1:8080/
```

アプリは `127.0.0.1:8080` だけで待ち受けます。インターネットへの公開には、別途リバースプロキシ(HTTPS)が必要です。

## 運用

- **更新**: `main` にマージするだけです。image の push 後、最大 5 分ほどで反映されます。入れ替えの間、数秒止まります。
- **前の版に戻す**: 戻したい変更を revert して `main` にマージします。
- **起動に失敗したとき**: 15 秒ほど待っても `/` が応答しなければ、直前の版に自動で戻します。失敗した image は、次の image が来るまで再試行しません。原因が MySQL の停止や `app.env` の誤りなら、直したあとに `sudo systemctl restart slash-pages-poll` で再試行できます。
- **`app.env` を変えたとき**: `sudo docker rm -f slash-pages && sudo systemctl restart slash-pages-poll` で作り直します。
- **ログ**: アプリは `sudo docker logs slash-pages`、デプロイは `journalctl -u slash-pages-poll` です。
- **`poll.sh` を変えたとき**: 自動では更新されません。VPS で `git pull` し、3 の `install` をやり直して `sudo systemctl restart slash-pages-poll` を実行します。
