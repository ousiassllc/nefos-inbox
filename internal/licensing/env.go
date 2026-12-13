package licensing

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
)

// EnvVar は接続先の環境を切り替える環境変数。空・production は本番、staging は staging、それ以外は基盤を使えない扱い。
const EnvVar = "NEFOS_LICENSE_ENV"

// 接続先（ousiass-license D-01）。
const (
	productionURL = "https://license.ousiass.com"
	stagingURL    = "https://license-staging.ousiass.com"
	// purchaseURL は購入の案内（販売サイト。L-01 の「購入する」）。
	purchaseURL = "https://ousiass.com/"
)

// stagingLeaseKeys は staging のリース用の公開鍵（ousiass-license の docs/operations/setup.md。公開してよい値）。
// 本番のリース用の公開鍵は SDK の埋め込みの表（keys.go）を使う（今は空。空のあいだ、本番は基盤を使えない）。
var stagingLeaseKeys = map[string]string{
	"lic-staging-1": "TS3JpJkGrmko6eFT0b0ixh28qFmWQFizYkQ+/zDXKLw=",
}

// ParseEnv は NEFOS_LICENSE_ENV の値を環境にする。空は本番。知らない値は ok=false。
func ParseEnv(v string) (Env, bool) {
	switch v {
	case "", string(EnvProduction):
		return EnvProduction, true
	case string(EnvStaging):
		return EnvStaging, true
	}
	return "", false
}

func baseURL(env Env) string {
	if env == EnvStaging {
		return stagingURL
	}
	return productionURL
}

func updateKeyTable(env Env) map[string]string {
	if env == EnvStaging {
		return stagingUpdateKeys
	}
	return productionUpdateKeys
}

// decodeKeys は kid → base64 の表を公開鍵にする（32 バイトでなければエラー）。
func decodeKeys(table map[string]string) (map[string]ed25519.PublicKey, error) {
	keys := make(map[string]ed25519.PublicKey, len(table))
	for kid, b64 := range table {
		raw, err := base64.StdEncoding.DecodeString(b64)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("public key %q must be %d bytes of standard base64", kid, ed25519.PublicKeySize)
		}
		keys[kid] = ed25519.PublicKey(raw)
	}
	return keys, nil
}
