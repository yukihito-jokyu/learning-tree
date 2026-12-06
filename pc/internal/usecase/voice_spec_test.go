package usecase

import (
	"errors"
	"maps"
	"sync"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

const testGiB = int64(1) << 30

// 設計書の確認条件「メモリが8GiB・16GiB・24GiBのApple Silicon…」の8つの PC。
var (
	mac8     = &MachineSpec{OS: "darwin", Arch: "arm64", CPU: "Apple M1", MemoryBytes: 8 * testGiB}
	mac16    = &MachineSpec{OS: "darwin", Arch: "arm64", CPU: "Apple M2", MemoryBytes: 16 * testGiB}
	mac24    = &MachineSpec{OS: "darwin", Arch: "arm64", CPU: "Apple M4", MemoryBytes: 24 * testGiB}
	macIntel = &MachineSpec{OS: "darwin", Arch: "amd64", CPU: "Intel Core i7", MemoryBytes: 32 * testGiB}
	win4     = &MachineSpec{OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce GTX 1650", VRAMBytes: 4 * testGiB}
	win6     = &MachineSpec{OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce RTX 2060", VRAMBytes: 6 * testGiB}
	win10    = &MachineSpec{OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce RTX 3080", VRAMBytes: 10 * testGiB}
	winNoGPU = &MachineSpec{OS: "windows", Arch: "amd64"}
)

func TestVoiceUsecase_Page_spec(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		machine         *fakeMachineClient
		saved           map[string]string
		wantEngine      string
		wantClone       bool
		wantSpec        VoiceSpecOutput
		wantSelection   string // 既定の声として示すエンジン
		wantSpecCauseIs error
	}{
		{
			name:          "メモリ 8GiB の Apple Silicon は voicevox で、既定の声も voicevox にする",
			machine:       &fakeMachineClient{spec: mac8},
			saved:         map[string]string{},
			wantEngine:    "voicevox",
			wantSpec:      VoiceSpecOutput{OS: "darwin", Arch: "arm64", CPU: "Apple M1", MemoryGiB: 8},
			wantSelection: "voicevox",
		},
		{
			name:          "メモリ 16GiB の Apple Silicon は omnivoice で、既定の声も omnivoice のモデルの声にする",
			machine:       &fakeMachineClient{spec: mac16},
			saved:         map[string]string{},
			wantEngine:    "omnivoice",
			wantClone:     true,
			wantSpec:      VoiceSpecOutput{OS: "darwin", Arch: "arm64", CPU: "Apple M2", MemoryGiB: 16},
			wantSelection: "omnivoice",
		},
		{
			name:          "メモリ 24GiB の Apple Silicon は voxcpm2",
			machine:       &fakeMachineClient{spec: mac24},
			saved:         map[string]string{},
			wantEngine:    "voxcpm2",
			wantClone:     true,
			wantSpec:      VoiceSpecOutput{OS: "darwin", Arch: "arm64", CPU: "Apple M4", MemoryGiB: 24},
			wantSelection: "voxcpm2",
		},
		{
			name:          "Intel の Mac は voicevox",
			machine:       &fakeMachineClient{spec: macIntel},
			saved:         map[string]string{},
			wantEngine:    "voicevox",
			wantSpec:      VoiceSpecOutput{OS: "darwin", Arch: "amd64", CPU: "Intel Core i7", MemoryGiB: 32},
			wantSelection: "voicevox",
		},
		{
			name:       "GPU のメモリ 4GiB の Windows は voicevox",
			machine:    &fakeMachineClient{spec: win4},
			saved:      map[string]string{},
			wantEngine: "voicevox",
			wantSpec: VoiceSpecOutput{
				OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce GTX 1650", VRAMGiB: 4,
			},
			wantSelection: "voicevox",
		},
		{
			name:       "GPU のメモリ 6GiB の Windows は omnivoice",
			machine:    &fakeMachineClient{spec: win6},
			saved:      map[string]string{},
			wantEngine: "omnivoice",
			wantClone:  true,
			wantSpec: VoiceSpecOutput{
				OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce RTX 2060", VRAMGiB: 6,
			},
			wantSelection: "omnivoice",
		},
		{
			name:       "GPU のメモリ 10GiB の Windows は voxcpm2",
			machine:    &fakeMachineClient{spec: win10},
			saved:      map[string]string{},
			wantEngine: "voxcpm2",
			wantClone:  true,
			wantSpec: VoiceSpecOutput{
				OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce RTX 3080", VRAMGiB: 10,
			},
			wantSelection: "voxcpm2",
		},
		{
			name:          "NVIDIA の GPU の無い Windows は voicevox",
			machine:       &fakeMachineClient{spec: winNoGPU},
			saved:         map[string]string{},
			wantEngine:    "voicevox",
			wantSpec:      VoiceSpecOutput{OS: "windows", Arch: "amd64"},
			wantSelection: "voicevox",
		},
		{
			name:            "性能を読めなければ voicevox にし、誤りは SpecCause に残す",
			machine:         &fakeMachineClient{err: errFake},
			saved:           map[string]string{},
			wantEngine:      "voicevox",
			wantSelection:   "voicevox",
			wantSpecCauseIs: errFake,
		},
		{
			name:          "保存した既定の声は、勧めたエンジンと違っても保存したまま示す",
			machine:       &fakeMachineClient{spec: mac24},
			saved:         map[string]string{"default_voice": "voicevox:8"},
			wantEngine:    "voxcpm2",
			wantClone:     true,
			wantSpec:      VoiceSpecOutput{OS: "darwin", Arch: "arm64", CPU: "Apple M4", MemoryGiB: 24},
			wantSelection: "voicevox",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeAppSettingRepository{settings: tt.saved}
			uc := NewVoiceUsecase(
				repo,
				fakeTxManager{},
				&fakeLocalTTSClient{status: ttsStatus},
				&fakeVoicevoxClient{speakers: speakers},
				tt.machine,
			)

			got, err := uc.Page(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			// 理由の文の中身は domain のテストで確かめ、ここでは入っていることだけを見る
			gotView := specView{got.Recommended.Engine, got.Recommended.Clone, got.Spec, got.Selection.Engine}

			wantView := specView{tt.wantEngine, tt.wantClone, tt.wantSpec, tt.wantSelection}
			if gotView != wantView || got.Recommended.Reason == "" {
				t.Errorf("Page() = %+v (理由 %q), want %+v", gotView, got.Recommended.Reason, wantView)
			}

			if !errors.Is(got.SpecCause, tt.wantSpecCauseIs) {
				t.Errorf("SpecCause = %v, want %v", got.SpecCause, tt.wantSpecCauseIs)
			}

			// 画面の値を読むだけで、記録は変えない
			if !maps.Equal(repo.settings, tt.saved) {
				t.Errorf("記録 = %v, want %v", repo.settings, tt.saved)
			}
		})
	}
}

func TestVoiceUsecase_Inspect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		machine   *fakeMachineClient
		saved     map[string]string
		repoErr   error
		wantSaved map[string]string
		wantErr   error
	}{
		{
			name:      "まだ保存していなければ、勧めた voxcpm2 のモデルの声と既定の場所を保存する",
			machine:   &fakeMachineClient{spec: mac24},
			saved:     map[string]string{},
			wantSaved: map[string]string{"default_voice": "voxcpm2:", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "声を作れない PC では voicevox:3 を保存する",
			machine:   &fakeMachineClient{spec: winNoGPU},
			saved:     map[string]string{},
			wantSaved: map[string]string{"default_voice": "voicevox:3", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "性能を読めなくても voicevox:3 を保存し、誤りにしない",
			machine:   &fakeMachineClient{err: errFake},
			saved:     map[string]string{},
			wantSaved: map[string]string{"default_voice": "voicevox:3", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "VOICEVOX の場所だけ保存してあれば、その場所のまま既定の声を足す",
			machine:   &fakeMachineClient{spec: mac16},
			saved:     map[string]string{"voicevox_url": otherVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "omnivoice:", "voicevox_url": otherVoicevoxURL},
		},
		{
			name:      "既定の声を保存してあれば、書き換えない",
			machine:   &fakeMachineClient{spec: mac24},
			saved:     map[string]string{"default_voice": "voicevox:8"},
			wantSaved: map[string]string{"default_voice": "voicevox:8"},
		},
		{
			name:      "記録を読めないと、エラーを包んで返す",
			machine:   &fakeMachineClient{spec: mac24},
			saved:     map[string]string{},
			repoErr:   errFake,
			wantSaved: map[string]string{},
			wantErr:   errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeAppSettingRepository{settings: tt.saved, err: tt.repoErr}
			uc := NewVoiceUsecase(
				repo,
				fakeTxManager{},
				&fakeLocalTTSClient{status: ttsStatus},
				&fakeVoicevoxClient{speakers: speakers},
				tt.machine,
			)

			err := uc.Inspect(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Inspect() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !maps.Equal(repo.settings, tt.wantSaved) {
				t.Errorf("保存した設定 = %v, want %v", repo.settings, tt.wantSaved)
			}
		})
	}
}

func TestVoiceUsecase_Inspect_readsOnce(t *testing.T) {
	t.Parallel()

	machine := &fakeMachineClient{spec: mac24}
	uc := NewVoiceUsecase(
		&fakeAppSettingRepository{settings: map[string]string{}},
		fakeTxManager{},
		&fakeLocalTTSClient{status: ttsStatus},
		&fakeVoicevoxClient{speakers: speakers},
		machine,
	)

	// 起動のときの読み取りと、画面を開いたときの読み取りが重なっても、性能は1回だけ読む
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if r := uc.readSpec(t.Context()); r == nil {
				t.Error("readSpec() = nil")
			}
		})
	}

	wg.Wait()

	if err := uc.Inspect(t.Context()); err != nil {
		t.Fatal(err)
	}

	if machine.calls != 1 {
		t.Errorf("性能を読んだ回数 = %d, want 1", machine.calls)
	}
}

func TestVoiceUsecase_Save_spec(t *testing.T) {
	t.Parallel()

	saved := map[string]string{"default_voice": "voicevox:3", "voicevox_url": defaultVoicevoxURL}

	tests := []struct {
		name      string
		machine   *fakeMachineClient
		inspect   bool // Save の前に性能を読み終えておく
		input     SaveVoiceInput
		wantSaved map[string]string
		wantErr   error
	}{
		{
			name:      "声を作れない PC で voxcpm2 を選ぶと ErrInvalidSelectionEngine で、保存しない",
			machine:   &fakeMachineClient{spec: mac8},
			inspect:   true,
			input:     SaveVoiceInput{Engine: "voxcpm2", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: saved,
			wantErr:   voice.ErrInvalidSelectionEngine,
		},
		{
			name:    "声を作れない PC で omnivoice を選ぶと、声の名前の誤りより先に ErrInvalidSelectionEngine",
			machine: &fakeMachineClient{err: errFake},
			inspect: true,
			input: SaveVoiceInput{
				Engine: "omnivoice", Voice: "my voice", VoicevoxURL: defaultVoicevoxURL,
			},
			wantSaved: saved,
			wantErr:   voice.ErrInvalidSelectionEngine,
		},
		{
			name:      "声を作れない PC でも voicevox は保存する",
			machine:   &fakeMachineClient{spec: winNoGPU},
			inspect:   true,
			input:     SaveVoiceInput{Engine: "voicevox", Speaker: 8, VoicevoxURL: defaultVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "voicevox:8", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "声を作れる PC では voxcpm2 を保存する",
			machine:   &fakeMachineClient{spec: mac24},
			inspect:   true,
			input:     SaveVoiceInput{Engine: "voxcpm2", Voice: "my-voice", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "voxcpm2:my-voice", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "性能をまだ読めていないときは、声を作れない PC でも断らない",
			machine:   &fakeMachineClient{spec: mac8},
			input:     SaveVoiceInput{Engine: "voxcpm2", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "voxcpm2:", "voicevox_url": defaultVoicevoxURL},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeAppSettingRepository{settings: maps.Clone(saved)}
			uc := newInspectedVoiceUsecase(t, repo, tt.machine, tt.inspect)

			err := uc.Save(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Save() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !maps.Equal(repo.settings, tt.wantSaved) {
				t.Errorf("保存した設定 = %v, want %v", repo.settings, tt.wantSaved)
			}

			if !tt.inspect && tt.machine.calls != 0 {
				t.Errorf("Save が性能を読んだ回数 = %d, want 0", tt.machine.calls)
			}
		})
	}
}

// specView は、声の画面の値のうち、性能と勧めるエンジンと、既定の声として示すエンジン。
type specView struct {
	Engine    string
	Clone     bool
	Spec      VoiceSpecOutput
	Selection string
}

// newInspectedVoiceUsecase は、声の usecase を作る。inspect なら、起動のときと同じく性能を読み終えておく。
func newInspectedVoiceUsecase(
	t *testing.T,
	repo *fakeAppSettingRepository,
	machine *fakeMachineClient,
	inspect bool,
) *VoiceUsecase {
	t.Helper()

	uc := NewVoiceUsecase(
		repo,
		fakeTxManager{},
		&fakeLocalTTSClient{status: ttsStatus},
		&fakeVoicevoxClient{speakers: speakers},
		machine,
	)

	if inspect {
		if err := uc.Inspect(t.Context()); err != nil {
			t.Fatal(err)
		}
	}

	return uc
}
