package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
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
type RelayCredentialOutput struct {
	VersionID string
	PublicURL string
	PCID      string
	Secrets   []string
	DryRun    bool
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

	// 無い（ErrNotFound）ときは nil のままにし、初めての配備として扱う
	current, err := uc.credentials.FindRelay(ctx)
	if err != nil && !errors.Is(err, relaycredential.ErrNotFound) {
		return nil, fmt.Errorf("find relay: %w: %w", ErrKeyringFailed, err)
	}

	next, err := uc.credentials.FindRelayNext(ctx)
	if err != nil && !errors.Is(err, relaycredential.ErrNotFound) {
		return nil, fmt.Errorf("find relay_next: %w: %w", ErrKeyringFailed, err)
	}

	cred, sendSecrets, err := relaycredential.Plan(host, current, next, in.Rekey, uc.random)
	if err != nil {
		return nil, fmt.Errorf("plan relay credential: %w", err)
	}

	if !in.DryRun {
		if saveErr := uc.credentials.SaveRelayNext(ctx, cred); saveErr != nil {
			return nil, fmt.Errorf("save relay_next: %w: %w", ErrKeyringFailed, saveErr)
		}
	}

	var secrets map[string]string
	if sendSecrets {
		secrets = cred.Secrets()
	}

	versionID, err := uc.wrangler.Deploy(ctx, WranglerDeployment{Host: host, Secrets: secrets, DryRun: in.DryRun})
	if err != nil {
		return nil, fmt.Errorf("deploy: %w", err)
	}

	names := make([]string, 0, len(secrets))
	for name := range secrets {
		names = append(names, name)
	}

	slices.Sort(names)

	return &RelayCredentialOutput{
		VersionID: versionID,
		PublicURL: host.URL(),
		PCID:      cred.PCID(),
		Secrets:   names,
		DryRun:    in.DryRun,
	}, nil
}
