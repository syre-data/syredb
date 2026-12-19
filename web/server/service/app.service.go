package service

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"syredb/database"

	"github.com/jackc/pgx/v5"
	"github.com/pelletier/go-toml/v2"
	"github.com/wneessen/go-mail"
)

type FileFilter struct {
	DisplayName string // Filter information EG: "Image Files (*.jpg, *.png)"
	Pattern     string // semicolon separated list of extensions, EG: "*.jpg;*.png"
}

type AppService struct {
	ctx    context.Context
	logger *slog.Logger
	db     *database.DBConnection
}

type appEmailConfig struct {
	URL      string `toml:"url"`
	Username string `toml:"username"`
	Password string `toml:"password"`
	From     string `toml:"from"`
}

type AppAccountConfig struct {
	Name string `toml:"name"`
	Logo string `toml:"logo"`
}

type appDataConfig struct {
	Path string `toml:"path"`
}

type AppTransformConfig struct {
	DefaultPythonPath string `toml:"python"`
}

type appConfig struct {
	Email     appEmailConfig      `toml:"email"`
	Account   *AppAccountConfig   `toml:"account"`
	Data      *appDataConfig      `toml:"data"`
	Transform *AppTransformConfig `toml:"transform"`
}

func NewAppService(
	ctx context.Context,
	logger *slog.Logger,
	db *database.DBConnection,
) *AppService {
	return &AppService{
		ctx:    ctx,
		logger: logger,
		db:     db,
	}
}

func (s *AppService) SendMail(to string, subject string, body string) error {
	config, err := s.loadAppConfig()
	if err != nil {
		return err
	}
	if config.Email.URL == "" || config.Email.Username == "" ||
		config.Email.Password == "" || config.Email.From == "" {
		err = errors.New("incomplete app email configuration")
		s.logger.With("error", err).Error("invalid app email configuration")
		return err
	}

	message := mail.NewMsg()
	err = message.From(config.Email.From)
	if err != nil {
		s.logger.With("error", err).Error("invalid app email from address")
		return err
	}
	err = message.To(to)
	if err != nil {
		s.logger.With("error", err).Error("invalid email to address")
		return err
	}

	message.Subject(subject)
	message.SetBodyString(mail.TypeTextPlain, body)

	client, err := mail.NewClient(config.Email.URL, mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(config.Email.Username), mail.WithPassword(config.Email.Password))
	if err != nil {
		s.logger.With("error", err).Error("could not connect to email client")
		return err
	}

	err = client.DialAndSend(message)
	if err != nil {
		s.logger.With("error", err).Error("could not send email")
		return err
	}

	return nil
}

func (s *AppService) AccountInfo() (AppAccountConfig, error) {
	config, err := s.loadAppConfig()
	if err != nil {
		return AppAccountConfig{}, err
	}
	if config.Account == nil {
		return AppAccountConfig{}, nil
	}

	return *config.Account, nil
}

func (s *AppService) loadAppConfig() (appConfig, error) {
	config_dir, err := os.UserConfigDir()
	if err != nil {
		s.logger.With("error", err).Error("could not find app config directory")
		return appConfig{}, err
	}

	config_bytes, err := os.ReadFile(filepath.Join(config_dir, "syredb", "config.toml"))
	if os.IsNotExist(err) {
		return appConfig{}, nil
	}
	if err != nil {
		s.logger.With("error", err).Error("could not read app config")
		return appConfig{}, err
	}

	var config appConfig
	if err = toml.Unmarshal(config_bytes, &config); err != nil {
		s.logger.With("error", err).Error("could not parse app config")
		return appConfig{}, err
	}

	return config, nil
}

type DbPermissionRx struct {
	Id          string `db:"_id"`
	Label       string `db:"label"`
	Description string `db:"description"`
}

func (s *AppService) DbPermissionsAll() ([]DbPermissionRx, error) {
	query := "SELECT _id, label, description FROM _db_permission_"
	rows, _ := s.db.Conn.Query(s.ctx, query)
	permissions, err := pgx.CollectRows(rows, pgx.RowToStructByName[DbPermissionRx])
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get db permissions")
		return nil, err
	}

	return permissions, nil
}

type ProjectPermissionRx struct {
	Id          string `db:"_id"`
	Label       string `db:"label"`
	Description string `db:"description"`
}

func (s *AppService) ProjectPermissionsAll() ([]ProjectPermissionRx, error) {
	query := "SELECT _id, label, description FROM _project_permission_"
	rows, _ := s.db.Conn.Query(s.ctx, query)
	permissions, err := pgx.CollectRows(rows, pgx.RowToStructByName[ProjectPermissionRx])
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get db permissions")
		return nil, err
	}

	return permissions, nil
}

type AppDataDir string

const (
	AppDataDirTransform  AppDataDir = "transform"
	AppDataDirDataSource AppDataDir = "data_source"
)

// AppDataDir gets the path to the associated data directiory.
func (s *AppService) AppDataDir(dir AppDataDir) (string, error) {
	config, err := s.loadAppConfig()
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not load app data path")
		return "", err
	}
	if config.Data == nil || config.Data.Path == "" {
		err = errors.New("app data path is not configured")
		s.logger.With("error", err).Error("could not get app data path")
		return "", err
	}

	dirpath := filepath.Join(config.Data.Path, string(dir))
	return dirpath, nil

}
