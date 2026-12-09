package usecase

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// YouTube に上げる依頼の失敗の要約（公開の設計の「YouTubeに動画を上げる」の応答と状態の対応の理由）。
const (
	summaryYouTubeNotConnected = "YouTubeのアカウントがつながっていない。設定でつないでからもう一度試す"
	summaryYouTubeAuth         = "YouTubeの許可が切れた。設定でYouTubeのアカウントをつなぎ直してからもう一度試す"
	summaryYouTubeQuota        = "YouTubeの1日の上限に当たった。太平洋時間の0時を過ぎてからもう一度試す"
	summaryYouTubeMetadata     = "YouTubeが題か説明文を受けなかった。動画の題を直してからもう一度試す"
	summaryYouTubeUnknown      = "送った後にYouTubeの答えが届かなかった。もう一度試すと、上がっていたかを確かめる"
	summaryVoicevoxSpeaker     = "VOICEVOXの話者の名前を読めないため、説明文の表記を作れない。VOICEVOX ENGINEを起動してからもう一度試す"
)

// youtubeFailures は、YouTube に送れなかった理由と、失敗の要約の対応。表に無い誤りは「YouTubeに送れない」にする。
var youtubeFailures = []struct {
	err     error
	summary string
}{
	{err: ErrYouTubeAuthRequired, summary: summaryYouTubeAuth},
	{err: ErrYouTubeQuotaExceeded, summary: summaryYouTubeQuota},
	{err: ErrYouTubeInvalidMetadata, summary: summaryYouTubeMetadata},
	{err: ErrYouTubeResultUnknown, summary: summaryYouTubeUnknown},
}

// runYouTubeUpload は、完了の動画を MP4 にして YouTube に限定公開で上げる（公開の設計の「YouTubeに上げる・YouTubeの設定を変える」の
// 1〜2。作成の AI を通さない）。検査は許可の有無、MP4 の有無と内容の版の順にする（「YouTubeに動画を上げる」の検査順）。
// 送信先の場所は本体を送る前に記録し、もう一度試すと続きから送るか、終わっていたかを確かめる。
func (w *QueueWorker) runYouTubeUpload(ctx context.Context, r *request.Request) outcome {
	token, o := w.youtubeAccessToken(ctx)
	if o != nil {
		return *o
	}

	p, err := w.records.Projects.FindByID(ctx, r.ProjectID())
	if err != nil {
		return failed(fmt.Sprintf("プロジェクトを読めない: %v", err))
	}

	v, err := w.records.Videos.FindByID(ctx, r.VideoID())
	if err != nil {
		return failed(fmt.Sprintf("動画を読めない: %v", err))
	}

	if v.State() != video.StateReady {
		return failed("動画が完了していないか削除されたため上げられない")
	}

	folder := filepath.Join(p.FolderPath(), filepath.FromSlash(v.FolderName()))
	file := request.FormatMP4.OutputPath(folder)

	if o = w.exportForUpload(ctx, r, v, folder); o != nil {
		return *o
	}

	characters, o := w.voiceCharacters(ctx, p)
	if o != nil {
		return *o
	}

	// 書き出した後は、MP4 の内容の版は今の内容の版と等しい
	revision := v.ContentRevision()
	meta := youtubeupload.NewMetadata(v.Title(), p.Name(), "", characters)

	id, err := w.sendToYouTube(ctx, r, token, YouTubeUploadStart{File: file, Metadata: meta}, revision)
	if err != nil {
		return w.youtubeFailed(ctx, r, err)
	}

	parsed, err := youtubeupload.ParseID(id)
	if err != nil {
		return failed("YouTubeが返した動画のIDが読めない: " + id)
	}

	return outcome{kind: outcomeDone, youtubeVideoID: parsed, contentRevision: revision, title: v.Title()}
}

// youtubeAccessToken は、資格情報の保管の OAuth クライアントと更新用の鍵で、アクセスの鍵を得る。得られなければ失敗の結果を返す。
func (w *QueueWorker) youtubeAccessToken(ctx context.Context) (string, *outcome) {
	client, err := w.clients.Credentials.FindYouTubeClient(ctx)
	if err != nil {
		return "", w.credentialFailed(err)
	}

	account, err := w.clients.Credentials.FindYouTubeAccount(ctx)
	if err != nil {
		return "", w.credentialFailed(err)
	}

	token, err := w.clients.YouTube.Refresh(ctx, client, account.RefreshToken())
	if err != nil {
		o := w.youtubeFailed(ctx, nil, err)

		return "", &o
	}

	return token, nil
}

// credentialFailed は、資格情報の保管を読めなかったときの結果を返す。つないでいなければ、設定でつなぐことを示す。
func (*QueueWorker) credentialFailed(err error) *outcome {
	o := failed("資格情報の保管を読めない: " + err.Error())
	if errors.Is(err, youtubeaccount.ErrClientMissing) || errors.Is(err, youtubeaccount.ErrNotFound) {
		o = failed(summaryYouTubeNotConnected)
	}

	return &o
}

// exportForUpload は、動画の最後に MP4 を書き出したときの内容の版が今の内容の版でなければ、先に MP4 を書き出す
// （設計書の手順1）。動画のフォルダ folder の out/ に書き出す。書き出せなければ失敗か取り消しの結果を返す。
func (w *QueueWorker) exportForUpload(
	ctx context.Context, r *request.Request, v *video.Video, folder string,
) *outcome {
	if revision, ok := v.MP4Revision(); ok && revision == v.ContentRevision() {
		return nil
	}

	text, err := w.clients.Commands.RenderMP4(ctx, folder, request.FormatMP4.OutputPath(folder))
	if o, stopped := stoppedOutcome(ctx); stopped {
		return &o
	}

	if err != nil {
		w.logQuietly(ctx, r.ID(), requestlog.LevelError, err.Error())

		o := failed("MP4を書き出せない: " + lastLine(err.Error()))

		return &o
	}

	w.logQuietly(ctx, r.ID(), requestlog.LevelInfo, text)

	// MP4 のファイルはもうできているので、この後に取り消しや停止が来ても版は写す（書き出しの依頼と同じ扱い）
	if err = w.markMP4Exported(context.WithoutCancel(ctx), v); err != nil {
		o := failed("MP4を書き出したことを記録できない: " + lastLine(err.Error()))

		return &o
	}

	return nil
}

// voiceCharacters は、プロジェクトの声が VOICEVOX の話者なら、説明文の表記に使うキャラクターの名前を返す
// （設計書の「YouTubeに動画を上げる」の snippet.description）。読めなければ失敗の結果を返す。
func (w *QueueWorker) voiceCharacters(ctx context.Context, p *project.Project) ([]string, *outcome) {
	settings, err := w.records.Settings.List(ctx)
	if err != nil {
		o := failed(fmt.Sprintf("設定を読めない: %v", err))

		return nil, &o
	}

	sel := voice.FromSettings(p.Voice(), findSetting(settings, appsetting.KeyVoicevoxURL))
	if sel.Engine() != voice.EngineVoicevox {
		return nil, nil
	}

	speakers, err := w.clients.Voicevox.Speakers(ctx, sel.VoicevoxURL())
	if err != nil {
		o := failed(summaryVoicevoxSpeaker)

		return nil, &o
	}

	for _, s := range speakers {
		if s.ID == sel.Speaker() {
			return []string{s.Name}, nil
		}
	}

	o := failed("VOICEVOXの話者（ID " + strconv.FormatInt(sel.Speaker(), 10) + "）が見つからないため、説明文の表記を作れない")

	return nil, &o
}

// sendToYouTube は、記録した送信先の場所があれば続きから送り、無いか失効していれば新しく送信を始めて、場所を記録してから本体を送る
// （設計書の手順2）。記録した場所が、いま送る MP4 の内容の版 revision のものでなければ、前の MP4 の場所なので使わない
// （書き出し直した後に続きから送ると、前の MP4 の動画を今の版として記録してしまう）。
func (w *QueueWorker) sendToYouTube(
	ctx context.Context, r *request.Request, token string, upload YouTubeUploadStart, revision int64,
) (string, error) {
	if saved := r.Upload(); saved.URL != "" && saved.Revision == revision {
		id, err := w.clients.YouTube.SendUpload(ctx, token, saved.URL, upload.File)
		if !errors.Is(err, ErrYouTubeUploadExpired) {
			return id, err
		}

		w.logQuietly(ctx, r.ID(), requestlog.LevelWarn, "送信先の場所が失効したため、最初から送り直す")
	}

	url, err := w.clients.YouTube.StartUpload(ctx, token, upload)
	if err != nil {
		return "", err
	}

	if err = r.KeepUploadURL(url, revision); err != nil {
		return "", fmt.Errorf("keep upload url: %w", err)
	}

	// 記録できない場所で送ると、もう一度試したときに続きから送れず、同じ動画を2本上げてしまうので、送らない
	if err = w.records.Params.UpdateParams(context.WithoutCancel(ctx), r); err != nil {
		return "", fmt.Errorf("save upload url: %w", err)
	}

	return w.clients.YouTube.SendUpload(ctx, token, url, upload.File)
}

// youtubeFailed は、YouTube に送れなかったときの結果を決め、理由をログに残す。r が nil（依頼を読む前）ならログに残さない。
func (w *QueueWorker) youtubeFailed(ctx context.Context, r *request.Request, err error) outcome {
	if o, stopped := stoppedOutcome(ctx); stopped {
		return o
	}

	if r != nil {
		w.logQuietly(ctx, r.ID(), requestlog.LevelError, err.Error())
	}

	for _, f := range youtubeFailures {
		if errors.Is(err, f.err) {
			return failed(f.summary)
		}
	}

	return failed("YouTubeに送れない: " + err.Error())
}

// recordYouTubeUpload は、上げ終えた動画の行を今の行として加え、同じ動画の前の行を今の行でなくす（設計書の手順3）。
// 呼び手のトランザクションの中で呼ぶ。上げ終えていなければ何もしない。
func (w *QueueWorker) recordYouTubeUpload(ctx context.Context, r *request.Request, o outcome, now time.Time) error {
	if o.youtubeVideoID == "" {
		return nil
	}

	u := youtubeupload.New(o.youtubeVideoID, r.VideoID(), r.ProjectID(), o.contentRevision, now)
	if err := w.records.YouTubeUploads.Create(ctx, u); err != nil {
		return fmt.Errorf("record youtube upload: %w", err)
	}

	return nil
}

// settleYouTubeUpload は、上げ終えた依頼を、上げた動画の行を記録してから完了にする（設計書の「YouTubeに動画を上げる」の
// 応答と状態の対応の「youtube_uploadsを保存してから完了にする」）。
func (w *QueueWorker) settleYouTubeUpload(ctx context.Context, r *request.Request, o outcome, now time.Time) error {
	if err := w.recordYouTubeUpload(ctx, r, o, now); err != nil {
		return err
	}

	if err := r.CompleteYouTubeUpload(o.youtubeVideoID, now); err != nil {
		return err
	}

	return w.appendLog(ctx, r.ID(), requestlog.LevelInfo, "YouTubeに上げた: "+o.youtubeVideoID.String())
}
