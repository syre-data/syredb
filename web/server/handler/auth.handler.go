package handler

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v5"

	"syredb/database"
	"syredb/lib"
	"syredb/service"
)

const EnvSessionSecretKey string = "SYREDB_SESSION_SECRET"
const SessionTokenKey string = "session_token"
const SessionDuration = time.Hour * 24
const ApiClientTokenKey string = "token"

type JWTCustomClaims struct {
	SessionId lib.SessionToken `json:"session_id"`
	jwt.RegisteredClaims
}

type AuthHandler struct {
	db           *database.DBConnection
	auth_service *service.AuthService
}

func NewAuthHandler(
	db *database.DBConnection,
	auth_service *service.AuthService,
) *AuthHandler {
	return &AuthHandler{db: db, auth_service: auth_service}
}

func (h *AuthHandler) Login(c *echo.Context) error {
	email := c.FormValue("email")
	password := c.FormValue("password")
	remember := c.FormValue("remember") != ""

	if email == "" || password == "" {
		return c.NoContent(http.StatusUnauthorized)
	}

	var user_id lib.UserId
	user_id_query := "SELECT _id FROM user_ WHERE email=$1"
	err := h.db.Conn.QueryRow(c.Request().Context(), user_id_query, email).Scan(&user_id)
	if errors.Is(err, pgx.ErrNoRows) {
		return c.NoContent(http.StatusUnauthorized)
	}
	if err != nil {
		c.Logger().With(
			"error", err,
			"email", email,
		).Error("could not retrieve user id")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not authenticate user",
			Payload:   nil,
		})
	}

	hash, err := h.auth_service.PasswordHash(user_id)
	if err != nil {
		c.Logger().With("error", err).Error("could not retrieve user auth hash")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_COULD_NOT_AUTHENTICATE_USER,
			Message:   "Could not authenticate user",
			Payload:   nil,
		})
	}

	authenticated, err := h.auth_service.ComparePasswordAndHash(password, hash)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user id", user_id,
		).Error("could not authenticate user")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_OTHER,
			Message:   "Could not authenticate user",
			Payload:   nil,
		})
	}

	if !authenticated {
		return echo.ErrUnauthorized
	}

	var session_expiration time.Time
	if remember {
		session_expiration = time.Now().Add(time.Hour * 24 * 365)
	} else {
		session_expiration = time.Now().Add(SessionDuration)
	}

	session_id, err := h.auth_service.CreateSession(user_id, session_expiration)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"expires", session_expiration,
		).Error("could not create user session")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_SESSION_TOKEN_NOT_CREATED,
			Message:   "Could not create a session token",
			Payload:   nil,
		})
	}

	registered_claims := jwt.RegisteredClaims{}
	if !remember {
		registered_claims.ExpiresAt = jwt.NewNumericDate(session_expiration)
	}
	claims := &JWTCustomClaims{
		// TODO: add struct field names.
		session_id,
		registered_claims,
	}

	session_secret, session_secret_exists := os.LookupEnv(EnvSessionSecretKey)
	if !session_secret_exists {
		panic(fmt.Sprintf("%s does not exist, can not sign token", EnvSessionSecretKey))
	}
	token_data := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := token_data.SignedString([]byte(session_secret))
	if err != nil {
		return err
	}

	// TODO: Check security.
	cookie := &http.Cookie{
		HttpOnly: true,
		Secure:   false,
		Path:     "/",
		Domain:   "",
		SameSite: http.SameSiteLaxMode,
		Name:     SessionTokenKey,
		Value:    token,
		Expires:  session_expiration,
	}
	c.SetCookie(cookie)

	return c.NoContent(http.StatusOK)
}

func (h *AuthHandler) Logout(c *echo.Context) error {
	token, err := echo.ContextGet[*jwt.Token](c, SessionTokenKey)
	if err != nil {
		c.Logger().With(
			"error", err,
			"token", token,
		).Error("invalid jwt token")
		return err
	}

	claims := token.Claims.(*JWTCustomClaims)
	session_token := claims.SessionId

	err = h.auth_service.DeactivateSession(session_token)
	if err != nil {
		c.Logger().With("session token", session_token).Error("could not deactivate session")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_SESSION_NOT_DEACTIVATED,
			Message:   "Could not deactivate session",
			Payload:   nil,
		})
	}

	cookie := &http.Cookie{
		HttpOnly: true,
		Secure:   false,
		Path:     "/",
		Domain:   "",
		SameSite: http.SameSiteLaxMode,
		Name:     SessionTokenKey,
		Value:    "",
		MaxAge:   -1,
	}
	c.SetCookie(cookie)
	return c.NoContent(http.StatusOK)
}

// Deactivate a session token.
func (h *AuthHandler) Deactivate(c *echo.Context) error {
	token, err := lib.ParseId[lib.SessionToken](c.FormValue("token"))
	if err != nil {
		c.Logger().With(
			"error", err,
		).Info("could not parse request token")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_SESSION_TOKEN,
			Message:   "Invalid session token",
			Payload:   nil,
		})
	}

	err = h.auth_service.DeactivateSession(token)
	if err != nil {
		c.Logger().With(
			"error", err,
			"token", token,
		).Error("could not deactivate session token")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_SESSION_NOT_DEACTIVATED,
			Message:   "Could not deactivate session",
			Payload:   nil,
		})
	}

	return c.NoContent(http.StatusOK)
}
