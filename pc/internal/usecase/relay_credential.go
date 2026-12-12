package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
)

// DeployRelayCredentialInput は、配備の命令の引数（設計書の「取り次ぎ役と画面を配備する（配備の命令）」の要求の項目）。
type DeployRelayCredentialInput struct {
	PublicHost string
	Rekey      bool
	DryRun     bool
}

// RelayCredentialOutput は、配備の結果。VersionID は Workers の版の ID で、DryRun のときは空。
// Secrets は今回 Worker に入れた秘密の値の名前（値は入れない）で、入れなければ空。
// FreshPCID は、pc_id を今回新しく作ったか（初めての配備）。DryRun で新しく作った pc_id は保管に書かないので、本番の配備では別に作る。
type RelayCredentialOutput struct {
	VersionID string
	PublicURL string
	PCID      string
	Secrets   []string
	DryRun    bool
	FreshPCID bool
	// RelayNextKept は、relay と同じ relay_next を配備の後に消せず、残ったか。次の配備は秘密の値を送り直す。
	RelayNextKept bool
	// PCIDChanged は、dry-run でなく、配備した pc_id のスマホをまだ外していないか（「まだ外していない」印が今回の pc_id）。
	// 新しい pc_id の取り次ぎ役は記録が空なので、配備の命令は PC のスマホを全て外し、FinishUnpair で印を消す（設計書の
	// 「取り次ぎ役と画面を配備し、PCの鍵を作り直す」の2）。1回目の配備が失敗した後のやり直しでも true で、外した後の配備し直しと
	// --rekey は false。人が決めた（2026-12-09、PR #254 の質問で答えた）
	PCIDChanged bool
}

// RelayCredentialUsecase は、取り次ぎ役と画面を配備し、取り次ぎ役への接続の資格情報を relay_next に置く。
type RelayCredentialUsecase struct {
	credentials RelayCredentialStore
	wrangler    WranglerClient
	random      io.Reader
}

// NewRelayCredentialUsecase は RelayCredentialUsecase を作る。
func NewRelayCredentialUsecase(credentials RelayCredentialStore, wrangler WranglerClient) *RelayCredentialUsecase {
	return &RelayCredentialUsecase{credentials: credentials, wrangler: wrangler, random: rand.Reader}
}

// Deploy は、住所の形・wrangler のログイン・住所のゾーンの順に確かめてから、資格情報を決めて relay_next に書き、配備する
// （設計書の「取り次ぎ役と画面を配備し、PCの鍵を作り直す」の1〜5）。relay_next は relay へ移さない（PC アプリが次につないだときに移す）。
// DryRun なら資格情報の保管に書かず、wrangler deploy --dry-run で確かめるだけにする。
func (uc *RelayCredentialUsecase) Deploy(
	ctx context.Context,
	in DeployRelayCredentialInput,
) (*RelayCredentialOutput, error) {
	host, err := relaycredential.ParseHost(in.PublicHost)
	if err != nil {
		return nil, err
	}

	if loginErr := uc.wrangler.CheckLogin(ctx); loginErr != nil {
		return nil, fmt.Errorf("check wrangler login: %w", loginErr)
	}

	found, err := uc.wrangler.HasZone(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("find zone: %w", err)
	}

	if !found {
		return nil, ErrDomainNotFound
	}

	// 資格情報の保管に書く前に、Worker に FCM の鍵があるかを確かめる（確かめられなければ何も変えずに止める）
	hasFCM, err := uc.wrangler.HasSecret(ctx, relaycredential.NameFCMServiceAccount)
	if err != nil {
		return nil, fmt.Errorf("find worker secret: %w", err)
	}

	current, next, err := uc.findCredentials(ctx)
	if err != nil {
		return nil, err
	}

	cred, sendSecrets, err := relaycredential.Plan(host, current, next, in.Rekey, uc.random)
	if err != nil {
		return nil, fmt.Errorf("plan relay credential: %w", err)
	}

	if saveErr := uc.saveRelayNext(ctx, in, sendSecrets, cred); saveErr != nil {
		return nil, saveErr
	}

	pending, err := uc.markUnpair(ctx, in, current, next, cred)
	if err != nil {
		return nil, err
	}

	secrets := secretsToSend(cred, sendSecrets, hasFCM)

	versionID, err := uc.wrangler.Deploy(ctx, WranglerDeployment{Host: host, Secrets: secrets, DryRun: in.DryRun})
	if err != nil {
		return nil, fmt.Errorf("deploy: %w", err)
	}

	// 今回の資格情報が relay と同じなら、残っていた relay_next（前の別の住所への配備の失敗の残りなど）は要らないので消す。
	// 配備の後に消す（前に消すと、今回の配備が失敗したとき、Worker に別の値が残っていても次の配備が送らなくなる）。
	// 人が決めた（2026-12-09、PR #241 の2回目の見直しの質問で答えた）
	kept := false
	if !in.DryRun && next != nil && cred.Equal(current) {
		kept = uc.credentials.DeleteRelayNext(ctx) != nil
	}

	return &RelayCredentialOutput{
		RelayNextKept: kept,
		VersionID:     versionID,
		PublicURL:     host.URL(),
		PCID:          cred.PCID(),
		Secrets:       slices.Sorted(maps.Keys(secrets)),
		DryRun:        in.DryRun,
		FreshPCID:     !sameID(current, cred) && !sameID(next, cred),
		PCIDChanged:   pending,
	}, nil
}

// FinishUnpair は、pcID のスマホを外せたので「まだ外していない」印を消す（配備の命令がスマホを外した後に呼ぶ）。
// 印が別の pc_id のもの（その後に別の住所へ配備した）なら残す。
func (uc *RelayCredentialUsecase) FinishUnpair(ctx context.Context, pcID string) error {
	mark, err := uc.credentials.FindUnpairMark(ctx)
	if err != nil {
		return fmt.Errorf("find unpair mark: %w: %w", ErrKeyringFailed, err)
	}

	if mark != pcID {
		return nil
	}

	if err := uc.credentials.DeleteUnpairMark(ctx); err != nil {
		return fmt.Errorf("delete unpair mark: %w: %w", ErrKeyringFailed, err)
	}

	return nil
}

// findCredentials は、資格情報の保管の relay と relay_next を読む。無い（ErrNotFound）ものは nil にし、初めての配備として扱う。
// 読めなければ ErrKeyringFailed で包む。
func (uc *RelayCredentialUsecase) findCredentials(
	ctx context.Context,
) (*relaycredential.Credential, *relaycredential.Credential, error) {
	current, err := uc.credentials.FindRelay(ctx)
	if err != nil && !errors.Is(err, relaycredential.ErrNotFound) {
		return nil, nil, fmt.Errorf("find relay: %w: %w", ErrKeyringFailed, err)
	}

	next, err := uc.credentials.FindRelayNext(ctx)
	if err != nil && !errors.Is(err, relaycredential.ErrNotFound) {
		return nil, nil, fmt.Errorf("find relay_next: %w: %w", ErrKeyringFailed, err)
	}

	return current, next, nil
}

// saveRelayNext は、dry-run でなく秘密の値を送るときに、cred を relay_next に書く。秘密の値を送らないとき（relay を
// そのまま使い、relay_next が無いとき）は、変えるものが無いので書かない。書くと次の配備が relay_next を見て、送らなくて
// よい秘密の値を送り直すことになる（設計書の「2回目からは空」）
func (uc *RelayCredentialUsecase) saveRelayNext(
	ctx context.Context,
	in DeployRelayCredentialInput,
	sendSecrets bool,
	cred *relaycredential.Credential,
) error {
	if in.DryRun || !sendSecrets {
		return nil
	}

	if err := uc.credentials.SaveRelayNext(ctx, cred); err != nil {
		return fmt.Errorf("save relay_next: %w: %w", ErrKeyringFailed, err)
	}

	return nil
}

// markUnpair は、配備する cred の pc_id のスマホをまだ外していないかを返す（dry-run は資格情報の保管に書かないので false）。
// pc_id を今回新しく作ったときは、配備の前に「まだ外していない」印を置く。印は配備が失敗しても残るので、やり直しの配備が
// 成功したときにも外せる。印は FinishUnpair で消すので、外した後の配備し直しでは外さない。人が決めた（2026-12-09、
// PR #254 の質問で答えた）。印が残ったままの --rekey は、その pc_id のスマホをまだ外していないので外し、印の置き場は
// relay_next と並べて資格情報の保管にする（人が決めた（2026-12-09、PR #254 の質問で答えた））
func (uc *RelayCredentialUsecase) markUnpair(
	ctx context.Context,
	in DeployRelayCredentialInput,
	current, next, cred *relaycredential.Credential,
) (bool, error) {
	if in.DryRun {
		return false, nil
	}

	if !sameID(current, cred) && !sameID(next, cred) {
		if err := uc.credentials.SaveUnpairMark(ctx, cred.PCID()); err != nil {
			return false, fmt.Errorf("save unpair mark: %w: %w", ErrKeyringFailed, err)
		}

		return true, nil
	}

	mark, err := uc.credentials.FindUnpairMark(ctx)
	if err != nil {
		return false, fmt.Errorf("find unpair mark: %w: %w", ErrKeyringFailed, err)
	}

	return mark == cred.PCID(), nil
}

// secretsToSend は、今回 Worker に入れる秘密の値を返す。入れるものが無ければ nil。PC の2つは sendSecrets のときだけ入れる。
// FCM_SERVICE_ACCOUNT は、Worker に無いときだけ空の文字列を入れ（required にあるので、無いままでは引き継げずに配備が止まる）、
// あるときは入れずに引き継ぐ（入れると Worker にある FCM の鍵を上書きする）。表 relay_wrangler_config の secrets。
func secretsToSend(cred *relaycredential.Credential, sendSecrets, hasFCM bool) map[string]string {
	secrets := map[string]string{}
	if sendSecrets {
		maps.Copy(secrets, cred.Secrets())
	}

	if !hasFCM {
		secrets[relaycredential.NameFCMServiceAccount] = ""
	}

	if len(secrets) == 0 {
		return nil
	}

	return secrets
}

// sameID は、保管にあった資格情報 have が cred と同じ pc_id かを返す。have が無ければ false。
func sameID(have, cred *relaycredential.Credential) bool {
	return have != nil && have.PCID() == cred.PCID()
}
