# SyreDB database initialization

## Build
From `db/init_db`, run `go build -o init_syredb.exe .`.

SMTP settings, account name/logo, and the data path are stored in `config.toml`
under the operating system's user configuration directory:

- Windows: `%AppData%\syredb\config.toml`
- macOS: `~/Library/Application Support/syredb/config.toml`
- Linux: `$XDG_CONFIG_HOME/syredb/config.toml`, or `~/.config/syredb/config.toml`

## Run
You must first build the initialization app as above.

### Windows
Must run from Windows PowerShell v7 or above.
Run `init_db.ps1`.
