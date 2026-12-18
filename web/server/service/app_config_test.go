package service

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadAppConfigReadsAllSections(t *testing.T) {
	configRoot := t.TempDir()
	switch runtime.GOOS {
	case "windows":
		t.Setenv("APPDATA", configRoot)
	case "darwin":
		t.Setenv("HOME", configRoot)
	default:
		t.Setenv("XDG_CONFIG_HOME", configRoot)
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	appConfigDir := filepath.Join(configDir, "syredb")
	if err := os.MkdirAll(appConfigDir, 0700); err != nil {
		t.Fatal(err)
	}
	config := `[email]
url = "smtp.example.test"
username = "mailer"
password = "secret"
from = "from@example.test"

[account]
name = "Example"
logo = "logo.svg"

[data]
path = "C:/syredb-data"
`
	if err := os.WriteFile(
		filepath.Join(appConfigDir, "config.toml"),
		[]byte(config),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	appService := &AppService{
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	loaded, err := appService.loadAppConfig()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Email.URL != "smtp.example.test" ||
		loaded.Email.Username != "mailer" ||
		loaded.Email.Password != "secret" ||
		loaded.Email.From != "from@example.test" {
		t.Fatalf("unexpected email config: %#v", loaded.Email)
	}
	if loaded.Account == nil ||
		loaded.Account.Name != "Example" ||
		loaded.Account.Logo != "logo.svg" {
		t.Fatalf("unexpected account config: %#v", loaded.Account)
	}
	if loaded.Data == nil || loaded.Data.Path != "C:/syredb-data" {
		t.Fatalf("unexpected data config: %#v", loaded.Data)
	}

	account, err := appService.AccountInfo()
	if err != nil {
		t.Fatal(err)
	}
	if account.Name != "Example" || account.Logo != "logo.svg" {
		t.Fatalf("unexpected account info: %#v", account)
	}

	dataDir, err := appService.AppDataDir(AppDataDirDataSource)
	if err != nil {
		t.Fatal(err)
	}
	if dataDir != filepath.Join("C:/syredb-data", string(AppDataDirDataSource)) {
		t.Fatalf("unexpected data directory: %q", dataDir)
	}
}
