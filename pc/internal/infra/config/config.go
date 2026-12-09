// Package config は、アプリのデータのフォルダの場所を決め、起動のときに用意する。
package config

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	// appDirName は、データのフォルダの名前（#13 の q2 の答え）。
	appDirName = "learning-tree"

	databaseName = "learning-tree.db"
	logDirName   = "logs"
	tmpDirName   = "tmp"
	agentsDir    = "agents"
	runtimeDir   = "runtime"
	deployDir    = "deploy"

	// defaultShell は、環境変数 SHELL が空のときに node を探すシェル（macOS の既定のシェル）。
	defaultShell = "/bin/zsh"

	dirPerm = 0o750

	// アプリの道具のサーバーとして起動したときに受ける環境変数。名前は adapter/acp が session/new の mcpServers で渡すものと同じ。
	envToolURL       = "LEARNING_TREE_TOOLS_URL"
	envToolKeyFile   = "LEARNING_TREE_TOOLS_KEY_FILE"
	envToolRequestID = "LEARNING_TREE_REQUEST_ID"
)

// Config は、アプリのデータのフォルダと、その中の場所。
type Config struct {
	DataDir      string
	DatabasePath string
	LogDir       string
	TmpDir       string
	// AgentsDir は、作成の AI の接続の部品を取り込み、起動に使う場所。
	AgentsDir string
	// RuntimeDir は、アプリに同梱した motion-deck と local-tts を、runtime/<名前>/<版>/ に展開して使う場所
	// （設計書の表 app_data_folder の runtime）。
	RuntimeDir string
	// DeployDir は、配備の命令が wrangler を取り込み、取り次ぎ役と公開ページと設定を書いて配備に使う場所（表 app_data_folder の deploy）。
	DeployDir string
}

// AgentEnv は、作成の AI の接続の部品を起動するのに要る、学習者の環境。
type AgentEnv struct {
	// Shell は、node を探すのに使う学習者のログインシェル。
	Shell string
	// HomeDir は、学習者のホームのフォルダ。Codex のログイン（~/.codex/auth.json）を探すのに使う。
	HomeDir string
	// Environ は、アプリが受け取った環境変数。部品はこれに足して起動する。
	Environ []string
}

// Load は、この OS のデータのフォルダ（macOS は ~/Library/Application Support/learning-tree、
// Windows は %APPDATA% の下の learning-tree）の Config を返す。
func Load() (Config, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return Config{}, fmt.Errorf("find user config dir: %w", err)
	}

	return New(filepath.Join(base, appDirName)), nil
}

// New は、dataDir をデータのフォルダとする Config を返す。
func New(dataDir string) Config {
	return Config{
		DataDir:      dataDir,
		DatabasePath: filepath.Join(dataDir, databaseName),
		LogDir:       filepath.Join(dataDir, logDirName),
		TmpDir:       filepath.Join(dataDir, tmpDirName),
		AgentsDir:    filepath.Join(dataDir, agentsDir),
		RuntimeDir:   filepath.Join(dataDir, runtimeDir),
		DeployDir:    filepath.Join(dataDir, deployDir),
	}
}

// ToolServerEnv は、アプリの道具のサーバーとして起動したアプリが受けた、中核の受け口の住所・一度だけの鍵のファイルのパス・依頼の ID。
type ToolServerEnv struct {
	URL       string
	KeyFile   string
	RequestID string
}

// LoadToolServerEnv は、アプリの道具のサーバーの環境変数を読む（設計書の「作成のAIにアプリの道具を提供する」の通信経路）。
func LoadToolServerEnv() ToolServerEnv {
	return ToolServerEnv{
		URL:       os.Getenv(envToolURL),
		KeyFile:   os.Getenv(envToolKeyFile),
		RequestID: os.Getenv(envToolRequestID),
	}
}

// LoadAgentEnv は、環境変数 SHELL と、学習者のホームのフォルダと、アプリの環境変数から AgentEnv を返す。
func LoadAgentEnv() (AgentEnv, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return AgentEnv{}, fmt.Errorf("find user home dir: %w", err)
	}

	return NewAgentEnv(os.Getenv("SHELL"), home, os.Environ()), nil
}

// NewAgentEnv は AgentEnv を返す。shell が空なら /bin/zsh にする。
func NewAgentEnv(shell, homeDir string, environ []string) AgentEnv {
	if shell == "" {
		shell = defaultShell
	}

	return AgentEnv{Shell: shell, HomeDir: homeDir, Environ: environ}
}

// Prepare は、データのフォルダと logs/・tmp/ がなければ作り、tmp/ の中身を消す。
func (c Config) Prepare() error {
	for _, dir := range []string{c.DataDir, c.LogDir, c.TmpDir} {
		if err := os.MkdirAll(dir, dirPerm); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}

	entries, err := os.ReadDir(c.TmpDir)
	if err != nil {
		return fmt.Errorf("read tmp dir: %w", err)
	}

	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(c.TmpDir, e.Name())); err != nil {
			return fmt.Errorf("clear tmp dir: %w", err)
		}
	}

	return nil
}

// Environ は、アプリが受け取った環境変数を返す。配備の命令は、ターミナルから受けたものをそのまま wrangler と npm に渡す。
func Environ() []string {
	return os.Environ()
}
