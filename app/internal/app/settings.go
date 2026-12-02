package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"

	"mygo-uke/internal/asr"
	"mygo-uke/internal/sheet"
)

// asrSingingEndWindowMS is longer than the server's 800ms speech default.
// Singing phrases run long; a short window splits them and can drop the
// leading phrase of a chart line.
const asrSingingEndWindowMS = 2000

func asrEndWindow() int {
	value := asrSingingEndWindowMS
	if raw := os.Getenv("MYGO_UKE_ASR_END_WINDOW"); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			value = ms
		}
	}
	return value
}

type settings struct {
	VolcanoAPIKey     string `json:"volcanoApiKey"`
	VolcanoResourceID string `json:"volcanoResourceId"`
	VolcanoWSURL      string `json:"volcanoWsUrl"`
	VolcanoModel      string `json:"volcanoModel"`
	SheetBaseURL      string `json:"sheetBaseUrl"`
	SheetAPIKey       string `json:"sheetApiKey"`
	SheetModel        string `json:"sheetModel"`
}

func settingsPath() string {
	if value := os.Getenv("MYGO_UKE_SETTINGS"); value != "" {
		return value
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "mygo-uke", "settings.json")
}

func defaultSettings() settings {
	key := os.Getenv("MYGO_UKE_VOLCANO_API_KEY")
	if key == "" {
		key = os.Getenv("VOLCANO_API_KEY")
	}
	sheetKey := os.Getenv("MYGO_UKE_SHEET_API_KEY")
	if sheetKey == "" {
		sheetKey = os.Getenv("OPENAI_API_KEY")
	}
	sheetBase := os.Getenv("MYGO_UKE_SHEET_BASE_URL")
	if sheetBase == "" {
		sheetBase = os.Getenv("OPENAI_BASE_URL")
	}
	return settings{
		VolcanoAPIKey:     key,
		VolcanoResourceID: envOr("MYGO_UKE_VOLCANO_RESOURCE_ID", ""),
		VolcanoWSURL:      envOr("MYGO_UKE_VOLCANO_WS_URL", ""),
		VolcanoModel:      envOr("MYGO_UKE_VOLCANO_MODEL", ""),
		SheetBaseURL:      sheetBase,
		SheetAPIKey:       sheetKey,
		SheetModel:        envOr("MYGO_UKE_SHEET_MODEL", ""),
	}
}

func loadSettings() settings {
	s := defaultSettings()
	data, err := os.ReadFile(settingsPath())
	if err != nil {
		return s
	}
	var saved settings
	if json.Unmarshal(data, &saved) != nil {
		return s
	}
	if os.Getenv("MYGO_UKE_VOLCANO_API_KEY") == "" &&
		os.Getenv("VOLCANO_API_KEY") == "" && saved.VolcanoAPIKey != "" {
		s.VolcanoAPIKey = saved.VolcanoAPIKey
	}
	if os.Getenv("MYGO_UKE_VOLCANO_RESOURCE_ID") == "" && saved.VolcanoResourceID != "" {
		s.VolcanoResourceID = saved.VolcanoResourceID
	}
	if os.Getenv("MYGO_UKE_VOLCANO_WS_URL") == "" && saved.VolcanoWSURL != "" {
		s.VolcanoWSURL = saved.VolcanoWSURL
	}
	if os.Getenv("MYGO_UKE_VOLCANO_MODEL") == "" && saved.VolcanoModel != "" {
		s.VolcanoModel = saved.VolcanoModel
	}
	if os.Getenv("MYGO_UKE_SHEET_BASE_URL") == "" &&
		os.Getenv("OPENAI_BASE_URL") == "" && saved.SheetBaseURL != "" {
		s.SheetBaseURL = saved.SheetBaseURL
	}
	if os.Getenv("MYGO_UKE_SHEET_API_KEY") == "" &&
		os.Getenv("OPENAI_API_KEY") == "" && saved.SheetAPIKey != "" {
		s.SheetAPIKey = saved.SheetAPIKey
	}
	if os.Getenv("MYGO_UKE_SHEET_MODEL") == "" && saved.SheetModel != "" {
		s.SheetModel = saved.SheetModel
	}
	loadSecrets(&s)
	return s
}

func (s settings) asrConfig() asr.Config {
	return asr.Config{
		APIKey:        s.VolcanoAPIKey,
		WSURL:         s.VolcanoWSURL,
		ResourceID:    s.VolcanoResourceID,
		Model:         s.VolcanoModel,
		EndWindowSize: asrEndWindow(),
	}
}

func (s settings) sheetConfig() sheet.Config {
	return sheet.Config{
		BaseURL: s.SheetBaseURL,
		APIKey:  s.SheetAPIKey,
		Model:   s.SheetModel,
	}
}

func (s settings) save() error {
	saveSecrets(s)
	stripSecrets(&s)
	path := settingsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
