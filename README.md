# kc-seasonal（艦これ季節倉庫）

艦これの季節限定グラフィック（季節グラ）を、季節・年・艦娘・艦種で絞り込んで一覧表示するWebサイト。所持（艦隊分析コード）とお気に入りは閲覧者のブラウザに保存する。

仕様・決定事項は claude-brain の `projects/kc-seasonal/`（`spec.md`）にある。

## 構成

- Go + PostgreSQL（Docker Compose）。フロントは React + TypeScript（予定）。
- `db/migrations/` … テーブル定義。`cmd/migrate` が未適用のものを順に適用する。
- `cmd/import-ships` … 艦マスター（英日名・艦ID・艦種・改造元）を `ships` に取り込む。2回実行しても結果は同じ。
- `cmd/import-seasonal` … 英語wikiの Seasonal ページ（描画済みHTML、API 1回）から季節グラ（画像ファイル・艦・年）を作り、日本語wiki（wikiwiki）の期間限定グラ一覧で節（夏季・なか卯コラボなど）・mode名・改造段階を決めて取り込む。ページは `data/sources/` にキャッシュし、`-refresh` のときだけ取り直す。決まらないものがあれば何も書かずに止まる。説明文や手書きの対応表で艦を決めたものは `data/sources/review.tsv` に出す。
- `cmd/fetch-images` … 季節グラの画像（通常・中破）を英語wikiの画像サイトから1秒に1枚取得し、sha1 を照合して `data/images/full/` に保存。`source = 'manual'` の季節グラは `data/manual-images/` からコピー。保存済みは飛ばす。
- `cmd/make-thumbs` … `cwebp` で一覧用の WebP サムネイル（高さ480px、それより小さい画像は拡大しない、品質80）を `data/images/thumb/` に作る。元画像が変わったものだけ作り直す。
- `cmd/server` … 読み取り専用の JSON API（`internal/api`）。開発中は `data/images` を `/images/` で配信する。`sh scripts/tools.sh serve` → http://127.0.0.1:8081
  - `GET /api/graphics?category=&section=&year=&ship_type=&ship=&kind=` … 一覧（全件、ページ分けなし）。`ship` は艦IDで、同じ艦の改造段階すべてが対象。
  - `GET /api/graphics/{id}` … 詳細。`related` に同じ艦の系統のほかの季節グラID。
  - `GET /api/ships`（季節グラのある艦の系統の全段階）、`GET /api/sections`（節と件数）、`GET /api/costumes`（衣装と件数）。一覧は `costume=`・`mode=` でも絞り込める。
  - JSON には ETag（本文の sha1）と `Cache-Control: public, no-cache`（毎回確認し、変わっていなければ304）を付け、`If-None-Match` に 304 を返す。1KB 以上は gzip。画像は `Cache-Control: public, max-age=86400`。エラーは `{"error": "..."}`（英語）。
  - 画像URLの頭は `-image-base` または環境変数 `IMAGE_BASE_URL`（既定 `/images`）。公開時は画像の配信先に変える。
- `web/` … 画面（React 19 + TypeScript 7 + Vite 8、pnpm 12）。全件を一度読み、ブラウザ側で絞り込んで全件を表示する（ページ分けなし。画面外のカードは `content-visibility` で描画を省く）。絵がまったく同じ改造段階（`cmd/same-images` の判定）は1枚のカードにまとめ（「瑞鳳改二／改二乙」、詳細で段階を切り替え、所持はどれかの段階を持っていれば所持）、上部のボタンで衣装（mode名のまとまり、`data/costumes.json`）を選び、衣装を選ぶとその中の mode のボタンも出る。日本語wikiの節（年末年始・節分など）はカードに表示する。プルダウンで年・艦種・並び（新しい順／古い順／図鑑順）、ほかに艦名/mode の検索、所持（取り込み後に すべて/所持/未所持）、お気に入り、NPC、中破表示の切り替え。詳細（通常/中破、同じ艦の季節グラ、出典）。ヘッダーのスイッチでライト／ダークを切り替える（初回は端末の設定に合わせる）。所持（艦隊分析コード／`port` の応答を貼り付け）・お気に入り・中破表示・テーマはブラウザの localStorage に保存し、サーバーには送らない。
  - Vite の変更検知はポーリング（WSL + Docker Desktop のバインドマウントでは変更通知が届かないことがあるため）。
  - `sh scripts/tools.sh serve` で API（8081）と画面（http://127.0.0.1:5173 、`/api`・`/images` は API に中継）が起動する。
  - `sh scripts/tools.sh web test`（Vitest）、`web typecheck`、`web build`（`web/dist/`）、`web audit`。
- `cmd/same-images` … 同じ艦の系統・年・時期・mode で改造段階が違う季節グラの元画像（通常）を画素ごとに比べ、絵がまったく同じ組を `seasonal_graphics.same_image_as` に記録する（画面はこれで1枚のカードにまとめる）。大きさが同じで、色がはっきり違う画素（どれかの色が48を超えて違う）が0.02%以下なら同じ絵とみなす（kc-ko の画像はパレットPNGで色がわずかにずれるため）。`-dry-run` で判定の一覧だけ出す。
- `data/costumes.json` … mode名を衣装（水着・浴衣・巫女…の20種）にまとめる表。上から表示順。1つの mode は1つの衣装だけに入る。表にない mode は「その他」になり、`import-seasonal` が警告を出す。
- `data/overrides.json` … 規則で決まらないものの手書きの対応表（艦・年・ページにない通常画像・除外するファイル・英語wikiの行事→日本語wikiの節・節の季節）。
- `scripts/fetch-sources.sh` … データ元をコミット固定で `data/sources/` に取得（git 管理しない）。

## データ元

| データ | 出典 | 備考 |
|---|---|---|
| 艦名（英日）・改造元 | https://github.com/kcwiki/kancolle-data `wiki/ship.json` | LICENSE なし（要確認） |
| 艦種・図鑑番号 | https://github.com/Tibowl/api_start2 `start2.json` | LICENSE なし（要確認） |
| 季節グラの一覧・画像 | https://en.kancollewiki.net/Seasonal | 文章は CC BY-NC-SA。画像の著作権は運営側 |
| 季節グラの分類（節・mode名・改造段階） | https://wikiwiki.jp/kancolle/ の「艦娘カード一覧(期間限定グラフィック)」 | 文字情報だけを使う。画像は使わない（同wikiが転載を断っているため） |

## 使い方

```sh
cp .env.example .env          # パスワードを変える
sh scripts/fetch-sources.sh   # データ元を取得
sh scripts/tools.sh build
sh scripts/tools.sh migrate
sh scripts/tools.sh import-ships
sh scripts/tools.sh import-seasonal
sh scripts/tools.sh fetch-images
sh scripts/tools.sh make-thumbs
sh scripts/tools.sh same-images
sh scripts/tools.sh check     # 整形・lint・テスト
```

DB はホストの `127.0.0.1:5433`（KcProg の 5432 と分けている）。

## 公開（Cloudflare Pages、静的サイト）

公開時はサーバーと DB を動かさない。手元で取り込みをしたあと、API の応答を JSON に書き出し、画面・JSON・画像をまとめて Cloudflare Pages に置く。

```sh
sh scripts/build-site.sh    # site/ を作る（画面を VITE_STATIC_DATA=1 でビルド、cmd/export で JSON、画像をコピー、_headers）
sh scripts/deploy-site.sh   # site/ を Pages にアップロード（.env の CLOUDFLARE_API_TOKEN・CLOUDFLARE_ACCOUNT_ID・PAGES_PROJECT が必要）
```

- `cmd/export` … API のハンドラーをそのまま使って `site/data/{graphics,costumes,sections,ships}.json` を書く（API と同じ中身）。
- 画面は `VITE_STATIC_DATA=1` でビルドすると `/api/…` の代わりに `/data/….json` を読む。
- `site/_headers` … 画像は7日、`/assets/` は1年（ファイル名にハッシュ）、JSON は毎回確認。
- Pages の無料プランは1サイト2万ファイル・1ファイル25MiBまで（https://developers.cloudflare.com/pages/platform/limits 、2026-11-29 確認）。2026-11-29 時点で `site/` は4826ファイル・495MB、最大1.2MB。
