package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// relayBase はスマホが話しかける取り次ぎ役の窓口（IF031・IF033・IF034）。作るときに -ldflags "-X main.relayBase=…" で変えられる。
var relayBase = "https://study.yukihi.tokyo"

// secureKey はスマホの鍵を置く、端末の暗号化した保管の名前。
const secureKey = "learning-tree.device"

// Saved は端末の保管に置く、つないだスマホの値。
type Saved struct {
	DeviceID    string `json:"device_id"`
	DeviceToken string `json:"device_token"`
	PairedAt    string `json:"paired_at"`
	PushToken   string `json:"push_token,omitempty"` // 取り次ぎ役に置いた FCM のトークン
}

// Status は画面に出す今の状態。
type Status struct {
	Paired     bool   `json:"paired"`
	PairedAt   string `json:"paired_at"`
	DeviceName string `json:"device_name"`
	Push       string `json:"push"` // registered（取り次ぎ役に置いた）・waiting（トークンを待っている）・unsupported
}

// Result は操作の結果。Code は失敗の理由（取り次ぎ役の code か、NETWORK）。
type Result struct {
	OK     bool   `json:"ok"`
	Code   string `json:"code"`
	Ms     int64  `json:"ms"`     // この端末から見た往復
	Detail string `json:"detail"` // 人が読む補足
}

// PhoneService は画面から呼ばれ、取り次ぎ役と話す。鍵は画面に渡さない。
type PhoneService struct {
	mu        sync.Mutex
	client    *http.Client
	pushToken string // Android の FCM のトークン（Java が知らせる）
	mem       map[string]string
}

func NewPhoneService() *PhoneService {
	return &PhoneService{client: &http.Client{Timeout: 20 * time.Second}, mem: map[string]string{}}
}

// mobile は Android と iOS で端末の暗号化した保管を使う。PC で画面を試すときは、この実行の間だけ覚える。
func mobile() bool { return runtime.GOOS == "android" || runtime.GOOS == "ios" }

func (s *PhoneService) load() (*Saved, error) {
	var raw string
	if mobile() {
		v, ok, err := application.Mobile.SecureGet(secureKey)
		if err != nil || !ok {
			return nil, err
		}
		raw = v
	} else if v, ok := s.mem[secureKey]; ok {
		raw = v
	} else {
		return nil, nil
	}
	var sv Saved
	if err := json.Unmarshal([]byte(raw), &sv); err != nil {
		return nil, err
	}
	return &sv, nil
}

func (s *PhoneService) save(sv *Saved) error {
	if sv == nil {
		if mobile() {
			return application.Mobile.SecureDelete(secureKey)
		}
		delete(s.mem, secureKey)
		return nil
	}
	b, _ := json.Marshal(sv)
	if mobile() {
		return application.Mobile.SecureSet(secureKey, string(b))
	}
	s.mem[secureKey] = string(b)
	return nil
}

// DeviceName は取り次ぎ役と PC の一覧に出すこのスマホの名前（IF033 の device_name）。
func deviceName() string {
	switch runtime.GOOS {
	case "android":
		return "Android（アプリ）"
	case "ios":
		return "iPhone（アプリ）"
	default:
		return "試し（" + runtime.GOOS + "）"
	}
}

func (s *PhoneService) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := Status{DeviceName: deviceName(), Push: "unsupported"}
	if runtime.GOOS == "android" {
		st.Push = "waiting"
	}
	sv, _ := s.load()
	if sv == nil {
		return st
	}
	st.Paired, st.PairedAt = true, sv.PairedAt
	if sv.PushToken != "" {
		st.Push = "registered"
	}
	return st
}

var sixDigits = regexp.MustCompile(`^[0-9]{6}$`)

// Pair は PC に出ている 6 けたのコードでつなぐ（IF033）。つないだら、待っている FCM のトークンも置く。
func (s *PhoneService) Pair(code string) Result {
	if !sixDigits.MatchString(code) {
		return Result{Code: "INVALID_INPUT"}
	}
	r, body := s.call(context.Background(), "POST", "/api/pair", "", map[string]any{"code": code, "device_name": deviceName()})
	if !r.OK {
		return r
	}
	id, _ := body["device_id"].(string)
	tok, _ := body["device_token"].(string)
	if id == "" || tok == "" {
		return Result{Code: "FAILED", Detail: "答えに鍵が無い"}
	}
	s.mu.Lock()
	err := s.save(&Saved{DeviceID: id, DeviceToken: tok, PairedAt: time.Now().Format(time.RFC3339)})
	s.mu.Unlock()
	if err != nil {
		return Result{Code: "STORAGE", Detail: err.Error()}
	}
	s.registerPush()
	return Result{OK: true}
}

// Check は PC にプロジェクトの一覧を聞き、往復の時間を返す（つながりの確かめ）。
func (s *PhoneService) Check() Result {
	s.mu.Lock()
	sv, err := s.load()
	s.mu.Unlock()
	if err != nil || sv == nil {
		return Result{Code: "UNAUTHORIZED"}
	}
	r, _ := s.call(context.Background(), "POST", "/api/op", sv.DeviceToken, map[string]any{"op": "list_projects", "payload": map[string]any{}})
	if r.Code == "UNAUTHORIZED" {
		s.mu.Lock()
		_ = s.save(nil) // 外された鍵は持ち続けない（T026）
		s.mu.Unlock()
	}
	return r
}

// Forget はスマホから外す（IF031 の unpair_self）。PC と取り次ぎ役がこのスマホを外し、端末の鍵を消す。
// PC がつながっていないなどで外せなくても、学習者の意図どおり端末の鍵は消す。そのときは Code に理由を返し、
// 画面は「PC の一覧からも外してください」と示す。
func (s *PhoneService) Forget() Result {
	s.mu.Lock()
	defer s.mu.Unlock()
	sv, err := s.load()
	if err != nil || sv == nil {
		return Result{OK: true}
	}
	r, _ := s.call(context.Background(), "POST", "/api/op", sv.DeviceToken, map[string]any{"op": "unpair_self", "payload": map[string]any{}})
	if r.Code == "UNAUTHORIZED" {
		r = Result{OK: true} // もう外されていた
	}
	if err := s.save(nil); err != nil {
		return Result{Code: "STORAGE", Detail: err.Error()}
	}
	return r
}

// setPushToken は Java（FirebaseMessaging）が知らせた FCM のトークンを受け、つないでいれば取り次ぎ役に置く。
func (s *PhoneService) setPushToken(token string) {
	s.mu.Lock()
	s.pushToken = token
	s.mu.Unlock()
	s.registerPush()
}

func (s *PhoneService) registerPush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	sv, err := s.load()
	if err != nil || sv == nil || s.pushToken == "" || sv.PushToken == s.pushToken {
		return
	}
	r, _ := s.call(context.Background(), "PUT", "/api/push", sv.DeviceToken,
		map[string]any{"fcm_token": s.pushToken, "notify_done": true, "notify_failed": true})
	if r.OK {
		sv.PushToken = s.pushToken
		_ = s.save(sv)
	}
	if r.Code == "UNAUTHORIZED" {
		_ = s.save(nil) // 外された鍵は持ち続けない（T026）
	}
	if app := application.Get(); app != nil {
		app.Event.Emit("push:status", r)
	}
}

func (s *PhoneService) call(ctx context.Context, method, path, token string, body any) (Result, map[string]any) {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, method, relayBase+path, bytes.NewReader(b))
	if err != nil {
		return Result{Code: "FAILED", Detail: err.Error()}, nil
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	t0 := time.Now()
	res, err := s.client.Do(req)
	if err != nil {
		return Result{Code: "NETWORK", Detail: err.Error()}, nil
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	r := Result{Ms: time.Since(t0).Milliseconds()}
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		r.OK = true
		return r, out
	}
	r.Code, _ = out["code"].(string)
	if r.Code == "" {
		r.Code = "HTTP_" + strconv.Itoa(res.StatusCode)
	}
	return r, out
}
