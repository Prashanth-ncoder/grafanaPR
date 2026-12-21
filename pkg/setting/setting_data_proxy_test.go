package setting

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/ini.v1"
)

func TestReadDataProxySettings_ForwardAcceptLanguage(t *testing.T) {
	tests := map[string]struct {
		ini  string
		want bool
	}{
		"defaults to true": {"[dataproxy]\n", true},
		"explicit false":   {"[dataproxy]\nforward_accept_language = false\n", false},
		"explicit true":    {"[dataproxy]\nforward_accept_language = true\n", true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			f, err := ini.Load([]byte(tc.ini))
			require.NoError(t, err)
			cfg := &Cfg{}
			require.NoError(t, readDataProxySettings(f, cfg))
			require.Equal(t, tc.want, cfg.DataProxyForwardAcceptLanguage)
		})
	}
}
