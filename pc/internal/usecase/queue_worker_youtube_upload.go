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

// canceledQueryTimeout は、取り消した後に送信先の場所へ届き終えたかを問い合わせる時間の上限。
const canceledQueryTimeout = 10 * time.Second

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

	// 話者の名前は描く前に読み、VOICEVOX ENGINE が止まっていれば待たせずに失敗にする
	characters, o := w.voiceCharacters(ctx, p, v)
	if o != nil {
		return *o
	}

	folder := filepath.Join(p.FolderPath(), filepath.FromSlash(v.FolderName()))
	file := request.FormatMP4.OutputPath(folder)

	if o = w.exportForUpload(ctx, r, v, folder); o != nil {
		return *o
	}

	// 書き出した後は、MP4 の内容の版は今の内容の版と等しい
	revision := v.ContentRevision()
	meta := youtubeupload.NewMetadata(v.Title(), p.Name(), w.pageURL(ctx, p.ID()), characters)

	stat, err := w.clients.Files.StatFile(ctx, file)
	if err != nil {
		return failed("MP4のファイルを読めない: " + err.Error())
	}

	mp4 := request.UploadFile{Revision: revision, Size: stat.Size, ModifiedAt: stat.ModifiedAt}

	id, err := w.sendToYouTube(ctx, r, token, YouTubeUploadStart{File: file, Metadata: meta}, mp4)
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
// （設計書の手順1）。版が今の版でも MP4 のファイルが無ければ描き直す。動画のフォルダ folder の out/ に書き出す。書き出せなければ失敗か取り消しの結果を返す。
func (w *QueueWorker) exportForUpload(
	ctx context.Context, r *request.Request, v *video.Video, folder string,
) *outcome {
	if revision, ok := v.MP4Revision(); ok && revision == v.ContentRevision() {
		_, err := w.clients.Files.StatFile(ctx, request.FormatMP4.OutputPath(folder))
		if err == nil {
			return nil
		}

		// 版が今の版でも、学習者が MP4 を消していれば描き直す
		if !errors.Is(err, ErrFileMissing) {
			o := failed("MP4のファイルを読めない: " + err.Error())

			return &o
		}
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

// voiceCharacters は、動画の声（最後にナレーションを作った声。videos.voice）が VOICEVOX の話者なら、説明文の表記に使う
// キャラクターの名前を返す（設計書の「YouTubeに動画を上げる」の snippet.description）。声を記録する前に作った動画は、
// プロジェクトの声で代える。読めなければ失敗の結果を返す。
func (w *QueueWorker) voiceCharacters(ctx context.Context, p *project.Project, v *video.Video) ([]string, *outcome) {
	settings, err := w.records.Settings.List(ctx)
	if err != nil {
		o := failed(fmt.Sprintf("設定を読めない: %v", err))

		return nil, &o
	}

	ref := v.Voice()
	if ref == "" {
		ref = p.Voice()
	}

	sel := voice.FromSettings(ref, findSetting(settings, appsetting.KeyVoicevoxURL))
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
// （設計書の手順2）。記録した場所に送っていた MP4 が今の MP4 mp4 と違えば（同じ版で描き直したときも）、続きから送ると
// 別の中身が混ざるので使わず、捨てる前に届き終えていたかを確かめる（discardUpload）。
func (w *QueueWorker) sendToYouTube(
	ctx context.Context, r *request.Request, token string, upload YouTubeUploadStart, mp4 request.UploadFile,
) (string, error) {
	if id, resumed, err := w.resumeUpload(ctx, r, token, upload.File, mp4); resumed {
		return id, err
	}

	url, err := w.clients.YouTube.StartUpload(ctx, token, upload)
	if err != nil {
		return "", err
	}

	if err = w.keepUploadURL(ctx, r, url, mp4); err != nil {
		return "", err
	}

	id, err := w.clients.YouTube.SendUpload(ctx, token, url, upload.File)

	return w.checkCanceledSend(ctx, token, sentTo{url: url, size: mp4.Size}, id, err)
}

// resumeUpload は、記録した送信先の場所に今の MP4 mp4 を送っていたなら、続きから送って、その結果と true を返す。場所が無いか
// 失効していれば false を返す（新しく始める）。違う MP4 を送っていた場所は、捨てる前に届き終えていたかを確かめ（discardUpload）、
// 今の版の動画が届き終えていればその ID と true を、確かめられなければ誤りと true を返す。
func (w *QueueWorker) resumeUpload(
	ctx context.Context, r *request.Request, token, file string, mp4 request.UploadFile,
) (string, bool, error) {
	saved := r.Upload()
	if saved.URL == "" {
		return "", false, nil
	}

	if !saved.File.Same(mp4) {
		id, err := w.discardUpload(ctx, r, token, mp4.Revision)
		if err != nil || id != "" {
			return id, true, err
		}

		return "", false, nil
	}

	id, err := w.clients.YouTube.SendUpload(ctx, token, saved.URL, file)
	if !errors.Is(err, ErrYouTubeUploadExpired) {
		id, err = w.checkCanceledSend(ctx, token, sentTo{url: saved.URL, size: saved.File.Size}, id, err)

		return id, true, err
	}

	w.logQuietly(ctx, r.ID(), requestlog.LevelWarn, "送信先の場所が失効したため、最初から送り直す")

	return "", false, nil
}

// sentTo は、本体を送った送信先の場所と、送った MP4 の大きさ。
type sentTo struct {
	url  string
	size int64
}

// keepUploadURL は、送信先の場所 url（空なら捨てる）と、そこへ送る MP4 を記録する。記録できない場所で送ると、もう一度
// 試したときに続きから送れず、同じ動画を2本上げてしまうので、記録できなければ誤りを返して送らない。
func (w *QueueWorker) keepUploadURL(ctx context.Context, r *request.Request, url string, mp4 request.UploadFile) error {
	if err := r.KeepUploadURL(url, mp4); err != nil {
		return fmt.Errorf("keep upload url: %w", err)
	}

	if err := w.records.Params.UpdateParams(context.WithoutCancel(ctx), r); err != nil {
		return fmt.Errorf("save upload url: %w", err)
	}

	return nil
}

// discardUpload は、今の MP4 と違う MP4 を送っていた記録の場所に、届き終えていたかを1回だけ問い合わせる。届き終えていて、
// 送っていた MP4 の版が今の内容の版 revision と同じなら（同じ版で描き直しただけなら）、同じ中身を2本上げないよう、その ID を
// 返す（上げた結果にする）。版が古ければ、その動画を送っていた版で youtube_uploads に記録し、場所を捨てて空の ID を返す
// （記録した行は、続けて上げる今の版の動画で今の行でなくなる）。問い合わせられなければ、届いていたかが分からないので、
// 場所を残して誤りを返す（新しく始めない）。
func (w *QueueWorker) discardUpload(
	ctx context.Context,
	r *request.Request,
	token string,
	revision int64,
) (string, error) {
	saved := r.Upload()

	id, err := w.clients.YouTube.UploadStatus(ctx, token, saved.URL, saved.File.Size)
	if err != nil && !errors.Is(err, ErrYouTubeUploadExpired) {
		return "", err
	}

	if id != "" && saved.File.Revision == revision {
		w.logQuietly(ctx, r.ID(), requestlog.LevelInfo, "前の送信先の場所で同じ版の動画が上がっていたため、上げ直さない: "+id)

		return id, nil
	}

	if id != "" {
		if err = w.recordDiscardedUpload(ctx, r, id, saved.File.Revision); err != nil {
			return "", err
		}
	}

	w.logQuietly(ctx, r.ID(), requestlog.LevelWarn, "MP4が前に送っていたものと違うため、前の送信先の場所を捨てて最初から送る")

	return "", w.keepUploadURL(ctx, r, "", request.UploadFile{})
}

// recordDiscardedUpload は、捨てる場所で届き終えていた動画 id を、送っていた MP4 の版 revision で記録する。
func (w *QueueWorker) recordDiscardedUpload(ctx context.Context, r *request.Request, id string, revision int64) error {
	parsed, err := youtubeupload.ParseID(id)
	if err != nil {
		return fmt.Errorf("parse discarded youtube video id: %w", err)
	}

	u, err := youtubeupload.New(parsed, r.VideoID(), r.ProjectID(), revision, w.now())
	if err != nil {
		return fmt.Errorf("new discarded youtube upload: %w", err)
	}

	if err = w.records.YouTubeUploads.Create(context.WithoutCancel(ctx), u); err != nil {
		return fmt.Errorf("record discarded youtube upload: %w", err)
	}

	w.logQuietly(ctx, r.ID(), requestlog.LevelInfo, "前の送信先の場所で上がっていた動画を記録した: "+id)

	return nil
}

// checkCanceledSend は、本体の送信を取り消しか PC アプリの終了で止めたとき、送信先の場所 to に届き終えていたかを1回だけ
// 問い合わせる（公開の設計の「YouTubeに動画を上げる」の canceling と unknown の行）。届き終えていれば ID を返す（取り消しより先に
// 上がった動画を記録できるように）。ほかのときは id と err をそのまま返す。
func (w *QueueWorker) checkCanceledSend(
	ctx context.Context,
	token string,
	to sentTo,
	id string,
	err error,
) (string, error) {
	if !errors.Is(err, ErrYouTubeCanceled) {
		return id, err
	}

	qctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), canceledQueryTimeout)
	defer cancel()

	done, qerr := w.clients.YouTube.UploadStatus(qctx, token, to.url, to.size)
	if qerr != nil || done == "" {
		return id, err
	}

	return done, nil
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

	u, err := youtubeupload.New(o.youtubeVideoID, r.VideoID(), r.ProjectID(), o.contentRevision, now)
	if err != nil {
		return fmt.Errorf("new youtube upload: %w", err)
	}

	// YouTube に送った題を記録する（反映で今の題と比べて、題を変える依頼を作るため）
	if o.title != "" {
		if err = u.ChangeTitle(youtubeupload.NewTitle(o.title)); err != nil {
			return fmt.Errorf("record youtube title: %w", err)
		}
	}

	if err = w.records.YouTubeUploads.Create(ctx, u); err != nil {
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

// pageURL は、YouTube の説明文に入れる公開ページの住所を返す（設計書の「YouTubeに上げる・YouTubeの設定を変える」の2）。
// プロジェクトの公開の設定が無いか、取り次ぎ役をまだ配備していないか、読めなければ空にする（説明文は名前と表記だけにする）。
func (w *QueueWorker) pageURL(ctx context.Context, id project.ID) string {
	pub, err := w.records.Publications.FindByProject(ctx, id)
	if err != nil {
		return ""
	}

	cred, err := w.clients.Relay.FindRelay(ctx)
	if err != nil {
		return ""
	}

	return pageURLOf(cred, pub.Slug())
}
