package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// CreateRequestInput は、作成キューに入れる依頼を作るときの入力（設計書の「作成キューに入れる依頼を作る」）。
// 今受ける kind は root（元の動画）だけ。Agent は nil なら設定の既定にする。
type CreateRequestInput struct {
	Kind        string
	ProjectID   string
	TemplateID  string
	Title       string
	Description string
	Agent       *string
}

// CreateRequestOutput は、作った依頼と動画の ID。
type CreateRequestOutput struct {
	RequestID string
	VideoID   string
}

// RequestOutput は、作成キューの一覧の1件（設計書の「記録を読み取る」の op=queue の依頼）。
// Agent・Instruction・ErrorSummary は、無いときは空。
type RequestOutput struct {
	ID            string
	Kind          string
	State         string
	Title         string
	QueuePosition int64
	Revision      int64
	Origin        string
	Agent         string
	Instruction   string
	ErrorSummary  string
	CreatedAt     time.Time
}

// RequestListOutput は、作成キューの依頼の一覧。
type RequestListOutput struct {
	Items []RequestOutput
}

// RequestUsecase は作成の依頼の操作。
type RequestUsecase struct {
	requests  RequestRepository
	videos    VideoRepository
	projects  ProjectRepository
	templates TemplateRepository
	settings  AppSettingRepository
	tx        TxManager
	notifier  Notifier
	waker     QueueWaker
	now       func() time.Time
}

// RequestRecords は、RequestUsecase が読み書きする記録。
// 依頼を作るときは、動画・プロジェクト・テンプレート・設定の記録も使うので、引数を1つにまとめる。
type RequestRecords struct {
	Requests  RequestRepository
	Videos    VideoRepository
	Projects  ProjectRepository
	Templates TemplateRepository
	Settings  AppSettingRepository
}

// NewRequestUsecase は RequestUsecase を作る。waker は、依頼を足した後に作成の処理役を起こす。
func NewRequestUsecase(records RequestRecords, tx TxManager, notifier Notifier, waker QueueWaker) *RequestUsecase {
	return &RequestUsecase{
		requests:  records.Requests,
		videos:    records.Videos,
		projects:  records.Projects,
		templates: records.Templates,
		settings:  records.Settings,
		tx:        tx,
		notifier:  notifier,
		waker:     waker,
		now:       time.Now,
	}
}

// Create は、元の動画の作成の依頼を作って作成キューに入れる（設計書の「元の動画の作成を頼む」）。
// 設計書の検査順（題 → 解説する内容 → テンプレート）のとおり、テンプレートは ID の形も題と内容の後に確かめる。入力だけで決まる検査を先にし、
// その後に1つのトランザクションの中で、プロジェクトとテンプレートを確かめ、作成中の動画と待ちの依頼を足し、確定の後に画面へ知らせる。
// テンプレートの ID の形が違うときと、テンプレートが無いときは、選べないものを選んだとして request.ErrInvalidTemplateID を返す。
func (uc *RequestUsecase) Create(ctx context.Context, in CreateRequestInput) (*CreateRequestOutput, error) {
	if _, err := request.ParseKind(in.Kind); err != nil {
		return nil, err
	}

	projectID, err := project.ParseID(in.ProjectID)
	if err != nil {
		return nil, err
	}

	if err = video.ValidateTitle(in.Title); err != nil {
		return nil, err
	}

	if err = request.ValidateDescription(in.Description); err != nil {
		return nil, err
	}

	templateID, err := template.ParseID(in.TemplateID)
	if err != nil {
		return nil, request.ErrInvalidTemplateID
	}

	if in.Agent != nil {
		if _, err = request.ResolveAgent(in.Agent, ""); err != nil {
			return nil, err
		}
	}

	var out CreateRequestOutput

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		r, v, txErr := uc.newRootCreate(ctx, projectID, templateID, in)
		if txErr != nil {
			return txErr
		}

		if txErr = uc.videos.Create(ctx, v); txErr != nil {
			return fmt.Errorf("create video: %w", txErr)
		}

		if txErr = uc.requests.Create(ctx, r); txErr != nil {
			return fmt.Errorf("create request: %w", txErr)
		}

		out = CreateRequestOutput{RequestID: r.ID().String(), VideoID: v.ID().String()}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// 確定の後に、作成キューに依頼が加わったことと、マップに作成中の帯が加わったことを知らせる。
	// スマホから頼んだときも PC の画面が取り直せるようにするため。続けて、取り出せるように処理役を起こす
	uc.notifier.QueueChanged(ctx, out.RequestID)
	uc.notifier.MapChanged(ctx, projectID.String())
	uc.waker.Wake()

	return &out, nil
}

// List は、作成キューの依頼を、取り消し済みを除いて待ちの並びの順で返す（設計書の「記録を読み取る」の op=queue）。記録は変えない。
func (uc *RequestUsecase) List(ctx context.Context) (*RequestListOutput, error) {
	queued, err := uc.requests.ListQueue(ctx)
	if err != nil {
		return nil, fmt.Errorf("list queue: %w", err)
	}

	out := RequestListOutput{Items: make([]RequestOutput, 0, len(queued))}
	for _, q := range queued {
		r := q.Request
		out.Items = append(out.Items, RequestOutput{
			ID:            r.ID().String(),
			Kind:          string(r.Kind()),
			State:         string(r.State()),
			Title:         q.Title,
			QueuePosition: r.QueuePosition(),
			Revision:      r.Revision(),
			Origin:        string(r.Origin()),
			Agent:         string(r.Agent()),
			Instruction:   r.Instruction(),
			ErrorSummary:  r.ErrorSummary(),
			CreatedAt:     r.CreatedAt(),
		})
	}

	return &out, nil
}

// newRootCreate は、記録を読んで、作成中の元の動画と待ちの依頼を作る（まだ保存しない）。
func (uc *RequestUsecase) newRootCreate(
	ctx context.Context,
	projectID project.ID,
	templateID template.ID,
	in CreateRequestInput,
) (*request.Request, *video.Video, error) {
	p, err := uc.projects.FindByID(ctx, projectID)
	if err != nil {
		return nil, nil, fmt.Errorf("find project: %w", err)
	}

	t, err := uc.findTemplate(ctx, templateID)
	if err != nil {
		return nil, nil, err
	}

	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list app settings: %w", err)
	}

	agent, err := request.ResolveAgent(in.Agent, findSetting(settings, appsetting.KeyDefaultAgent))
	if err != nil {
		return nil, nil, err
	}

	previousTitle, err := uc.videos.LatestRootTitle(ctx, projectID)
	if err != nil {
		return nil, nil, fmt.Errorf("find latest root video: %w", err)
	}

	maxPosition, err := uc.requests.MaxQueuePosition(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("find max queue position: %w", err)
	}

	now := uc.now()

	v, err := video.NewRoot(projectID, in.Title, now)
	if err != nil {
		return nil, nil, err
	}

	r, err := request.NewRootCreate(request.RootCreate{
		Project:       p,
		Video:         v,
		Template:      t,
		Description:   in.Description,
		PreviousTitle: previousTitle,
		Agent:         agent,
		QueuePosition: maxPosition + 1,
	}, now)
	if err != nil {
		return nil, nil, err
	}

	return r, v, nil
}

// findTemplate は、id のテンプレートを取る。無いときは request.ErrInvalidTemplateID を返す。
func (uc *RequestUsecase) findTemplate(ctx context.Context, id template.ID) (*template.Template, error) {
	t, err := uc.templates.FindByID(ctx, id)
	if errors.Is(err, template.ErrNotFound) {
		return nil, request.ErrInvalidTemplateID
	}

	if err != nil {
		return nil, fmt.Errorf("find template: %w", err)
	}

	return t, nil
}
