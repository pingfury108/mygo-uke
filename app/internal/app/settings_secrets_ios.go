//go:build ios

package app

import "github.com/egoist/mygo"

const (
	volcanoSecretKey = "volcano-api-key"
	sheetSecretKey   = "sheet-api-key"
)

// loadSecrets fills the API keys from the Keychain, where iOS keeps them
// instead of the settings JSON.
func loadSecrets(s *settings) {
	if s.VolcanoAPIKey == "" {
		s.VolcanoAPIKey = readSecret(volcanoSecretKey)
	}
	if s.SheetAPIKey == "" {
		s.SheetAPIKey = readSecret(sheetSecretKey)
	}
}

func saveSecrets(s settings) {
	writeSecret(volcanoSecretKey, s.VolcanoAPIKey)
	writeSecret(sheetSecretKey, s.SheetAPIKey)
}

// stripSecrets keeps the keys out of settings.json.
func stripSecrets(s *settings) {
	s.VolcanoAPIKey = ""
	s.SheetAPIKey = ""
}

func readSecret(key string) string {
	value, err := mygo.Secrets.Get(key)
	if err != nil {
		return ""
	}
	return string(value)
}

func writeSecret(key, value string) {
	if value == "" {
		_ = mygo.Secrets.Delete(key)
		return
	}
	_ = mygo.Secrets.Set(key, []byte(value))
}
