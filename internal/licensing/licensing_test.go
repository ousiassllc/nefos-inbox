package licensing

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testKey = "OUS-7K3QA-BCDEF-GHJKM-NPQRS"

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func b64(k ed25519.PublicKey) string { return base64.StdEncoding.EncodeToString(k) }

func TestParseEnv(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want Env
		ok   bool
	}{
		{"", EnvProduction, true},
		{"production", EnvProduction, true},
		{"staging", EnvStaging, true},
		{"Staging", "", false},
		{"dev", "", false},
	} {
		if got, ok := ParseEnv(tc.in); got != tc.want || ok != tc.ok {
			t.Errorf("ParseEnv(%q) = %q, %v", tc.in, got, ok)
		}
	}
}

// 環境ごとの接続先は、本番が license.ousiass.com、staging が license-staging.ousiass.com。
func TestBaseURLByEnv(t *testing.T) {
	if got := baseURL(EnvProduction); got != "https://license.ousiass.com" {
		t.Errorf("production = %q", got)
	}
	if got := baseURL(EnvStaging); got != "https://license-staging.ousiass.com" {
		t.Errorf("staging = %q", got)
	}
}

// 埋め込んだ公開鍵の表は、どれも 32 バイトの Ed25519 公開鍵（staging のリース用の鍵は必ずある。更新用の表は今は空でもよい）。
func TestEmbeddedKeyTablesAreValid(t *testing.T) {
	leases, err := decodeKeys(stagingLeaseKeys)
	if err != nil || len(leases["lic-staging-1"]) != ed25519.PublicKeySize {
		t.Fatalf("staging のリース用の鍵: %v %v", leases, err)
	}
	for name, table := range map[string]map[string]string{"staging": stagingUpdateKeys, "production": productionUpdateKeys} {
		keys, err := decodeKeys(table)
		if err != nil {
			t.Errorf("%s の更新用の鍵の表: %v", name, err)
		}
		for kid, k := range keys {
			if !strings.HasPrefix(kid, "upd-"+Product+"-") || len(k) != ed25519.PublicKeySize {
				t.Errorf("%s: kid=%q len=%d", name, kid, len(k))
			}
		}
	}
}

// 更新用の鍵 upd-nefos-inbox-2026-1 は、環境ごとに別の鍵で、どちらも base64 を decode して 32 バイトになる。
// updateKeyTable は環境に合う表を選ぶ。
func TestUpdateKeysPerEnv(t *testing.T) {
	const kid = "upd-nefos-inbox-2026-1"
	want := map[Env]string{
		EnvStaging:    "dVEvHH3l+1WHOE4ecNYoda7aJkv7lwQUPWBYHU04N0w=",
		EnvProduction: "CI9YSZHq5ECrhmK7zEDwFawwsuR6e4i1r4QL5sSTubk=",
	}
	for env, b64 := range want {
		raw, err := base64.StdEncoding.DecodeString(b64)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			t.Fatalf("%s: decode len=%d err=%v", env, len(raw), err)
		}
		keys, err := decodeKeys(updateKeyTable(env))
		if err != nil {
			t.Fatalf("%s: %v", env, err)
		}
		if got := keys[kid]; !bytes.Equal(got, raw) {
			t.Errorf("%s: kid=%s の鍵が違う: %x", env, kid, got)
		}
	}
	if want[EnvStaging] == want[EnvProduction] {
		t.Fatal("staging と production の鍵が同じ")
	}
}

func TestDecodeKeysRejectsWrongSize(t *testing.T) {
	for _, v := range []string{"", "not base64!", base64.StdEncoding.EncodeToString([]byte("short"))} {
		if _, err := decodeKeys(map[string]string{"k": v}); err == nil {
			t.Errorf("%q を受け付けた", v)
		}
	}
}

// fakeServer は ousiass-license の偽物（httptest）。リースの署名は使い捨ての鍵。
type fakeServer struct {
	*httptest.Server
	leasePub    ed25519.PublicKey
	leasePriv   ed25519.PrivateKey
	updateCalls atomic.Int32
	status      int // 0 なら成功
	body        string
}

func newFakeServer(t *testing.T) *fakeServer {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeServer{leasePub: pub, leasePriv: priv}
	f.Server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeServer) serve(w http.ResponseWriter, r *http.Request) {
	var req map[string]any
	_ = json.NewDecoder(r.Body).Decode(&req)
	w.Header().Set("Content-Type", "application/json")
	if f.status != 0 {
		w.WriteHeader(f.status)
		_, _ = io.WriteString(w, f.body)
		return
	}
	switch r.URL.Path {
	case "/v1/licenses/activate", "/v1/licenses/validate":
		now := time.Now().Unix()
		payload, _ := json.Marshal(map[string]any{
			"v": 1, "kid": "t1", "lid": "l1", "product": req["product"], "plan": "personal", "device": req["device_id"],
			"priority": true, "max_devices": 3, "iat": now, "exp": now + 3600,
		})
		enc := base64.RawURLEncoding.EncodeToString(payload)
		sig := base64.RawURLEncoding.EncodeToString(ed25519.Sign(f.leasePriv, []byte(enc)))
		_ = json.NewEncoder(w).Encode(map[string]any{"valid": true, "lease": enc + "." + sig, "licensee": map[string]any{"type": "personal"}})
	case "/v1/updates/check":
		f.updateCalls.Add(1)
		_, _ = io.WriteString(w, `{"update_available":false,"latest":null}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeServer) options(t *testing.T) Options {
	return Options{
		EnvName: "staging", AppVersion: "1.0.0", Log: quiet(),
		BaseURL: f.URL, StorePath: filepath.Join(t.TempDir(), "license.json"),
		LeaseKeys:  map[string]string{"t1": b64(f.leasePub)},
		UpdateKeys: map[string]string{"upd-nefos-inbox-2026-1": b64(f.leasePub)},
	}
}

// 縮退の各ケース。
func TestDegradation(t *testing.T) {
	f := newFakeServer(t)
	cases := []struct {
		name       string
		edit       func(*Options)
		usable     bool
		updateOff  UpdateOff
		wantReason Reason
	}{
		{"すべてある", func(*Options) {}, true, UpdateOn, ReasonNotActivated},
		{"更新用の鍵の表が空: ライセンスは動き、更新だけ止まる", func(o *Options) { o.UpdateKeys = map[string]string{} }, true, UpdateOffNoKeys, ReasonNotActivated},
		{"リース用の鍵が無い（本番の鍵がまだ無い）: 基盤を使えない", func(o *Options) { o.EnvName, o.LeaseKeys = "production", nil }, false, UpdateOffUnavailable, ReasonUnavailable},
		{"環境の指定が誤り: 基盤を使えない", func(o *Options) { o.EnvName = "prod" }, false, UpdateOffUnavailable, ReasonUnavailable},
		{"開発ビルド 0.0.0 は更新の対象外（X.Y.Z だが、SDK に渡さず更新を止める）", func(o *Options) { o.AppVersion = "0.0.0" }, true, UpdateOffNotRelease, ReasonNotActivated},
		{"開発ビルド・nightly は更新の対象外", func(o *Options) { o.AppVersion = "1.0.1-nightly.20261213" }, true, UpdateOffNotRelease, ReasonNotActivated},
		{"壊れた鍵の表は基盤を使えない", func(o *Options) { o.UpdateKeys = map[string]string{"k": "x"} }, false, UpdateOffUnavailable, ReasonUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o := f.options(t)
			tc.edit(&o)
			c := New(o)
			info := c.Info()
			if info.Usable != tc.usable || info.UpdateOff != tc.updateOff || info.AppVersion != o.AppVersion {
				t.Errorf("info = %+v", info)
			}
			if got := c.State().Reason; got != tc.wantReason {
				t.Errorf("reason = %q", got)
			}
			if !tc.usable {
				if _, err := c.Activate(t.Context(), testKey); !errors.Is(err, ErrUnavailable) {
					t.Errorf("使えないのに Activate: %v", err)
				}
			}
		})
	}
	if n := f.updateCalls.Load(); n != 0 {
		t.Errorf("縮退のケースで更新 API を呼んだ: %d", n)
	}
}

// 本番のリース用の公開鍵は SDK の埋め込みの表（今は空）。空のあいだ、本番は基盤を使えない（アプリは起動する）。
func TestProductionWithoutEmbeddedLeaseKeyIsUnavailable(t *testing.T) {
	c := New(Options{AppVersion: "1.0.0", Log: quiet(), StorePath: filepath.Join(t.TempDir(), "license.json")})
	if c.Info().Usable || c.Info().Env != EnvProduction {
		t.Skipf("SDK に本番のリース用の鍵が入った（このテストは、鍵が入ったら使える前提に直す）: %+v", c.Info())
	}
	if c.State().Reason != ReasonUnavailable {
		t.Errorf("state = %+v", c.State())
	}
}

// 有効化 → 確認 → 更新の確認の一通り（SDK のテストと重複するので最小限）。キーは状態に出ない（MaskedKey だけ）。
func TestActivateCheckAndUpdateRoundTrip(t *testing.T) {
	f := newFakeServer(t)
	c := New(f.options(t))
	if !c.Info().Usable {
		t.Fatalf("info = %+v", c.Info())
	}
	st, err := c.Activate(t.Context(), testKey)
	if err != nil || !st.Valid || st.Plan != "personal" || !st.PrioritySupport || st.MaxDevices != 3 {
		t.Fatalf("activate: %+v %v", st, err)
	}
	if st.MaskedKey != "OUS-7K3Q-…" {
		t.Errorf("MaskedKey = %q", st.MaskedKey)
	}
	if st, err = c.Check(t.Context()); err != nil || !st.Valid || st.Offline {
		t.Fatalf("check: %+v %v", st, err)
	}
	res, err := c.CheckUpdate(t.Context(), TriggerManual)
	if err != nil || res.Available || f.updateCalls.Load() != 1 {
		t.Fatalf("update: %+v %v calls=%d", res, err, f.updateCalls.Load())
	}
}

// 更新の対象外の版は、更新 API を呼ばない（鍵があっても）。
func TestCheckUpdateIsSkippedForNonReleaseVersion(t *testing.T) {
	f := newFakeServer(t)
	o := f.options(t)
	o.AppVersion = "0.0.0"
	c := New(o)
	if _, err := c.Activate(t.Context(), testKey); err != nil {
		t.Fatal(err)
	}
	if res, err := c.CheckUpdate(t.Context(), TriggerStartup); err != nil || res.Available || f.updateCalls.Load() != 0 {
		t.Errorf("res=%+v err=%v calls=%d", res, err, f.updateCalls.Load())
	}
}

// SDK のエラーはこのパッケージのエラーに写す。
func TestErrorsAreMappedToDomain(t *testing.T) {
	f := newFakeServer(t)
	c := New(f.options(t))

	if _, err := c.Activate(t.Context(), "not a key"); !errors.Is(err, ErrInvalidKey) {
		t.Errorf("形式の誤り: %v", err)
	}
	f.status, f.body = 404, `{"error":{"code":"license_not_found","message":"x"}}`
	if _, err := c.Activate(t.Context(), testKey); !errors.Is(err, ErrInvalidKey) {
		t.Errorf("license_not_found: %v", err)
	}
	f.status, f.body = 403, `{"error":{"code":"license_inactive","reason":"canceled","message":"x"}}`
	_, err := c.Activate(t.Context(), testKey)
	var ie *InactiveError
	if !errors.Is(err, ErrInactive) || !errors.As(err, &ie) || ie.Reason != "canceled" {
		t.Errorf("license_inactive: %v", err)
	}
	f.status, f.body = 409, `{"error":{"code":"device_limit_reached","message":"x","devices":[{"device_id":"dev-aaaaaaaaaaaaaaaa","device_label":"PC","last_seen_at":1700000000}]}}`
	_, err = c.Activate(t.Context(), testKey)
	var le *DeviceLimitError
	if !errors.As(err, &le) || len(le.Devices) != 1 || le.Devices[0].ID != "dev-aaaaaaaaaaaaaaaa" || le.Devices[0].Label != "PC" || le.Devices[0].LastSeenAt.IsZero() {
		t.Errorf("device_limit_reached: %v", err)
	}
	f.status, f.body = 500, `oops`
	if _, err = c.Activate(t.Context(), testKey); err == nil || errors.Is(err, ErrInvalidKey) || errors.Is(err, ErrInactive) {
		t.Errorf("5xx は通信の失敗として返す: %v", err)
	}
}
