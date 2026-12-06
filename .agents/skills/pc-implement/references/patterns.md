# pc のパターンごとの手順

依頼をこのファイルの節に振り分け、その節の手順を上から順に行う。ルールの全文とひな形は [rules.md](rules.md) にあり、「rules 4.1」のように番号で示す。

---

## 1 新しい集約を足す（作成と取得）

例：プロジェクト（`project`）を作り、ID で取る。

1. 設計書 `docs/detailed/app/data.md` の表と、`features.md` の機能を読み、列・制約・状態・文字数の上限を書き出す
2. **移行**（rules 5.3）：`adapter/sqlite/migrations/` に次の番号で `NNNN_create_<表>.sql` を作る
3. **domain**（rules 2）：`<集約>.go`・`id.go`・`errors.go` を作る
4. **domain のテスト**（rules 9）：`New` の正常・各エラー・境界値（上限ちょうどと上限 + 1）
5. **usecase**（rules 3）：`port.go` に `<集約>Repository` を足し、`<集約>.go` に Input・Output・Usecase・`Create`・`Get` を書く
6. **usecase のテスト**（rules 9）：`fake_test.go` に fake を足し、`Create`・`Get` のテストを書く
7. **sqlite**（rules 5）：`<集約>.go` に `<集約>Repository` を書く
8. **wails**（rules 4）：設計書の境界から `dto.go` の Request・Response と `<集約>.go` のサービスを機械的に作る（rules 4.1・4.2）。domain のエラーは `usecase/errors.go` の `errorCodes` に足す（rules 3.6）
9. **DI**（rules 7）：`main.go` で repository → usecase → サービスの順に作り、`app.RegisterService` する
10. `cd pc && wails3 generate bindings -clean=true -ts -i` で bindings を作り直す
11. 画面から使うなら、9 節（画面を足す）に進む

初めての集約のときは、`db.go`・`tx.go`（下）と `infra/config` も作る。`migrate.go` と `infra/database` はもうある（下の `migrate.go` はその全文）。最初の移行のファイルを足すときは、同じ変更で `migrations.go`（下）を足す。

```go
// adapter/sqlite/tx.go
var _ usecase.TxManager = (*TxManager)(nil)

// TxManager は usecase.TxManager の SQLite での実装。
type TxManager struct {
	db *sql.DB
}

// NewTxManager は TxManager を作る。
func NewTxManager(db *sql.DB) *TxManager {
	return &TxManager{db: db}
}

// Do は fn をトランザクションの中で動かす。すでにトランザクションの中なら合流する。
func (m *TxManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return fn(ctx)
	}

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return errors.Join(err, fmt.Errorf("rollback: %w", rbErr))
		}

		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}
```

```go
// adapter/sqlite/migrate.go
// ErrMigrationGap は、移行のファイルの番号が 0001 から1ずつ続いていないこと（飛び・重なり）を表す。
var ErrMigrationGap = errors.New("sqlite: migration numbers are not continuous")

type migration struct {
	number int
	name   string
	body   string
}

// Migrate は、files の直下の移行のファイル（NNNN_<内容>.sql）のうち、記録の版（PRAGMA user_version）より
// 大きい番号のものを、番号の順にまとめて1つのトランザクションで流し、記録の版を最後の番号にする。
// 失敗したらロールバックし、記録を移行の前の版と表のまま残す。
func Migrate(ctx context.Context, db *sql.DB, files fs.FS) error {
	migrations, err := readMigrations(files)
	if err != nil {
		return err
	}

	var current int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}

	// 番号は 0001 から続いているので、版 n の記録では先頭の n 個が流し済みである
	pending := migrations[min(max(current, 0), len(migrations)):]
	if len(pending) == 0 {
		return nil
	}

	return applyMigrations(ctx, db, pending)
}

// readMigrations は、移行のファイルを読んで番号の順に並べ、番号が 0001 から1ずつ続いているかを確かめる。
func readMigrations(files fs.FS) ([]migration, error) {
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return nil, fmt.Errorf("list migrations: %w", err)
	}

	migrations := make([]migration, 0, len(names))

	for _, name := range names {
		prefix, _, _ := strings.Cut(name, "_")

		number, err := strconv.Atoi(prefix)
		if err != nil {
			return nil, fmt.Errorf("parse migration number %s: %w", name, err)
		}

		body, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}

		migrations = append(migrations, migration{number: number, name: name, body: string(body)})
	}

	slices.SortFunc(migrations, func(a, b migration) int { return cmp.Compare(a.number, b.number) })

	for i, m := range migrations {
		if m.number != i+1 {
			return nil, fmt.Errorf("%s: %w", m.name, ErrMigrationGap)
		}
	}

	return migrations, nil
}

// applyMigrations は、pending を1つのトランザクションで流し、記録の版を最後の番号にする。
func applyMigrations(ctx context.Context, db *sql.DB, pending []migration) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration: %w", err)
	}

	for _, m := range pending {
		if _, err := tx.ExecContext(ctx, m.body); err != nil {
			return errors.Join(fmt.Errorf("apply %s: %w", m.name, err), tx.Rollback())
		}
	}

	// PRAGMA は値をプレースホルダで渡せない。番号は移行のファイル名から作った整数である
	last := pending[len(pending)-1].number
	setVersion := "PRAGMA user_version = " + strconv.Itoa(last) //nolint:gosec // 外から来た値ではなく、ファイル名から作った整数

	if _, err := tx.ExecContext(ctx, setVersion); err != nil {
		return errors.Join(fmt.Errorf("set version %d: %w", last, err), tx.Rollback())
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}

	return nil
}
```

```go
// adapter/sqlite/migrations.go（最初の移行のファイルと同じ変更で足す。合うファイルのない embed はビルドが通らない）
//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations は、アプリに入れた移行のファイルの置き場を返す。main.go が Migrate に渡す。
func Migrations() (fs.FS, error) {
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("open migrations: %w", err)
	}

	return files, nil
}
```

```go
// adapter/sqlite/project.go
var _ usecase.ProjectRepository = (*ProjectRepository)(nil)

// ProjectRepository はプロジェクトの記録の SQLite での実装。
type ProjectRepository struct {
	db *sql.DB
}

// NewProjectRepository は ProjectRepository を作る。
func NewProjectRepository(db *sql.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

// Create はプロジェクトを保存する。
func (r *ProjectRepository) Create(ctx context.Context, p *project.Project) error {
	const q = `
		INSERT INTO projects (
			id,
			name,
			description,
			created_at
		)
		VALUES (
			?,
			?,
			?,
			?
		)
	`

	_, err := conn(ctx, r.db).ExecContext(ctx, q, p.ID().String(), p.Name(), p.Description(), p.CreatedAt().UnixMilli())
	if err != nil {
		return fmt.Errorf("insert project: %w", err)
	}

	return nil
}

// FindByID は ID でプロジェクトを取る。なければ project.ErrNotFound を返す。
func (r *ProjectRepository) FindByID(ctx context.Context, id project.ID) (*project.Project, error) {
	const q = `
		SELECT
			id,
			name,
			description,
			created_at
		FROM projects
		WHERE id = ?
	`

	var (
		rawID, name, description string
		createdAt                int64
	)

	err := conn(ctx, r.db).QueryRowContext(ctx, q, id.String()).Scan(&rawID, &name, &description, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, project.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("select project: %w", err)
	}

	return project.Reconstruct(project.ID(rawID), name, description, time.UnixMilli(createdAt).UTC()), nil
}
```

列が5つを超えて `Reconstruct` を `Record` で受ける集約（rules 2.1）は、最後の行を次の形にする。

```go
	return project.Reconstruct(project.Record{
		ID:          project.ID(rawID),
		Name:        name,
		Description: description,
		CreatedAt:   time.UnixMilli(createdAt).UTC(),
	}), nil
```

---

## 2 直すを足す（例：プロジェクトを直す。設計書の境界「プロジェクトを作る・直す」の `op=update`）

1. **domain**：設計書の境界の動詞のメソッド（naming.md 1.3。`op=update` なら `Update`、名前・題を変えるだけの境界なら `Rename`）を足す。`New` と同じ検証関数を使い、最後に `revision` を1増やす（rules 2.1・2.5）
2. **domain のテスト**：エラーのケースで状態と `revision` が変わっていないこと、成功で `revision` が1増えることを確かめる
3. **usecase**：port に `Update(ctx, p)` を足す。メソッドは、設計書の「検査順」で revision より前にある入力の検査（ID の形・文字数）を先に済ませてから、`TxManager.Do` の中で「取る → `ExpectedRevision` を比べる → 変える → 保存する」の順に書く（rules 2.5）。画面の外から変わる集約なら、コミットの後に `Notifier` で知らせる（rules 4.4）
4. **sqlite**：revision 付きの `UPDATE`（rules 2.5）を書く
5. **wails**：`Update<集約>Request`（設計書の要求の項目を camelCase にしたもの。`expectedRevision` を含み、`op` は含まない）とメソッドを足す（rules 4.1・4.2）
6. bindings を作り直し、画面の `queries/<集約>.ts` に `useUpdate<集約>Mutation` を足す
7. **usecase のテスト**：`ExpectedRevision` が違うときに `ErrRevisionConflict` が返り、保存されないことを確かめる

---

## 3 削除と元に戻す（削除の印と30日）

設計書の決まり：削除した動画は印を付けて30日残し、過ぎたらファイルを消す。

1. **移行**：表に `deleted_at INTEGER`（NULL を許す）を足す。新しい番号のファイルで `ALTER TABLE ... ADD COLUMN` を書く
2. **domain**：`Delete(now time.Time)` と `Restore()` を足す。状態の遷移にない変化（削除済みをもう一度削除など）はエラーにする
3. **usecase**：`Delete`・`Restore` を書く。一覧の取得では削除の印のあるものを除く
4. **sqlite**：一覧の `WHERE deleted_at IS NULL` を足す
5. 30日を過ぎたものの掃除は `usecase/cleanup.go` の `Cleanup` に書く（rules 3.7）。期限の判定は rules 2.4 に従う

---

## 4 一覧を足す

1. **usecase**：`List(ctx, ListProjectInput)` を書き、`ProjectListOutput{Items}` で返す
2. **sqlite**：`ORDER BY <並べる列>, id` で順序を決める
3. **wails**：`ProjectListResponse{Items []ProjectResponse}`（JSON は `items`）
4. **画面**：`projectListQueryOptions()` を足す（rules 10.3）

---

## 5 他の集約のデータを使う（例：動画を作る前にプロジェクトがあるか確かめる）

1. `VideoUsecase` に `ProjectRepository` を持たせる（他の usecase は呼ばない。rules 3.4）
2. `TxManager.Do` の中で `projects.FindByID` → `videos.Create` の順に書く
3. 両方の集約にまたがる判断（付け替えの循環の検査など）は、判断に使う側の domain に関数で置く
4. テストに「プロジェクトがない」のケースを足す

---

## 6 外とのつなぎを足す

1. **port**：`port.go` に `<相手>Client` を足す。使うメソッドだけを書く（rules 3.2）
2. **adapter**：`adapter/<相手>/` に実装を書く（rules 6）。接続先・命令のパス・`http.Client` はコンストラクタで受け取る
3. **usecase**：呼び出しは `TxManager.Do` の外（コミットの後）に置く（rules 3.3）
4. **DI**：`main.go` で作って usecase に渡す。設定の値は `infra/config` から渡す
5. テストでは fake を使い、外の呼び出しのエラーが包まれて返るケースを足す

| 相手 | 置き場所 | 決まっていること（設計書） |
|---|---|---|
| 作成の AI | `adapter/acp` | 依頼ごとに Agent Client Protocol の新しいセッションを開く |
| motion-deck・local-tts | `adapter/command` | 書き出しは作成の AI を通さず、命令を直接動かす |
| 取り次ぎ役 | `adapter/relay` | PC から外向きに WebSocket で常時つなぐ。メッセージは JSON |
| YouTube | `adapter/youtube` | 学習者のアカウントで、作成キューで1本ずつ上げる |
| 資格情報 | `adapter/keyring` | サービスの名前は `learning-tree` |

---

## 7 中核から画面へ知らせる

1. 使う知らせを、設計書の5つ（naming.md 1.5）から選ぶ。どれにも当たらなければ、作る前にユーザーに聞く
2. `usecase/port.go` の `Notifier` にメソッドを足す（例：`QueueChanged(ctx, requestID string)`）
3. `adapter/wails/notifier.go` に名前の定数とメソッドを足す（rules 4.4）
4. usecase で、コミットの後に呼ぶ
5. 画面の `src/notifications.ts` の表 `refetchKeys` に、知らせの名前と取り直すキー（各集約の queries の `all`）の行を足す。受け取り（`Events.On`）と `invalidateQueries` は、`main.tsx` で `queryClient` を作った直後に1回呼ぶ `subscribeNotifications(queryClient)` がこの表から行う。購読はアプリと同じ寿命なので React の外で張り、画面の部品に `Events.On` や `useEffect` を書かない
6. `fake_test.go` の `fakeNotifier` にも足し、知らせたことをテストで確かめる
7. naming.md の 2.5 に行を足す

```ts
// src/notifications.ts の表
const refetchKeys: Record<string, QueryKey> = {
  queue_changed: ["request"],
  // …
};
```

---

## 8 作成の処理役（作成キュー）に関わる変更

作成キューは設計書（`docs/detailed/app/` の「作成キューと処理役」「作成の依頼の状態」）が正である。

1. 状態と遷移は domain の `Status` とメソッドで表し、設計書の遷移の表にない変化を `ErrInvalidTransition` にする（rules 2.3）
2. 処理役は `usecase/queue_worker.go` の `QueueWorker` だけに書く（rules 3.7）。1回の実行は次の3つのトランザクションに分ける
   1. 実行枠の確保：表 `queue_control` の枠が空なら、待ちの先頭の依頼を取り出して枠に入れ、状態を実行中にしてコミットする
   2. 外への呼び出し：作成の AI・書き出しを、トランザクションの外で行う
   3. 結果の保存と枠の解放：結果と状態を保存し、枠を空にしてコミットする。コミットの後に `queue_changed` を知らせる
3. 依頼を作る・もう一度試す usecase は、コミットの後に `QueueWaker.Wake()` を呼ぶ
4. テストに、同時に2本が実行されないこと、途中で失敗したときの状態、ctx を止めると `Run` が戻ること、を足す

---

## 9 画面を足す

1. rules 10.8 の表で画面のデザインのファイルを読み、配置・部品・モーダルか画面かを決める。項目と機能は設計書の ui.md から取る
2. 住所を naming.md 1.6 で決め（聞く）、`routes/<住所>/index.tsx` を作る（rules 10.2）。初めてなら rules 10.6 の用意を先に行う
3. `screens/<画面>/<画面>-screen.tsx` に `export function XxxScreen()` を書く
4. 取得と変更は `queries/<集約>.ts` に足し、画面からはそれだけを使う（rules 10.3）
5. 部品は web/ui から使う。ない部品は ui-implement で先に足す
6. 読み込み中・失敗・空・中身の4つの表示を必ず書く。入力のある画面は rules 10.7 の形にする
7. エラーの文を `error-messages.ts` に足す（rules 10.5）
8. `__root.tsx` の左のメニューに入口を足す（設計書の画面の一覧にある画面だけ）

```tsx
// screens/projects/projects-screen.tsx
import { useQuery } from "@tanstack/react-query";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { LstIcon } from "@learning-tree/ui/icons/lst";
import { errorMessage } from "../../error-messages";
import { projectListQueryOptions } from "../../queries/project";
import { ProjectTable } from "./project-table";

export function ProjectsScreen() {
  const projects = useQuery(projectListQueryOptions());

  if (projects.isPending) {
    return <Skeleton className="h-14 w-full" />;
  }
  if (projects.isError) {
    const text = errorMessage(projects.error);
    return (
      <ErrorState
        icon={<LstIcon />}
        title={text.title}
        description={text.description}
        onRetry={() => void projects.refetch()}
      />
    );
  }
  if (projects.data.items.length === 0) {
    return <EmptyState icon={<LstIcon />} title="プロジェクトはまだありません。" description="「作る」から最初のプロジェクトを作ってください。" />;
  }
  return <ProjectTable projects={projects.data.items} />;
}
```

---

## 10 lint で止まったとき

設定を変えず、コードを直す。

| 指摘 | 直し方 |
|---|---|
| depguard（依存の向き） | rules 1.2 に従い、置き場所か受け取り方（port）を変える |
| forbidigo（`time.Now`） | usecase の `now` か、`New` の引数で受け取る |
| forbidigo（usecase から usecase） | 他の集約の port を持たせる（rules 3.4） |
| revive（argument-limit。引数が5を超える） | `Reconstruct` は `<集約>.Record` の struct で受ける（rules 2.1）。ほかの関数は、受け取る値をまとめる型（usecase の `Input` など）にする |
| mnd・no-magic-numbers | 名前の付いた定数にする |
| gocognit・complexity・max-lines-per-function | 関数を処理のまとまりごとに分ける |
| err113 | `errors.go` にエラーを足して返す |
| wrapcheck | `fmt.Errorf("…: %w", err)` で包む |
| no-unsafe-* | 型の付いた値（bindings の型、`unknown` からの検査）にする |
| strict-boolean-expressions | `if (x)` ではなく `if (x !== undefined)` のように比べる |
