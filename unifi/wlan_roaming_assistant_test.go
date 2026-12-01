package unifi_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/filipowm/go-unifi/v2/unifi"
)

// TestWLANRoamingAssistantRoundTrip checks the per-band roaming assistant
// survives a decode/encode: negative RSSI thresholds keep their sign, a
// stringified or empty RSSI decodes like other controller ints, and an unset
// (zero) threshold is omitted while the enabled flags are always sent.
func TestWLANRoamingAssistantRoundTrip(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		in         string
		wantNa     bool
		wantNaRssi int
		want6E     bool
		want6ERssi int
		wantOutput string
	}{
		"live controller shape": {
			in:         `{"name":"ssid","roaming_assistant_na_enabled":true,"roaming_assistant_na_rssi":-75,"roaming_assistant_6e_enabled":true,"roaming_assistant_6e_rssi":-78}`,
			wantNa:     true,
			wantNaRssi: -75,
			want6E:     true,
			want6ERssi: -78,
			wantOutput: `{"name":"ssid","roaming_assistant_na_enabled":true,"roaming_assistant_na_rssi":-75,"roaming_assistant_6e_enabled":true,"roaming_assistant_6e_rssi":-78}`,
		},
		"stringified rssi": {
			in:         `{"name":"ssid","roaming_assistant_na_enabled":false,"roaming_assistant_na_rssi":"-70","roaming_assistant_6e_enabled":false,"roaming_assistant_6e_rssi":"-85"}`,
			wantNa:     false,
			wantNaRssi: -70,
			want6E:     false,
			want6ERssi: -85,
			wantOutput: `{"name":"ssid","roaming_assistant_na_enabled":false,"roaming_assistant_na_rssi":-70,"roaming_assistant_6e_enabled":false,"roaming_assistant_6e_rssi":-85}`,
		},
		"empty-string rssi is unset and omitted": {
			in:         `{"name":"ssid","roaming_assistant_na_enabled":true,"roaming_assistant_na_rssi":"","roaming_assistant_6e_rssi":""}`,
			wantNa:     true,
			wantNaRssi: 0,
			want6E:     false,
			want6ERssi: 0,
			wantOutput: `{"name":"ssid","roaming_assistant_na_enabled":true,"roaming_assistant_6e_enabled":false}`,
		},
		"absent keys": {
			in:         `{"name":"ssid"}`,
			wantNa:     false,
			wantNaRssi: 0,
			want6E:     false,
			want6ERssi: 0,
			wantOutput: `{"name":"ssid","roaming_assistant_na_enabled":false,"roaming_assistant_6e_enabled":false}`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var w unifi.WLAN
			require.NoError(t, json.Unmarshal([]byte(tc.in), &w))
			assert.Equal(t, tc.wantNa, w.RoamingAssistantNaEnabled)
			assert.Equal(t, tc.wantNaRssi, w.RoamingAssistantNaRssi)
			assert.Equal(t, tc.want6E, w.RoamingAssistant6EEnabled)
			assert.Equal(t, tc.want6ERssi, w.RoamingAssistant6ERssi)

			out, err := json.Marshal(&w)
			require.NoError(t, err)
			assertJSONSubset(t, tc.wantOutput, out, "roaming_assistant_na_enabled", "roaming_assistant_na_rssi", "roaming_assistant_6e_enabled", "roaming_assistant_6e_rssi", "name")
		})
	}
}

// assertJSONSubset compares only keys of got against want, so the many
// always-serialized WLAN bools do not bury the fields under test. A key in keys
// that is absent from want must be absent from got.
func assertJSONSubset(t *testing.T, want string, got []byte, keys ...string) {
	t.Helper()

	var wantMap, gotMap map[string]any
	require.NoError(t, json.Unmarshal([]byte(want), &wantMap))
	require.NoError(t, json.Unmarshal(got, &gotMap))
	for _, k := range keys {
		wv, wok := wantMap[k]
		gv, gok := gotMap[k]
		assert.Equal(t, wok, gok, "presence of %q", k)
		assert.Equal(t, wv, gv, "value of %q", k)
	}
}
