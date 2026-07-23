# CLI ツール仕様書: `nexus2reposilite` (環境変数対応版)

## 1. 概要

Nexus Repository Manager 3（Nexus3）のアセット情報をローカルの BoltDB（`bbolt`）にキャッシュし、それをもとに Reposilite へ安全かつ再開可能（レジューム対応）にデータ転送を行う CLI ツール。

設定値は **環境変数を第一選択肢** とし、コマンド実行時のフラグ指定で一時的に上書きできる柔軟な構成とする。

---

## 2. 環境変数およびフラグ仕様

すべてのフラグに `EnvVars` を設定しているため、**環境変数を設定しておけば引数なし（コマンドのみ）で実行可能** です。

### 2.1. 共通設定（環境変数）

| 環境変数名 | 対応フラグ | デフォルト値 | 説明 |
| --- | --- | --- | --- |
| `NEXUS_URL` | `--nexus-url`, `-n` | `http://localhost:8081` | Nexus 3 のベース URL |
| `NEXUS_USER` | `--nexus-user` | `admin` | Nexus 3 ユーザー名 |
| `NEXUS_PASS` | `--nexus-pass` | - | Nexus 3 パスワード |
| `NEXUS_REPO` | `--nexus-repo` | - | **【必須】** Nexus 側のソースリポジトリ名 |
| `REPOSILITE_URL` | `--reposilite-url`, `-r` | `http://localhost:8080` | Reposilite のベース URL |
| `REPOSILITE_USER` | `--reposilite-user` | `manager` | Reposilite アクセストークン名 |
| `REPOSILITE_PASS` | `--reposilite-pass` | - | Reposilite アクセストークンシークレット |
| `REPOSILITE_REPO` | `--reposilite-repo` | - | Reposilite 側の同期先リポジトリ名 |
| `MIGRATION_DB` | `--db`, `-d` | `migration.db` | キャッシュ用 BoltDB ファイルパス |

---

## 3. コマンドライン・使用パターン例

### `.env` ファイルを使った実行イメージ

事前に環境変数を定義しておくことで、コマンド実行時は非常にシンプルになります。

```bash
# .env や export で設定
export NEXUS_URL="http://nexus.example.com:8081"
export NEXUS_USER="admin"
export NEXUS_PASS="secret123"
export NEXUS_REPO="maven-releases"

export REPOSILITE_URL="http://reposilite.example.com:8080"
export REPOSILITE_USER="manager"
export REPOSILITE_PASS="token_secret_xyz"
export REPOSILITE_REPO="releases"

```

#### ① `fetch`（メタデータの取得＆BoltDB保存のみ）

環境変数 `NEXUS_REPO` が設定されていれば、位置引数すら不要で実行できます。

```bash
nexus2reposilite fetch

```

*(一回だけリポジトリ名を上書きしたい場合は `nexus2reposilite fetch -n "http://other-nexus:8081" --nexus-repo "other-repo"` のようにフラグで上書き可能)*

#### ② `migrate`（DBキャッシュを元に Reposilite へ転送）

事前に `fetch` が済んでいない場合は自動で `fetch` してから転送を開始します。

```bash
nexus2reposilite migrate

```

#### ③ `status`（DB内の処理状況を確認）

```bash
nexus2reposilite status

```

---

## 4. Go 実装コード例 (`main.go`)

`urfave/cli/v2` の `EnvVars` 機能に全面的に依存した実装です。

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/urfave/cli/v2"
)

type Config struct {
	NexusURL       string
	NexusUser      string
	NexusPass      string
	NexusRepo      string
	ReposiliteURL  string
	ReposiliteUser string
	ReposilitePass string
	ReposiliteRepo string
	DBPath         string
}

func main() {
	var cfg Config

	app := &cli.App{
		Name:  "nexus2reposilite",
		Usage: "Migrate repositories from Nexus 3 to Reposilite using BoltDB caching",
		Flags: []cli.Flag{
			// --- Nexus Configs ---
			&cli.StringFlag{
				Name:        "nexus-url",
				Aliases:     []string{"n"},
				Value:       "http://localhost:8081",
				Usage:       "Nexus 3 Base URL",
				EnvVars:     []string{"NEXUS_URL"},
				Destination: &cfg.NexusURL,
			},
			&cli.StringFlag{
				Name:        "nexus-user",
				Value:       "admin",
				Usage:       "Nexus 3 Username",
				EnvVars:     []string{"NEXUS_USER"},
				Destination: &cfg.NexusUser,
			},
			&cli.StringFlag{
				Name:        "nexus-pass",
				Usage:       "Nexus 3 Password",
				EnvVars:     []string{"NEXUS_PASS"},
				Destination: &cfg.NexusPass,
			},
			&cli.StringFlag{
				Name:        "nexus-repo",
				Usage:       "Nexus 3 Repository Name",
				EnvVars:     []string{"NEXUS_REPO"},
				Destination: &cfg.NexusRepo,
			},

			// --- Reposilite Configs ---
			&cli.StringFlag{
				Name:        "reposilite-url",
				Aliases:     []string{"r"},
				Value:       "http://localhost:8080",
				Usage:       "Reposilite Base URL",
				EnvVars:     []string{"REPOSILITE_URL"},
				Destination: &cfg.ReposiliteURL,
			},
			&cli.StringFlag{
				Name:        "reposilite-user",
				Value:       "manager",
				Usage:       "Reposilite Access Token Name",
				EnvVars:     []string{"REPOSILITE_USER"},
				Destination: &cfg.ReposiliteUser,
			},
			&cli.StringFlag{
				Name:        "reposilite-pass",
				Usage:       "Reposilite Access Token Secret",
				EnvVars:     []string{"REPOSILITE_PASS"},
				Destination: &cfg.ReposilitePass,
			},
			&cli.StringFlag{
				Name:        "reposilite-repo",
				Usage:       "Reposilite Destination Repository Name",
				EnvVars:     []string{"REPOSILITE_REPO"},
				Destination: &cfg.ReposiliteRepo,
			},

			// --- DB Config ---
			&cli.StringFlag{
				Name:        "db",
				Aliases:     []string{"d"},
				Value:       "migration.db",
				Usage:       "BoltDB File Path",
				EnvVars:     []string{"MIGRATION_DB"},
				Destination: &cfg.DBPath,
			},
		},
		Commands: []*cli.Command{
			{
				Name:  "fetch",
				Usage: "Fetch assets metadata from Nexus 3 and store in BoltDB",
				Action: func(c *cli.Context) error {
					// 引数で指定された場合はそれを優先、無ければ環境変数(cfg.NexusRepo)を使う
					repo := getArgOrConfig(c, 0, cfg.NexusRepo)
					if repo == "" {
						return fmt.Errorf("error: nexus repository name is required (set NEXUS_REPO env or pass as argument)")
					}
					cfg.NexusRepo = repo
					return runFetch(cfg)
				},
			},
			{
				Name:  "migrate",
				Usage: "Migrate cached assets from BoltDB to Reposilite",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "skip-fetch",
						Usage: "Skip fetching metadata from Nexus before migration",
					},
				},
				Action: func(c *cli.Context) error {
					nexusRepo := getArgOrConfig(c, 0, cfg.NexusRepo)
					reposiliteRepo := getArgOrConfig(c, 1, cfg.ReposiliteRepo)

					// 引数に渡されていない場合は、Reposilite側のターゲット名を Nexus側と同じにするフォールバック
					if reposiliteRepo == "" && nexusRepo != "" {
						reposiliteRepo = nexusRepo
					}

					if nexusRepo == "" || reposiliteRepo == "" {
						return fmt.Errorf("error: both NEXUS_REPO and REPOSILITE_REPO must be specified via ENV or arguments")
					}

					cfg.NexusRepo = nexusRepo
					cfg.ReposiliteRepo = reposiliteRepo

					if !c.Bool("skip-fetch") {
						if err := runFetch(cfg); err != nil {
							return err
						}
					}
					return runMigrate(cfg)
				},
			},
			{
				Name:  "status",
				Usage: "Show current migration status in BoltDB",
				Action: func(c *cli.Context) error {
					repo := getArgOrConfig(c, 0, cfg.NexusRepo)
					if repo == "" {
						return fmt.Errorf("error: nexus repository name is required (set NEXUS_REPO env or pass as argument)")
					}
					cfg.NexusRepo = repo
					return showStatus(cfg)
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

// コマンド位置引数があればそれを採用、なければ環境変数・フラグ由来の初期値を返すヘルパー
func getArgOrConfig(c *cli.Context, index int, fallback string) string {
	if c.NArg() > index {
		return c.Args().Get(index)
	}
	return fallback
}

func runFetch(cfg Config) error {
	fmt.Printf("[Fetch] Target Repository: %s\n", cfg.NexusRepo)
	fmt.Printf("[Fetch] Nexus URL: %s\n", cfg.NexusURL)
	fmt.Printf("[Fetch] Caching into DB: %s\n", cfg.DBPath)
	// ※ここに /service/rest/v1/assets の取得＆BoltDB保存ロジックを実装
	return nil
}

func runMigrate(cfg Config) error {
	fmt.Printf("[Migrate] Source Repo (Nexus): %s\n", cfg.NexusRepo)
	fmt.Printf("[Migrate] Destination Repo (Reposilite): %s\n", cfg.ReposiliteRepo)
	// ※ここに BoltDB から PENDING 抽出＆Reposilite PUT 転送ロジックを実装
	return nil
}

func showStatus(cfg Config) error {
	fmt.Printf("[Status] Target Repository: %s\n", cfg.NexusRepo)
	// ※ここに DB 走査＆ステータス集計ロジックを実装
	return nil
}

```

---

### この設計のポイント

1. **完全手ぶら実行:** 環境変数を設定しておけば、`nexus2reposilite fetch` や `nexus2reposilite migrate` だけで動きます。
2. **引数による一時的な上書き:** 位置引数 `nexus2reposilite fetch my-repo` を渡した場合は環境変数よりも引数が優先されます。
3. **Reposilite 側のリポジトリ名省略:** `REPOSILITE_REPO` が未設定の場合、自動的に `NEXUS_REPO` と同じ名前をターゲットリポジトリとして補完する気の利いたロジックを挟んでいます。
