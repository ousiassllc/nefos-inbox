package main

import (
	"log/slog"
	"os"

	"github.com/ousiassllc/nefos-inbox/internal/capability"
	"github.com/ousiassllc/nefos-inbox/internal/e2e"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
)

// newLicensing は ousiass-license との通信を作る。接続先は環境変数 NEFOS_LICENSE_ENV（空は本番、staging は staging）。
// ライセンスを持たない OS（Android）と E2E 用ビルド（ネットワークに出さない）は、基盤を使えない実装（利用は止めない）。
func newLicensing(caps capability.Capabilities, version string, logger *slog.Logger) licensing.Client {
	if !caps.SupportsLicense || e2e.Enabled {
		return licensing.NewDisabled(licensing.EnvProduction, version)
	}
	return licensing.New(licensing.Options{EnvName: os.Getenv(licensing.EnvVar), AppVersion: version, Log: logger})
}
