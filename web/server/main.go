package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	echojwt "github.com/labstack/echo-jwt/v5"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"syredb/database"
	"syredb/handler"
	"syredb/service"
)

//go:embed dist/frontend/*
var frontendFs embed.FS

const devFrontendPath = "../frontend/dist"
const prodFrontendPath = "dist/frontend"
const JWTContextKey string = "user"
const EnvKey = "SYREDB_ENV"
const IncludePath = "../frontend/dist"
const ViteUrl = "http://localhost:5173"

func main() {
	envCtx := os.Getenv(EnvKey)

	ctx := context.Background()
	db_credentials, err := database.CollectCredentialsFromEnvAndFlags()
	if err != nil {
		panic(fmt.Errorf("could not obtain database credentials: #%v", err))
	}

	db, err := database.Connect(db_credentials)
	if err != nil {
		panic(fmt.Errorf("could not connect to database: #%v", err))
	}
	defer db.Close()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug, AddSource: true}))
	origin_web_client, ok, err := dataOriginWebClientId(ctx, db)
	if err != nil {
		logger.With(
			"error", err,
		).Error("could not get web client data origin")
		panic("could not get web client data origin")
	}
	if !ok {
		logger.Warn("web client data origin not found")
		panic("web client data origin not found")
	}

	app_ctx := &service.AppContext{
		OriginWebClient: origin_web_client,
	}

	e := echo.New()
	e.Logger = logger

	api_middleware := NewApiMiddleware(ctx, db)
	api_client_middleware := NewApiClientMiddleware(ctx, db)

	app_service := service.NewAppService(ctx, e.Logger, db)
	auth_service := service.NewAuthService(ctx, e.Logger, db)
	user_service := service.NewUserService(ctx, e.Logger, db, auth_service)
	transform_service := service.NewTransformService(ctx, e.Logger, db, app_service)
	data_service := service.NewDataService(ctx, e.Logger, db, app_ctx, app_service, user_service, transform_service)
	project_service := service.NewProjectService(ctx, e.Logger, db, user_service, data_service, transform_service)
	query_service := service.NewQueryService(ctx, e.Logger, db, data_service)

	app_handler := handler.NewAppHandler(app_service)
	auth_handler := handler.NewAuthHandler(db, auth_service)
	user_handler := handler.NewUserHandler(db, user_service, app_service)
	project_handler := handler.NewProjectHandler(db, project_service, user_service)
	transform_handler := handler.NewTransformHandler(db, transform_service, user_service, data_service)
	data_handler := handler.NewDataHandler(db, app_ctx, data_service, app_service, user_service, project_service, transform_service, query_service)
	query_handler := handler.NewQueryHandler(db, query_service)
	api_client_handler := handler.NewApiClientHandler(db, auth_service, user_service, data_service, project_service)

	transform_daemon_logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug, AddSource: true}))
	transform_daemon := NewScriptDaemon(ctx, transform_daemon_logger, db, app_service, data_service)
	go transform_daemon.Start(ctx)

	env_session_secret, env_session_secret_exists := os.LookupEnv(handler.EnvSessionSecretKey)
	if !env_session_secret_exists {
		env_session_secret = "secret"
		os.Setenv(handler.EnvSessionSecretKey, env_session_secret)
	}

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Set("env", envCtx)
			return next(c)
		}
	})
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"http://localhost:8080", "https://localhost:8080"},
		AllowCredentials: true,
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
	}))
	e.Use(echojwt.WithConfig(echojwt.Config{
		ContextKey:  handler.SessionTokenKey,
		SigningKey:  []byte(env_session_secret),
		TokenLookup: fmt.Sprintf("cookie:%s", handler.SessionTokenKey),
		NewClaimsFunc: func(c *echo.Context) jwt.Claims {
			return new(handler.JWTCustomClaims)
		},
		ErrorHandler: func(c *echo.Context, err error) error {
			if errors.Is(err, echojwt.ErrJWTInvalid) {
				c.Logger().With(
					"error", err,
					"cookies", c.Request().Cookies(),
				).Info("could not get jwt from cookie")
				return c.NoContent(http.StatusUnauthorized)
			}

			return nil
		},
		ContinueOnIgnoredError: true,
	}))

	var static_root string
	var fileSystem fs.FS
	if envCtx == "production" {
		static_root = prodFrontendPath
		fileSystem = frontendFs
	} else {
		root, err := filepath.Abs(devFrontendPath)
		if err != nil {
			panic(err)
		}
		static_root = root
		fileSystem = nil
	}
	e.Use(middleware.StaticWithConfig(middleware.StaticConfig{
		Root:       static_root,
		Index:      "index.html",
		HTML5:      true,
		Browse:     false,
		IgnoreBase: false,
		Filesystem: fileSystem,
		Skipper: middleware.Skipper(func(c *echo.Context) bool {
			_, jwt_err := echo.ContextGet[*jwt.Token](c, handler.SessionTokenKey)
			valid_token := jwt_err == nil

			path := c.Request().URL.Path
			api_call := strings.HasPrefix(path, "/api")
			resource_call := strings.HasPrefix(path, "/resource")
			return !valid_token || api_call || resource_call
		}),
	}))

	e.Static("public", "_public")
	e.Renderer = &echo.TemplateRenderer{
		Template: template.Must(template.ParseGlob("templates/*.tmpl")),
	}

	register_routes(
		e,
		api_middleware,
		api_client_middleware,
		app_handler,
		auth_handler,
		user_handler,
		project_handler,
		data_handler,
		transform_handler,
		query_handler,
		api_client_handler,
	)
	if envCtx == "production" {
		serve_prod(e)
	} else {
		proxy_to_vite(e)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sc := echo.StartConfig{
		Address:         ":3000",
		GracefulTimeout: 5 * time.Second,
	}
	if err := sc.Start(ctx, e); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}

type ApiMiddleware struct {
	ctx context.Context
	db  *database.DBConnection
}

func NewApiMiddleware(ctx context.Context, db *database.DBConnection) *ApiMiddleware {
	return &ApiMiddleware{ctx: ctx, db: db}
}

func (m *ApiMiddleware) SessionTokenFromJWT(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		token, err := echo.ContextGet[*jwt.Token](c, handler.SessionTokenKey)
		if err != nil {
			c.Logger().With(
				"error", err,
			).Info("jwt token not found in context")
			return c.NoContent(http.StatusUnauthorized)
		}

		claims := token.Claims.(*handler.JWTCustomClaims)
		c.Set(handler.SessionTokenKey, claims.SessionId)
		return next(c)
	}
}

func (m *ApiMiddleware) UserIdFromSessionToken(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		session_token := c.Get(handler.SessionTokenKey)
		if session_token == nil {
			panic("session token not set on context")
		}
		session_token = session_token.(uuid.UUID)

		var user uuid.UUID
		query := "SELECT _user FROM _user_session_ WHERE _token=$1 AND _expires>$2 AND active=true"
		err := m.db.Conn.QueryRow(m.ctx, query, session_token, time.Now()).Scan(&user)
		if errors.Is(err, pgx.ErrNoRows) {
			c.SetCookie(&http.Cookie{
				HttpOnly: true,
				Path:     "/",
				SameSite: http.SameSiteLaxMode,
				Name:     handler.SessionTokenKey,
				Value:    "",
				MaxAge:   -1,
			})
			return c.NoContent(http.StatusUnauthorized)
		}
		if err != nil {
			c.Logger().With(
				"error", err,
				"token", session_token,
			).Error("could not get session user")
			return err
		}

		c.Set(handler.UserIdKey, user)
		return next(c)
	}
}

type ApiClientMiddleware struct {
	ctx context.Context
	db  *database.DBConnection
}

func NewApiClientMiddleware(ctx context.Context, db *database.DBConnection) *ApiClientMiddleware {
	return &ApiClientMiddleware{ctx: ctx, db: db}
}

func (m *ApiClientMiddleware) TokenFromRequest(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		token := c.FormValue(handler.ApiClientTokenKey)
		if token == "" {
			c.Logger().Warn("no token provided")
			return echo.NewHTTPError(
				http.StatusBadRequest,
				"no token provided",
			)
		}
		c.Set(handler.ApiClientTokenKey, token)

		return next(c)
	}
}

func (m *ApiClientMiddleware) UserIdFromToken(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		token := c.Get(handler.ApiClientTokenKey)
		if token == nil {
			panic("token not set on context")
		}
		token = token.(string)

		var user uuid.UUID
		query := "SELECT _user FROM _user_session_ WHERE _token=$1 AND _expires>$2 AND active=true"
		err := m.db.Conn.QueryRow(m.ctx, query, token, time.Now()).Scan(&user)
		if err != nil {
			c.Logger().With(
				"error", err,
				"token", token,
			).Error("could not get session user")
			return err
		}

		c.Set(handler.UserIdKey, user)
		return next(c)
	}
}

// Note: When registering new base routes,
// you may need to update the vite proxy for dev in `../frontend/vite.config.ts`.
func register_routes(
	e *echo.Echo,
	api_middleware *ApiMiddleware,
	client_middleware *ApiClientMiddleware,
	app *handler.AppHandler,
	auth *handler.AuthHandler,
	user *handler.UserHandler,
	project *handler.ProjectHandler,
	data *handler.DataHandler,
	transform *handler.TransformHandler,
	query *handler.QueryHandler,
	api_client *handler.ApiClientHandler,
) {
	e.GET("/", app.Index)
	e.POST("/login", auth.Login)
	e.GET("/logout", auth.Logout)

	// internal
	api := e.Group("/api")
	api.Use(api_middleware.SessionTokenFromJWT)
	api.Use(api_middleware.UserIdFromSessionToken)

	api.PUT("/logout", auth.Deactivate)
	api.GET("/app/db-permissions", app.DbPermissions)
	api.GET("/app/project-permissions", app.ProjectPermissions)
	api.GET("/user", user.User)
	api.PUT("/user", user.UserUpdate)
	api.POST("/user/create", user.UserCreate)
	api.PUT("/user/deactivate", user.DeactivateUser)
	api.PUT("/user/password/reset", user.PasswordReset)
	api.PUT("/user/password/update", user.PasswordUpdate)
	api.GET("/users", user.UsersAll)
	api.GET("/user/search", user.UserSearch)
	api.GET("/data-schemas", data.DataSchemasGetAll)
	api.POST("/data-schema", data.DataSchemaCreate)
	api.GET("/data-schema", data.DataSchema)
	api.PUT("/data-schema", data.DataSchemaUpdate)
	api.GET("/data-types", data.DataTypesGetAll)
	api.POST("/data-type", data.DataTypeCreate)
	api.GET("/data-type", data.DataType)
	api.PUT("/data-type", data.DataTypeUpdate)
	api.GET("/data-type/resources", data.DataTypeResources)
	api.GET("/data-type-transforms", transform.DataTypeTransformsAll)
	api.POST("/data-type-transform", transform.DataTypeTransformCreate)
	api.GET("/data-type-transform", transform.DataTypeTransform)
	api.PUT("/data-type-transform", transform.DataTypeTransformUpdate)
	api.GET("/project", project.ProjectWithUserPermission)
	api.POST("/project", project.ProjectCreate)
	api.PUT("/project", project.ProjectUpdate)
	api.POST("/project/data", project.AddData)
	api.POST("/project/data/query", query.ProjectDataFilter)
	api.GET("/projects", project.UserProjects)
	api.GET("/project/resources", project.ProjectResources)
	api.GET("/project/user-permissions", project.ProjectUserPermissionsAll)
	api.PUT("/project/user-permissions", project.ProjectUserPermissionsUpdate)
	api.POST("/data", data.DataIngest)
	api.GET("/data", data.Data)
	api.PUT("/data", data.DataUpdate)
	api.PATCH("/data/resources", data.DataResourcesPatch)
	api.GET("/data/recent", data.DataRecent)
	api.GET("/data/values", data.DataValues)
	api.GET("/data/values/preview", data.DataValuesPreview)
	api.PUT("/data/properties", data.DataPropertiesUpdate)
	api.POST("/data/notes", data.DataNotesCreate)
	api.POST("/data/query", query.DataQuery)
	api.GET("/data/orphaned", data.OrphanedData)
	api.GET("/data/stats", data.DataStats)
	api.GET("/data/scan", data.DataScan)
	api.GET("/data-origins", data.DataOrigins)
	api.GET("/data-origin", data.DataOrigin)
	api.PUT("/data-origin", data.DataOriginUpdate)
	api.POST("/data-origin", data.DataOriginCreate)

	resource := e.Group("/resource")
	resource.Use(api_middleware.SessionTokenFromJWT)
	resource.Use(api_middleware.UserIdFromSessionToken)

	resource.GET("/data", data.DownloadDataValuesSingle)
	resource.POST("/data", data.DownloadDataValues)
	resource.GET("/data/source", data.DownloadDataSource)
	resource.GET("/project/data", data.DownloadProjectDataValuesAll)
	resource.GET("/data-type-transform/script", transform.DataTypeTransformDownloadScript)

	// client libraries
	e.POST("/api/client/authenticate", api_client.Authenticate)

	client := e.Group("/api/client")
	client.Use(client_middleware.TokenFromRequest)
	client.Use(client_middleware.UserIdFromToken)

	client.POST("/deactivate", api_client.Deactivate)
	client.GET("/user", api_client.User)
	client.GET("/data-type", api_client.DataType)
	client.POST("/data", api_client.DataCreate)
	client.GET("/user-projects", api_client.UserProjects)
}

func serve_prod(e *echo.Echo) {
	dist, err := fs.Sub(frontendFs, "frontend/dist")
	if err != nil {
		panic(err)
	}

	e.GET("/*", echo.WrapHandler(http.FileServer(http.FS(dist))))
}

func proxy_to_vite(e *echo.Echo) {
	vite_url, _ := url.Parse(ViteUrl)
	proxy := httputil.NewSingleHostReverseProxy(vite_url)

	e.GET("/*", echo.WrapHandler(proxy))
}

// Get a web client data origin id.
// First return value is the origin, if valid.
// Second return value is whether the origin is valid. i.e. If it was found.
// Third return value is an error that ocurred.
func dataOriginWebClientId(ctx context.Context, db *database.DBConnection) (uuid.UUID, bool, error) {
	var id uuid.UUID
	query := "SELECT _id FROM data_origin_ WHERE label=$1"
	err := db.Conn.QueryRow(ctx, query, service.DATA_ORIGIN_WEB_CLIENT_LABEL).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, false, nil
		} else {
			return uuid.Nil, false, err
		}
	}

	return id, true, nil
}
