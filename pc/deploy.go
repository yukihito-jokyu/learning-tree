package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// deployArg は、アプリを配備の命令として起動する引数（設計書の「取り次ぎ役と画面を配備する（配備の命令）」）。
	// <アプリの実行ファイル> deploy --public-host 公開の住所 [--rekey] [--dry-run]
	deployArg = "deploy"

	// cloudflareAPI は、ゾーンを調べる Cloudflare の API の根。
	cloudflareAPI = "https://api.cloudflare.com/client/v4"
	// cloudflareTimeout は、Cloudflare の API の答えを待つ上限。
	cloudflareTimeout = 30 * time.Second
)

// 配備の命令の終了値（設計書の「エラーと終了値」）。
const (
	exitDeployed       = 0
	exitUsage          = 1
	exitWranglerLogin  = 2
	exitDomainNotFound = 3
	exitDeployFailed   = 4
	exitKeyringFailed  = 5
)

// printDeployed は、配備した結果（設計書の deployed）を出す。秘密の値は名前だけを出す。
func printDeployed(out *usecase.RelayCredentialOutput, stdout io.Writer) {
	names := strings.Join(out.Secrets, " ")
	if names == "" {
		names = "（なし。前の値のまま）"
	}

	head := "配備しました。PC アプリが次に取り次ぎ役につないだときに、新しい資格情報へ切り替えます。"
	if out.DryRun {
		head = "dry-run: 上げずに確かめました。資格情報の保管には書いていません。"
	}

	_, _ = fmt.Fprintln(stdout, head)
	if !out.DryRun {
		_, _ = fmt.Fprintf(stdout, "version_id: %s\n", out.VersionID)
	}

	pcID := out.PCID
	if out.DryRun && out.FreshPCID {
		pcID += "（dry-run の仮の値。本番の配備では新しく作る）"
	}

	_, _ = fmt.Fprintf(stdout, "public_url: %s\npc_id: %s\nsecrets: %s\n", out.PublicURL, pcID, names)

	if out.RelayNextKept {
		_, _ = fmt.Fprintln(stdout, "注意: 資格情報の保管の relay_next を消せませんでした。次の配備は秘密の値を送り直します。")
	}
}

// parseDeployArgs は、配備の命令の引数を読む。知らない引数・余った引数・公開の住所が無いときは、使い方を出して false を返す。
// 住所の形は usecase が確かめる。
func parseDeployArgs(args []string, stderr io.Writer) (usecase.DeployRelayCredentialInput, bool) {
	var in usecase.DeployRelayCredentialInput

	fs := flag.NewFlagSet(deployArg, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&in.PublicHost, "public-host", "", "公開の住所（例 study.example.com）。公開ページ・PC・スマホアプリの窓口をこの1つで受ける")
	fs.BoolVar(&in.Rekey, "rekey", false, "PC の鍵を作り直す")
	fs.BoolVar(&in.DryRun, "dry-run", false, "上げずに確かめる。資格情報の保管にも書かない")

	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "USAGE: learning-tree deploy --public-host 公開の住所 [--rekey] [--dry-run]")

		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return in, false
	}

	if fs.NArg() > 0 || in.PublicHost == "" {
		fs.Usage()

		return in, false
	}

	return in, true
}

// reportDeployError は、止まった理由を設計書のコードで出し、終了値を返す。
func reportDeployError(err error, host string, stderr io.Writer) int {
	write := func(code int, format string, a ...any) int {
		_, _ = fmt.Fprintf(stderr, format+"\n", a...)

		return code
	}

	// Ctrl-C などで止めたときは、止めた時点によっては新しい版が上がっている
	if errors.Is(err, context.Canceled) {
		return write(exitDeployFailed,
			"DEPLOY_FAILED: 配備を止めました。止めた時点によっては、Cloudflare が新しい版になっていることがあります。もう一度実行するとやり直せます。")
	}

	if deployErr, ok := errors.AsType[*usecase.DeployError](err); ok {
		return write(exitDeployFailed,
			"DEPLOY_FAILED: 配備に失敗しました。Cloudflare は前の版のままです。もう一度実行するとやり直せます。\n%s", deployErr.Output)
	}

	switch {
	case errors.Is(err, relaycredential.ErrInvalidPublicHost):
		return write(exitUsage, "USAGE: 公開の住所 %q は、小文字の英数字・ハイフン・ドットの住所にしてください（https:// やポートは付けない）。", host)
	case errors.Is(err, usecase.ErrWranglerLogin):
		return write(exitWranglerLogin, "WRANGLER_LOGIN: wrangler にログインしていません。wrangler login を済ませてから、もう一度実行してください。")
	case errors.Is(err, usecase.ErrDomainNotFound):
		return write(exitDomainNotFound, "DOMAIN_NOT_FOUND: %s のゾーンが、ログインした Cloudflare のアカウントにありません。何も変えていません。", host)
	case errors.Is(err, usecase.ErrKeyringFailed):
		return write(exitKeyringFailed, "KEYRING_FAILED: 資格情報の保管を読み書きできませんでした。Cloudflare は変えていません。\n%v", err)
	default:
		return write(exitDeployFailed, "DEPLOY_FAILED: 配備できませんでした。もう一度実行するとやり直せます。\n%v", err)
	}
}

// printUnpairMarkKept は、スマホを外した後に「まだ外していない」印（資格情報の保管の relay_unpair）を消せなかったときに注意を出す。
// 配備は済んでいるので終了値は変えない。印が残ると、次の同じ pc_id への配備でもう一度スマホを外す。
func printUnpairMarkKept(err error, stderr io.Writer) {
	if err == nil {
		return
	}

	_, _ = fmt.Fprintf(stderr,
		"注意: スマホを外したことを資格情報の保管に書けませんでした。次の配備で、つないだスマホをもう一度外します。\n%v\n", err)
}

// printUnpaired は、新しい pc_id の取り次ぎ役を配備した後に、スマホを外した台数とつなぎ直す案内を出す。外したスマホが無ければ
// 何も出さない。外せなかったときは、配備は済んでいるので終了値を変えずに注意を出す（人が決めた（2026-12-09、PR #254 の質問で答えた））。
func printUnpaired(count int, err error, stdout, stderr io.Writer) {
	if err != nil {
		_, _ = fmt.Fprintf(stderr,
			"注意: このPCにつないでいたスマホを記録から外せませんでした。取り次ぎ役が新しくなったので、前につないだスマホはもう使えません。"+
				"PCの「設定 › スマホから頼む › 端末を追加する」で作ったコードを、スマホの「設定」の「PC」に入れて「つなぐ」を押してください。\n%v\n", err)

		return
	}

	if count > 0 {
		_, _ = fmt.Fprintf(stdout,
			"このPCにつないでいたスマホ%d台を外しました。取り次ぎ役が新しくなったので、"+
				"PCの「設定 › スマホから頼む › 端末を追加する」で作ったコードを、スマホの「設定」の「PC」に入れて「つなぐ」を押してください。\n", count)
	}
}
