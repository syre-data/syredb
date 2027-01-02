package handler

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syredb/database"
	"syredb/lib"
	"syredb/service"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v5"
)

const UserIdKey string = "user_id"

type UserHandler struct {
	db           *database.DBConnection
	user_service *service.UserService
	app_service  *service.AppService
}

func NewUserHandler(
	db *database.DBConnection,
	user_service *service.UserService,
	app_service *service.AppService,
) *UserHandler {
	return &UserHandler{
		db:           db,
		user_service: user_service,
		app_service:  app_service,
	}
}

func (h *UserHandler) User(c *echo.Context) error {
	auth_user_id := userId(c)
	user_id_str := c.QueryParam("id")
	var user_id lib.UserId
	if user_id_str == "" {
		user_id = auth_user_id
	} else {
		parsed, err := lib.ParseId[lib.UserId](user_id_str)
		if err != nil {
			c.Logger().With(
				"error", err,
				"user", auth_user_id,
				"id", user_id_str,
			).Info("could not parse user id")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_UUID,
				Message:   "Invalid id query",
				Payload:   nil,
			})
		}
		user_id = parsed
	}

	user, valid, err := h.user_service.UserById(user_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", auth_user_id,
		).Error("could not get user from session token")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get user",
			Payload:   nil,
		})
	}

	if !valid {
		return c.NoContent(http.StatusNotFound)
	}

	return c.JSON(http.StatusOK, user)
}

// Check if the user has the given permission.
// If not return a no content response with http status Forbidden.
func (h *UserHandler) guardUserHasDbPermission(c *echo.Context, permission service.DbPermission) error {
	user_id := userId(c)
	has_permission, err := h.user_service.UserHasDbPermission(user_id, permission)
	if err != nil {
		c.Logger().With("error", err).Error("could not verify user permission")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not verify user permission",
			Payload:   nil,
		})
	}
	if !has_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission for project resources")
		return c.NoContent(http.StatusForbidden)
	}

	return nil
}

func (h *UserHandler) UsersAll(c *echo.Context) error {
	users, err := h.user_service.AllUsers()
	if err != nil {
		c.Logger().With("error", err).Error("could not get user")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not verify user permission",
			Payload:   c.Get("request_id"),
		})
	}

	return c.JSON(http.StatusOK, users)
}

// Create a new user.
// For database owner permissions to be assigned, the assigning user must be a database owner.
// If the password field is left blank, a random one is assigned and emailed to the new user.
// If emailing the password fails, the password is sent back in the response.
func (h *UserHandler) UserCreate(c *echo.Context) error {
	const err_msg = "Could not create user"

	err := h.guardUserHasDbPermission(c, service.DbPermissionUserCreate)
	if err != nil {
		return err
	}

	var user service.UserCreate
	err = c.Bind(&user)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user,
			"request body", c.Request().Body,
		).Error("could not bind request data")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	user_id := userId(c)
	if slices.Contains(user.DbPermissions, service.DbPermissionOwner) {
		userIsOwner, err := h.user_service.IsDbOwner(user_id)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   err_msg,
				Payload:   nil,
			})
		}
		if !userIsOwner {
			return c.JSON(http.StatusForbidden, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INSUFFICIENT_PERMISSIONS,
				Message:   "Must be a database owner to assign owners",
				Payload:   nil,
			})
		}
	}

	if strings.TrimSpace(user.Password) == "" {
		user.Password = rand.Text()
	}
	id, err := h.user_service.CreateUser(user)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == string(DB_ERR_DUPLICATE_RECORD) {
				return c.JSON(http.StatusConflict, AppError{
					RequestId: requestId(c),
					Code:      APP_ERR_ENTITY_ALREADY_EXISTS,
					Message:   fmt.Sprintf("User with email %s already exists", user.Email),
					Payload:   nil,
				})
			}
		} else {
			c.Logger().With(
				"error", err,
				"user", user,
			).Error("could not create user")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   err_msg,
				Payload:   nil,
			})
		}
	}

	const subject = "SyreDB | Welcome!"
	message := fmt.Sprintf(
		`Welcome to SyreDB. 
		You can log in with this email and the password:
		%s
		
		You can change your password once you log in.`,
		user.Password,
	)
	err = h.app_service.SendMail(user.Email, subject, message)
	if err != nil {
		c.Logger().With("error", err).Error("could not send user creation email")
		return c.JSON(http.StatusInternalServerError, AppError{
			Code:    APP_ERR_EMAIL_NOT_SENT,
			Payload: user.Password,
		})
	}

	res := ResourceCreated[lib.UserId]{Id: id}
	loc := url.URL{Path: "/api/user"}
	loc.RawQuery = res.ToUrlQuery().Encode()
	c.Response().Header().Set(echo.HeaderLocation, loc.String())
	return c.JSON(http.StatusCreated, res)
}

func (h *UserHandler) UserUpdate(c *echo.Context) error {
	err := h.guardUserHasDbPermission(c, service.DbPermissionUserModify)
	if err != nil {
		return err
	}

	update := new(service.User)
	err = c.Bind(update)
	if err != nil {
		c.Logger().With("error", err).Error("could not bind request data")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}
	err = h.user_service.UserUpdate(*update)
	if err != nil {
		c.Logger().With(
			"error", err,
			"update", update,
		).Error("could not update user")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not update user",
			Payload:   nil,
		})
	}

	return nil
}

func (h *UserHandler) DeactivateUser(c *echo.Context) error {
	err := h.guardUserHasDbPermission(c, service.DbPermissionUserModify)
	if err != nil {
		return err
	}
	user_id := userId(c)

	user_to_deactivate, err := lib.ParseId[lib.UserId](c.FormValue("user"))
	if err != nil {
		c.Logger().With(
			"active user", user_id,
			"deactivate user", c.FormValue("user"),
		).Info("could not parse user id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid user query",
			Payload:   nil,
		})
	}

	// SAFETY: User must not be able to deactivate themselves.
	if user_id == user_to_deactivate {
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_LOGICAL,
			Message:   "A user can not deactivate themselves",
			Payload:   nil,
		})
	}

	err = h.user_service.DeactivateUser(user_to_deactivate)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not deactivate user",
			Payload:   nil,
		})
	}

	return c.NoContent(http.StatusOK)
}

func (h *UserHandler) PasswordReset(c *echo.Context) error {
	type payloadData struct {
		User lib.UserId
	}

	err := h.guardUserHasDbPermission(c, service.DbPermissionUserModify)
	if err != nil {
		return err
	}

	var payload payloadData
	err = c.Bind(&payload)
	if err != nil {
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   payload,
		})
	}

	user, valid, err := h.user_service.UserById(payload.User)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get user",
			Payload:   nil,
		})
	}
	if !valid {
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_ENTITY_NOT_FOUND,
			Message:   "User does not exist",
			Payload:   nil,
		})
	}

	password := rand.Text()
	err = h.user_service.PasswordUpdate(user.Id, password)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Password could not be updated",
			Payload:   payload,
		})
	}

	const subject = "SyreDB | Password reset"
	message := fmt.Sprintf(
		`Your SyreDB password has been reset. 
		You can log in with this email and the password:
		%s
		
		You can change your password once you log in.`,
		password,
	)
	err = h.app_service.SendMail(user.Email, subject, message)
	if err != nil {
		c.Logger().With("error", err).Error("could not send password reset email")
		return c.JSON(http.StatusInternalServerError, AppError{
			Code:    APP_ERR_EMAIL_NOT_SENT,
			Payload: password,
		})
	}

	return c.NoContent(http.StatusOK)

}

func (h *UserHandler) PasswordUpdate(c *echo.Context) error {
	type payloadData struct {
		Current string
		Update  string
	}

	user_id := userId(c)

	var payload payloadData
	err := c.Bind(&payload)
	if err != nil {
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   payload,
		})
	}

	valid, err := h.user_service.Authenticate(user_id, payload.Current)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not authenticate user",
			Payload:   nil,
		})
	}
	if !valid {
		return c.NoContent(http.StatusUnauthorized)
	}

	password := payload.Update
	lowerCase := regexp.MustCompile(`[a-z]`)
	upperCase := regexp.MustCompile(`[A-Z]`)
	numberPtrn := regexp.MustCompile(`\d`)
	specialChar := regexp.MustCompile(`[!@#$%^&*]`)
	if len(password) < 8 ||
		len(password) > 32 ||
		!lowerCase.MatchString(password) ||
		!upperCase.MatchString(password) ||
		!numberPtrn.MatchString(password) ||
		!specialChar.MatchString(password) {
		return c.JSON(http.StatusBadRequest, AppError{
			Code:    APP_ERR_INVALID_PASSWORD,
			Message: "New password is invalid",
		})
	}

	err = h.user_service.PasswordUpdate(user_id, password)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not update password",
			Payload:   payload,
		})
	}

	return c.NoContent(http.StatusOK)
}

// TODO: Limit results without limit query
func (h *UserHandler) UserSearch(c *echo.Context) error {
	user_id := userId(c)

	query := c.QueryParam("query")
	if len(query) == 0 {
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_OTHER,
			Message:   "Query can not be empty",
			Payload:   nil,
		})
	}

	limit := -1
	limit_str := strings.TrimSpace(c.QueryParam("limit"))
	if limit_str != "" {
		limit_val, err := strconv.Atoi(limit_str)
		if err != nil {
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_OTHER,
				Message:   "Invalid limit query",
				Payload:   nil,
			})
		}

		limit = limit_val
	}

	users, err := h.user_service.QueryUsers(query, limit)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"query", query,
		).Error("could not search users")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not search users",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, users)
}
