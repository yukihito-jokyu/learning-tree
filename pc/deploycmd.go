package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"learningtree/pc/internal/cred"
	"learningtree/pc/internal/deploy"
)

// deployCmd は取り次ぎ役と画面を配備する（IF042）。基盤ではリポジトリの relay と web を使う。
func deployCmd(args []string) int {
	fs := flag.NewFlagSet("deploy", flag.ContinueOnError)
	pub := fs.String("public-host", "", "公開ページの住所（例 study.example.com。Cloudflare のアカウントにあるゾーンの中）")
	rekey := fs.Bool("rekey", false, "PC の鍵を作り直す")
	dry := fs.Bool("dry-run", false, "上げずに確かめるだけにする（資格情報の保管にも書かない）")
	root := fs.String("root", "..", "基盤のリポジトリの最上位")
	if err := fs.Parse(args); err != nil || *pub == "" {
		fmt.Fprintln(os.Stderr, "使い方: pc deploy --public-host <住所> [--rekey] [--dry-run]")
		return deploy.ExitUsage
	}
	abs, _ := filepath.Abs(*root)
	r, err := deploy.Run(context.Background(), cred.New(cred.Service), deploy.Options{
		PublicHost: *pub, Rekey: *rekey, DryRun: *dry, RelayDir: filepath.Join(abs, "relay"), WebDir: abs, Out: os.Stderr,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		var e *deploy.Error
		if errors.As(err, &e) {
			return e.Code
		}
		return deploy.ExitDeployFailed
	}
	sort.Strings(r.Secrets)
	fmt.Printf("配備した版: %s\n住所（公開ページ・PC・スマホアプリ）: %s\npc_id: %s\n入れた秘密の値: %v\n", r.VersionID, r.PublicURL, r.PCID, r.Secrets)
	return 0
}
