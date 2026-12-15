// Regression pin for the capture-ON sandbox exec chain: the CA trust and
// proxy variables proxyEnv adds for worker-local Bash must never ride the
// sandbox exec request — the runner owns both inside the sandbox (#946), and
// its validation rejects the reserved names, so one leak 400s every command.
package agent

import (
	"testing"

	"github.com/Autumn-27/artex/sandbox"
)

func TestProxyEnvCAVarsNeverRideTheSandboxRequest(t *testing.T) {
	caVars := []string{
		"SSL_CERT_FILE", "CURL_CA_BUNDLE", "REQUESTS_CA_BUNDLE",
		"GIT_SSL_CAINFO", "NODE_EXTRA_CA_CERTS",
	}
	for _, tc := range []struct {
		name   string
		caCert string
	}{
		{"capture on", "/workspace/capture/ca.pem"},
		{"capture off", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := append(proxyEnv("http://egress:8080", tc.caCert), "ARTEX_EXEC_TASK=t1")
			req := sandbox.FilterPanelEnv(env)
			for _, name := range caVars {
				if _, ok := req[name]; ok {
					t.Errorf("sandbox request carries %s; the runner owns CA trust in the sandbox", name)
				}
			}
			if err := sandbox.ValidateEnv(req); err != nil {
				t.Errorf("sandbox request fails runner validation: %v", err)
			}
		})
	}
}
