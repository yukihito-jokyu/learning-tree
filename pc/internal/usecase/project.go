package usecase

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// reasonNoProjectsRoot は、作業フォルダが決まっていないときに FOLDER_FAILED に入れる理由。
// 作業フォルダが決まるまでは画面がほかの画面を開かないので、ふつうは起きない。
const reasonNoProjectsRoot = "projects_root is not set"

// CreateProjectInput は、プロジェクトを作るときの入力。
// DefaultRootTemplateID と DefaultDeriveTemplateID は種類ごとの既定のテンプレートで、nil は選んでいない。
// Voice は選んだ声の参照で、nil は選んでいない（既定の声にする）。
type CreateProjectInput struct {
	Name                    string
	Description             string
	DefaultRootTemplateID   *string
	DefaultDeriveTemplateID *string
	Voice                   *string
}

// UpdateProjectInput は、プロジェクトの名前・説明・既定のテンプレートを直すときの入力。ExpectedRevision は画面が持っている版。
// DefaultRootTemplateID と DefaultDeriveTemplateID は種類ごとの既定のテンプレートで、nil は選んでいない。
type UpdateProjectInput struct {
	ProjectID               string
	Name                    string
	Description             string
	DefaultRootTemplateID   *string
	DefaultDeriveTemplateID *string
	ExpectedRevision        int64
}

// PreviewDeleteProjectInput は、削除の前に本数を数えるときの入力（設計書の「プロジェクトを削除する」の confirm=false）。
type PreviewDeleteProjectInput struct {
	ProjectID string
}

// DeleteProjectInput は、プロジェクトを削除するときの入力（設計書の「プロジェクトを削除する」の confirm=true）。
type DeleteProjectInput struct {
	ProjectID string
}

// DeleteProjectOutput は、プロジェクトを削除した結果。Deleting は、公開中だったので行をまだ消さずに削除中にしたか。
type DeleteProjectOutput struct {
	Deleting bool
}

// PreviewDeleteProjectOutput は、削除すると一緒に消える元の動画と派生の本数。
type PreviewDeleteProjectOutput struct {
	RootCount    int64
	DerivedCount int64
}

// ProjectOutput は、プロジェクトの一覧と画面に出す値と版。
// DefaultRootTemplateID と DefaultDeriveTemplateID は種類ごとの既定のテンプレートで、空は選んでいない（直すモーダルの初めの値）。
type ProjectOutput struct {
	ID                      string
	Name                    string
	Description             string
	DefaultRootTemplateID   string
	DefaultDeriveTemplateID string
	Revision                int64
	CreatedAt               time.Time
	OpenedAt                time.Time
}

// OpenProjectInput は、PC の画面で開いたプロジェクト（設計書の「表示の記録を保存する」の op=open）。
type OpenProjectInput struct {
	ProjectID string
}

// ProjectListOutput は、プロジェクトの一覧。
type ProjectListOutput struct {
	Items []ProjectOutput
}

// ProjectUsecase はプロジェクトの操作。
type ProjectUsecase struct {
	projects        ProjectRepository
	templates       TemplateRepository
	settings        AppSettingRepository
	folders         FolderClient
	tts             LocalTTSClient
	voicevox        VoicevoxClient
	folderDeletions FolderDeletionRepository
	videos          VideoRepository
	requests        RequestRepository
	publications    PublicationRepository
	hides           stopHideRecords
	relay           ProjectRelay
	queue           QueueWaker
	publisher       PublicationWaker
	notifier        PublicationNotifier
	tx              TxManager
	now             func() time.Time
}

// ProjectRelay は、公開中のプロジェクトを削除中にするときに、公開の処理役・30日後の掃除と順番を合わせるのに使う
// （本体の設計書の「プロジェクトを削除する」の許可状態）。取り次ぎ役の公開の情報は公開の処理役が消す。
type ProjectRelay struct {
	// Turn は、取り次ぎ役の公開の情報を置く・消す順番（公開の処理役・30日後の掃除と同じもの）
	Turn *PublicMapTurn
}

// ProjectRecords は、ProjectUsecase が読み書きする記録。
// プロジェクトの操作は、既定のテンプレート・設定・後で消すフォルダ・動画・依頼の記録も使うので、引数を1つにまとめる。
type ProjectRecords struct {
	Projects        ProjectRepository
	Templates       TemplateRepository
	Settings        AppSettingRepository
	FolderDeletions FolderDeletionRepository
	Videos          VideoRepository
	Requests        RequestRepository
	Publications    PublicationRepository
	// PublishRequests と Uploads は、公開中のプロジェクトを削除中にするときに、失敗の依頼を取り消し、限定公開のアップロードを
	// 非公開にする依頼を入れるのに使う
	PublishRequests PublishRequestRepository
	Uploads         YouTubeUploadRepository
}

// ProjectClients は、ProjectUsecase が使う外とのつなぎ。TTS と Voicevox は、作るときに選んだ声があるかを聞く相手。
// Relay・Queue・Publisher・Notifier は、公開中のプロジェクトを削除中にするときに、順番を合わせ、作成の処理役と公開の処理役を
// 起こし、画面に知らせるのに使う。
type ProjectClients struct {
	Folders   FolderClient
	TTS       LocalTTSClient
	Voicevox  VoicevoxClient
	Relay     ProjectRelay
	Queue     QueueWaker
	Publisher PublicationWaker
	Notifier  PublicationNotifier
}

// NewProjectUsecase は ProjectUsecase を作る。
func NewProjectUsecase(records ProjectRecords, clients ProjectClients, tx TxManager) *ProjectUsecase {
	return &ProjectUsecase{
		projects:        records.Projects,
		templates:       records.Templates,
		settings:        records.Settings,
		folders:         clients.Folders,
		tts:             clients.TTS,
		voicevox:        clients.Voicevox,
		folderDeletions: records.FolderDeletions,
		videos:          records.Videos,
		requests:        records.Requests,
		publications:    records.Publications,
		hides: stopHideRecords{
			requests: records.PublishRequests,
			uploads:  records.Uploads,
			videos:   records.Videos,
		},
		relay:     clients.Relay,
		queue:     clients.Queue,
		publisher: clients.Publisher,
		notifier:  clients.Notifier,
		tx:        tx,
		now:       time.Now,
	}
}

// Open は、最後に開いた時刻（projects.opened_at）を中核の時計で書く（設計書の「表示の記録を保存する」の op=open。
// 窓口の形は作業役の案で、名前は人が決めた（2026-12-07、PR #197））。プロジェクトの一覧の「最近開いた順」に使う。
// PC の画面がプロジェクトを開いてマップを読むときだけ更新し、知らせでマップを読み直すときとスマホから開いたときは更新しない
// （人が決めた（2026-12-07、PR #197））。名前や内容を直したのではないので、版と最後に変えた時刻は変えない。
func (uc *ProjectUsecase) Open(ctx context.Context, in OpenProjectInput) error {
	id, err := project.ParseID(in.ProjectID)
	if err != nil {
		return err
	}

	if err := uc.projects.UpdateOpenedAt(ctx, id, uc.now()); err != nil {
		return fmt.Errorf("update opened at: %w", err)
	}

	return nil
}

// Create は、プロジェクトを作って保存する（設計書の「プロジェクトを作る・直す」の op=create）。
// 検査は、文字数、既定のテンプレートが保存済みで種類が合うか、声の参照、フォルダの作成、の順に行う。
// 声があるかは local-tts と VOICEVOX ENGINE に聞くので、トランザクションの外で先に確かめ、誤りは検査順のとおり既定のテンプレートの後に返す。
// 既定のテンプレートを確かめてから行を足すまでを1つのトランザクションにし、確かめた後にテンプレートが消されて行を足せない、を起こさない。
// その中で、作業フォルダの下に ID のフォルダを作ってから行を足す。行を足せなかったとき（確定に失敗したときも含む）は、
// トランザクションを終えた後に作ったフォルダを消し、それも消せなければ、後で消すフォルダ（folder_deletions）に入れて次の起動で消す。
// 後で消すフォルダの行は、取り消したトランザクションと一緒に消えないよう、トランザクションの外で足す。
// ただし、中身があって消せなかったとき（fs.ErrExist）は、利用者のファイルを消さないよう、後で消すフォルダにも入れない。
func (uc *ProjectUsecase) Create(ctx context.Context, in CreateProjectInput) (*ProjectOutput, error) {
	if err := project.ValidateNameAndDescription(in.Name, in.Description); err != nil {
		return nil, err
	}

	settings, listErr := uc.settings.List(ctx)
	if listErr != nil {
		return nil, fmt.Errorf("list app settings: %w", listErr)
	}

	v, voiceErr := uc.chooseVoice(ctx, in.Voice, settings)

	var (
		p             *project.Project
		folderCreated bool
	)

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		defaults, err := uc.findDefaultTemplates(ctx, in.DefaultRootTemplateID, in.DefaultDeriveTemplateID)
		if err != nil {
			return err
		}

		if voiceErr != nil {
			return voiceErr
		}

		c := project.Content{Name: in.Name, Description: in.Description, DefaultTemplates: defaults}

		p, err = uc.newProject(c, findSetting(settings, appsetting.KeyProjectsRoot), v)
		if err != nil {
			return err
		}

		if err := uc.folders.Create(ctx, p.FolderPath()); err != nil {
			return &FolderError{Reason: osReason(err)}
		}

		folderCreated = true

		if err := uc.projects.Create(ctx, p); err != nil {
			return fmt.Errorf("create project: %w", err)
		}

		return nil
	})
	if err != nil {
		if folderCreated {
			return nil, uc.cleanUpCreatedFolder(ctx, p.FolderPath(), err)
		}

		return nil, err
	}

	out := newProjectOutput(p)

	return &out, nil
}

// Update は、プロジェクトの名前・説明・既定のテンプレートを直して保存する（設計書の「プロジェクトを作る・直す」の op=update）。
// 設計書の検査順（ID の形・文字数 → 既定のテンプレート → revision）のとおり、入力だけで決まる検査を先にし、
// その後に1つのトランザクションの中で、既定のテンプレートを確かめる、取る、版を比べる、直す、保存する、の順に行う。
// 画面が持っている版と保存した版が違えば、直さずに ErrRevisionConflict を返す。
func (uc *ProjectUsecase) Update(ctx context.Context, in UpdateProjectInput) (*ProjectOutput, error) {
	id, parseErr := project.ParseID(in.ProjectID)
	if parseErr != nil {
		return nil, parseErr
	}

	if err := project.ValidateNameAndDescription(in.Name, in.Description); err != nil {
		return nil, err
	}

	var out ProjectOutput

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		defaults, err := uc.findDefaultTemplates(ctx, in.DefaultRootTemplateID, in.DefaultDeriveTemplateID)
		if err != nil {
			return err
		}

		p, err := uc.projects.FindByID(ctx, id)
		if err != nil {
			return fmt.Errorf("find project: %w", err)
		}

		if p.Revision() != in.ExpectedRevision {
			return ErrRevisionConflict
		}

		c := project.Content{Name: in.Name, Description: in.Description, DefaultTemplates: defaults}
		if err := p.Update(c, uc.now()); err != nil {
			return err
		}

		if err := uc.projects.Update(ctx, p); err != nil {
			return fmt.Errorf("update project: %w", err)
		}

		out = newProjectOutput(p)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &out, nil
}

// List は、すべてのプロジェクトを最近開いた順に返す（設計書の「記録を読み取る」の op=projects）。
// 名前の検索と並べ替えは画面が行う（件数が少ないため全件を返す。data.md の索引の採用理由）。
func (uc *ProjectUsecase) List(ctx context.Context) (*ProjectListOutput, error) {
	projects, err := uc.projects.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}

	out := ProjectListOutput{Items: make([]ProjectOutput, 0, len(projects))}
	for _, p := range projects {
		out.Items = append(out.Items, newProjectOutput(p))
	}

	return &out, nil
}

// PreviewDelete は、削除すると一緒に消える元の動画と派生の本数を数える（設計書の「プロジェクトを削除する」の confirm=false）。
// 本数は、削除していない動画だけを数える。記録は変えない。
func (uc *ProjectUsecase) PreviewDelete(
	ctx context.Context,
	in PreviewDeleteProjectInput,
) (*PreviewDeleteProjectOutput, error) {
	id, err := project.ParseID(in.ProjectID)
	if err != nil {
		return nil, err
	}

	if _, err = uc.projects.FindByID(ctx, id); err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	roots, derived, err := uc.videos.CountByProject(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("count videos: %w", err)
	}

	return &PreviewDeleteProjectOutput{RootCount: roots, DerivedCount: derived}, nil
}

// Delete は、プロジェクトを削除する（設計書の「プロジェクトを削除する」の confirm=true）。
// 設計書の検査順（有無 → 進行中の依頼 → 公開の状態）のとおり、待ち・作成中・取り消し中の依頼があるか、公開の状態が準備中・
// 反映中・公開をやめているなら、何も消さずに StateConflictError を返す。
// 公開中なら、行を消さずに削除中にし（一覧から隠す）、公開をやめているにして、限定公開の全てのアップロードを非公開にする依頼を
// 入れ、削除中と答える。動画を非公開にし終えてから行を消す（人が決めた（2026-12-09、#259 の質問で答えた））。
// 取り次ぎ役の公開の情報は公開の処理役が消し、行も同じ処理役が消す（PublicationWorker.finishStopping。人が決めた（2026-12-10、PR #264 の質問で答えた））。
// 公開中でなければ、1つのトランザクションで、行を消し、そのフォルダを後で消すフォルダ（folder_deletions）に入れる。
// 動画・依頼・公開の行は、参照の制約（ON DELETE CASCADE）で同じトランザクションの中で一緒に消える。
// 行の folder_path がこのプロジェクトのフォルダの形でなければ、何も消さずに folderdeletion.ErrInvalidPath を返す。
// 確定した後にフォルダを中身ごと消し、消せたら folder_deletions の行を消す。
func (uc *ProjectUsecase) Delete(ctx context.Context, in DeleteProjectInput) (*DeleteProjectOutput, error) {
	id, err := project.ParseID(in.ProjectID)
	if err != nil {
		return nil, err
	}

	var (
		deletion *folderdeletion.FolderDeletion
		stopping bool
		changed  int
	)

	// 30日後の掃除が、削除中にしている間に公開中の公開の情報を置き直さないよう、順番の中で読み書きする
	err = uc.relay.Turn.Exclusive(func() error {
		return uc.tx.Do(ctx, func(ctx context.Context) error {
			pub, _, checkErr := uc.checkDeletable(ctx, id)
			if checkErr != nil {
				return checkErr
			}

			if pub != nil && pub.State() == publication.StatePublished {
				stopping = true
				changed, checkErr = uc.startDeleting(ctx, id, pub)

				return checkErr
			}

			deletion, checkErr = uc.deleteRows(ctx, id)

			return checkErr
		})
	})
	if err != nil {
		return nil, err
	}

	if stopping {
		uc.queue.Wake()
		uc.publisher.Advance()
		uc.notifier.PublicationChanged(ctx, id.String())

		if changed > 0 {
			uc.notifier.QueueChanged(ctx, "")
		}

		return &DeleteProjectOutput{Deleting: true}, nil
	}

	// 記録の削除は確定している。フォルダを消せなかったときは folder_deletions の行が残り、次の起動で消し直す
	// （設計書の回復「プロジェクトの削除で、記録を消した後、フォルダを消す前に止まった」）ので、答えは成功にする
	_ = removeFolder(ctx, uc.folders, uc.folderDeletions, deletion) //nolint:errcheck // 確定の後の片付けで、失敗は次の起動で消し直すため

	return &DeleteProjectOutput{}, nil
}

// startDeleting は、トランザクションの中で、行の folder_path がこのプロジェクトのフォルダの形であることを確かめてから
// （形でなければ何も変えずに folderdeletion.ErrInvalidPath を返す）、公開中の pub のプロジェクト id を削除中にし、公開をやめているにして新しい run を付け、
// プロジェクトの失敗の依頼を種類を問わず取り消し（削除中にもう一度試されて、消える行の上で動かないように。人が決めた（2026-12-10、PR #264 の質問で答えた））、
// 限定公開の全てのアップロードを非公開にする依頼を新しい run で入れる（公開をやめると同じ enqueueStopHides）。変えた依頼の数を返す。
func (uc *ProjectUsecase) startDeleting(ctx context.Context, id project.ID, pub *publication.Publication) (int, error) {
	p, err := uc.projects.FindByID(ctx, id)
	if err != nil {
		return 0, fmt.Errorf("find project: %w", err)
	}

	// 行を消すのは公開の処理役で後になるので、消せない形なら削除中にする前に断る（公開していないときと同じく SAVE_FAILED）
	if _, err = folderdeletion.NewForProject(p.ID(), p.FolderPath(), uc.now()); err != nil {
		return 0, fmt.Errorf("check project folder %q: %w", p.FolderPath(), err)
	}

	if err = p.StartDeleting(uc.now()); errors.Is(err, project.ErrInvalidTransition) {
		return 0, &StateConflictError{CurrentState: string(publication.StateStopping)}
	}

	if err = uc.projects.UpdateDeletingAt(ctx, p); err != nil {
		return 0, fmt.Errorf("save deleting project: %w", err)
	}

	if err = pub.Unpublish(); err != nil {
		return 0, fmt.Errorf("unpublish: %w", err)
	}

	if err = uc.publications.Update(ctx, pub); err != nil {
		return 0, fmt.Errorf("save publication: %w", err)
	}

	failed, err := uc.hides.requests.ListFailedByProject(ctx, id)
	if err != nil {
		return 0, fmt.Errorf("list failed requests: %w", err)
	}

	for _, r := range failed {
		if err = r.Cancel(uc.now()); err != nil {
			return 0, fmt.Errorf("cancel failed request: %w", err)
		}

		if err = uc.hides.requests.UpdateState(ctx, r); err != nil {
			return 0, fmt.Errorf("save canceled request: %w", err)
		}
	}

	created, err := enqueueStopHides(ctx, uc.hides, pub, uc.now())
	if err != nil {
		return 0, err
	}

	return len(failed) + created, nil
}

// deleteRows は、トランザクションの中で、プロジェクトの行を消し、そのフォルダを後で消すフォルダに入れる。
func (uc *ProjectUsecase) deleteRows(ctx context.Context, id project.ID) (*folderdeletion.FolderDeletion, error) {
	p, err := uc.projects.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	return deleteProjectRows(ctx, uc.projects, uc.folderDeletions, p, uc.now())
}

// deleteProjectRows は、呼び手のトランザクションの中で、プロジェクト p の行を消し、そのフォルダを後で消すフォルダに入れる
// （プロジェクトの削除と、削除中のプロジェクトの動画を非公開にし終えた公開の処理役が使う）。
// 中身ごと消すので、行の folder_path がこのプロジェクトのフォルダ（名前がこの ID）の形でなければ、行もフォルダも消さずに
// folderdeletion.ErrInvalidPath を返す（画面には SAVE_FAILED が返る）。
func deleteProjectRows(
	ctx context.Context,
	projects ProjectRepository,
	deletions FolderDeletionRepository,
	p *project.Project,
	now time.Time,
) (*folderdeletion.FolderDeletion, error) {
	deletion, err := folderdeletion.NewForProject(p.ID(), p.FolderPath(), now)
	if err != nil {
		return nil, fmt.Errorf("check project folder %q: %w", p.FolderPath(), err)
	}

	if err = projects.Delete(ctx, p.ID()); err != nil {
		return nil, fmt.Errorf("delete project: %w", err)
	}

	if err = deletions.Create(ctx, deletion); err != nil {
		return nil, fmt.Errorf("create folder deletion: %w", err)
	}

	return deletion, nil
}

// checkDeletable は、プロジェクトを削除できるかを検査順（有無 → 進行中の依頼 → 公開の状態）に確かめ、公開と、公開の設定が
// あるかを返す。公開の設定が無ければ nil と false を返す。
func (uc *ProjectUsecase) checkDeletable(ctx context.Context, id project.ID) (*publication.Publication, bool, error) {
	if _, err := uc.projects.FindByID(ctx, id); err != nil {
		return nil, false, fmt.Errorf("find project: %w", err)
	}

	if err := uc.checkNoActiveRequest(ctx, id); err != nil {
		return nil, false, err
	}

	pub, err := uc.publications.FindByProject(ctx, id)
	if errors.Is(err, publication.ErrNotFound) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, fmt.Errorf("find publication: %w", err)
	}

	if pub.BlocksProjectDelete() {
		return nil, false, &StateConflictError{CurrentState: string(pub.State())}
	}

	return pub, true, nil
}

// newProject は、設定の作業フォルダ projectsRoot と声 v でプロジェクトを作る（まだ保存しない）。
// 作業フォルダが決まっていなければ FolderError を返す。
func (uc *ProjectUsecase) newProject(
	c project.Content,
	projectsRoot string,
	v voice.Selection,
) (*project.Project, error) {
	p, err := project.New(c, projectsRoot, v, uc.now())
	if err != nil {
		return nil, err
	}

	if projectsRoot == "" {
		return nil, &FolderError{Reason: reasonNoProjectsRoot}
	}

	return p, nil
}

// chooseVoice は、作るプロジェクトの声を決める。選んでいなければ既定の声（default_voice。無いか形が違えば voice.FallbackRef）にする。
// 選んだ声は「設定を保存する」の default_voice と同じく、形を確かめ、録音から作った声なら local-tts の登録した声に、
// VOICEVOX の話者なら ENGINE の話者にあるかを確かめる。相手が答えないときは形だけを確かめる。誤りは project.ErrInvalidVoice にする。
func (uc *ProjectUsecase) chooseVoice(
	ctx context.Context,
	chosen *string,
	settings []*appsetting.AppSetting,
) (voice.Selection, error) {
	def := voice.FromSettings(
		findSetting(settings, appsetting.KeyDefaultVoice),
		findSetting(settings, appsetting.KeyVoicevoxURL),
	)
	if chosen == nil {
		return def, nil
	}

	sel, err := voice.NewSelectionFromRef(*chosen, def.VoicevoxURL())
	if err != nil || !voiceExists(ctx, uc.tts, uc.voicevox, sel) {
		return voice.Selection{}, project.ErrInvalidVoice
	}

	return sel, nil
}

// voiceExists は、選んだ声が今あるかを確かめる。録音から作った声は local-tts の登録した声に、VOICEVOX の話者は ENGINE の話者に
// あるかを見て、相手が答えないときは有るとみなす（VoiceUsecase の Save と同じ検査。usecase は他の usecase を呼ばないので、ここにも置く）。
func voiceExists(ctx context.Context, tts LocalTTSClient, vv VoicevoxClient, sel voice.Selection) bool {
	if sel.Engine() == voice.EngineVoicevox {
		speakers, err := vv.Speakers(ctx, sel.VoicevoxURL())

		return err != nil ||
			slices.ContainsFunc(speakers, func(s VoicevoxSpeaker) bool { return s.ID == sel.Speaker() })
	}

	// 名前が空ならモデルの声で、登録は要らない
	if sel.Voice() == "" {
		return true
	}

	status, err := tts.Status(ctx)

	return err != nil || slices.ContainsFunc(status.Voices, func(v TTSVoice) bool { return v.Name == sel.Voice() })
}

// checkNoActiveRequest は、プロジェクトに待ち・作成中・取り消し中の依頼があれば StateConflictError を返す。
// プロジェクトは状態を持たないので、今の状態は空にする（境界では null。設計書の「プロジェクトを削除する」の current_state）。
func (uc *ProjectUsecase) checkNoActiveRequest(ctx context.Context, id project.ID) error {
	states, err := uc.requests.ListStatesByProject(ctx, id)
	if err != nil {
		return fmt.Errorf("list request states: %w", err)
	}

	for _, s := range states {
		if s.IsActive() {
			return &StateConflictError{}
		}
	}

	return nil
}

// cleanUpCreatedFolder は、行を足せなかったときに、Create で作ったフォルダを消し、err と片付けの失敗をまとめて返す。
// 消せなければ後で消すフォルダに入れる。ただし、中身があって消せなかったとき（fs.ErrExist）は入れない。
func (uc *ProjectUsecase) cleanUpCreatedFolder(ctx context.Context, path string, err error) error {
	rmErr := uc.folders.Remove(ctx, path)
	if rmErr == nil {
		return err
	}

	rmErr = fmt.Errorf("remove project folder: %w", rmErr)

	// 中身があって消せなかったときは、利用者のファイルかもしれないので、後で中身ごと消す印も付けない
	if errors.Is(rmErr, fs.ErrExist) {
		return errors.Join(err, rmErr)
	}

	return errors.Join(err, rmErr, uc.scheduleFolderDeletion(ctx, path))
}

// findDefaultTemplates は、既定に選んだテンプレートを取り、保存済みで種類が合うかを確かめる。nil は選んでいない。
// ID の形が違うときと、テンプレートが無いときも、選べないものを選んだとして、その種類の ErrInvalidDefault<種類>TemplateID を返す
// （設計書の検査順の「既定のテンプレートが保存済みで種類が合うか」の INVALID_INPUT）。
func (uc *ProjectUsecase) findDefaultTemplates(
	ctx context.Context,
	rootID, deriveID *string,
) (project.DefaultTemplates, error) {
	var root, derive *template.Template

	if rootID != nil {
		t, err := uc.findDefaultTemplate(ctx, *rootID, project.ErrInvalidDefaultRootTemplateID)
		if err != nil {
			return project.DefaultTemplates{}, err
		}

		root = t
	}

	if deriveID != nil {
		t, err := uc.findDefaultTemplate(ctx, *deriveID, project.ErrInvalidDefaultDeriveTemplateID)
		if err != nil {
			return project.DefaultTemplates{}, err
		}

		derive = t
	}

	return project.NewDefaultTemplates(root, derive)
}

// findDefaultTemplate は、id のテンプレートを取る。ID の形が違うときとテンプレートが無いときは invalid を返す。
func (uc *ProjectUsecase) findDefaultTemplate(
	ctx context.Context,
	id string,
	invalid error,
) (*template.Template, error) {
	tid, err := template.ParseID(id)
	if err != nil {
		return nil, invalid
	}

	t, err := uc.templates.FindByID(ctx, tid)
	if errors.Is(err, template.ErrNotFound) {
		return nil, invalid
	}

	if err != nil {
		return nil, fmt.Errorf("find template: %w", err)
	}

	return t, nil
}

// scheduleFolderDeletion は、path のフォルダを後で消すフォルダ（folder_deletions）に入れる。
func (uc *ProjectUsecase) scheduleFolderDeletion(ctx context.Context, path string) error {
	d, err := folderdeletion.New(path, uc.now())
	if err != nil {
		return err
	}

	if err := uc.folderDeletions.Create(ctx, d); err != nil {
		return fmt.Errorf("create folder deletion: %w", err)
	}

	return nil
}

func newProjectOutput(p *project.Project) ProjectOutput {
	defaults := p.DefaultTemplates()

	return ProjectOutput{
		ID:                      p.ID().String(),
		Name:                    p.Name(),
		Description:             p.Description(),
		DefaultRootTemplateID:   defaults.Root().String(),
		DefaultDeriveTemplateID: defaults.Derive().String(),
		Revision:                p.Revision(),
		CreatedAt:               p.CreatedAt(),
		OpenedAt:                p.OpenedAt(),
	}
}

// osReason は、フォルダの操作のエラーから OS の返した理由だけを取り出す。パスや包みの文は画面に出さない。
func osReason(err error) string {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		return pathErr.Err.Error()
	}

	return err.Error()
}

// findSetting は、設定の一覧から key の値を返す。無ければ空。
func findSetting(settings []*appsetting.AppSetting, key appsetting.Key) string {
	for _, s := range settings {
		if s.Key() == key {
			return s.Value()
		}
	}

	return ""
}
