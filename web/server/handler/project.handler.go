package handler

import (
	"errors"
	"net/http"
	"net/url"
	"syredb/database"
	"syredb/lib"
	"syredb/service"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v5"
)

type ProjectHandler struct {
	db              *database.DBConnection
	project_service *service.ProjectService
	user_service    *service.UserService
}

func NewProjectHandler(
	db *database.DBConnection,
	project_service *service.ProjectService,
	user_service *service.UserService,

) *ProjectHandler {
	return &ProjectHandler{
		db:              db,
		project_service: project_service,
		user_service:    user_service,
	}
}

// Get all projects where user has at least one permission.
func (h *ProjectHandler) UserProjects(c *echo.Context) error {
	user_id := userId(c)
	projects, err := h.project_service.UserProjects(user_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not get user projects")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get user projects",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, projects)
}

func (h *ProjectHandler) ProjectWithUserPermission(c *echo.Context) error {
	user_id := userId(c)
	project_id, err := lib.ParseId[lib.ProjectId](c.QueryParam("id"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"id", c.Param("id"),
		).Info("could not parse project id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid id query",
			Payload:   nil,
		})
	}

	project, valid, err := h.project_service.GetProjectWithUserPermission(user_id, project_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", project_id,
		).Error("could not get project")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get project",
			Payload:   nil,
		})
	}
	if !valid {
		c.Logger().With(
			"user", user_id,
			"project", project_id,
		).Info("project not found")
		return c.NoContent(http.StatusNotFound)
	}
	if len(project.Permissions) == 0 {
		c.Logger().With(
			"user", user_id,
			"project", project_id,
		).Info("insufficient user permission")
		return c.NoContent(http.StatusForbidden)
	}
	return c.JSON(http.StatusOK, project)
}

func (h *ProjectHandler) ProjectCreate(c *echo.Context) error {
	user_id := userId(c)
	has_permission, err := h.user_service.UserHasDbPermission(user_id, service.DbPermissionProjectCreate)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not get user permission")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not create project",
			Payload:   nil,
		})
	}
	if !has_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permissions to create data schema")
		return c.NoContent(http.StatusForbidden)
	}

	var project service.ProjectCreate
	err = c.Bind(&project)
	if err != nil {
		c.Logger().With(
			"error", err,
			"payload", c.Request().Body,
		).Error("could not bind payload")
	}

	project_id, err := h.project_service.CreateProject(user_id, project)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", project,
			"request body", c.Request().Body,
		).Error("could not create project")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not create project",
			Payload:   nil,
		})
	}

	res := ResourceCreated[lib.ProjectId]{Id: project_id}
	loc := url.URL{Path: "/api/project"}
	loc.RawQuery = res.ToUrlQuery().Encode()
	c.Response().Header().Set(echo.HeaderLocation, loc.String())
	return c.JSON(http.StatusCreated, res)
}

func (h *ProjectHandler) ProjectResources(c *echo.Context) error {
	user_id := userId(c)
	project_id, err := lib.ParseId[lib.ProjectId](c.QueryParam("project"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"id", c.Param("id"),
		).Info("could not parse project id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid project query",
			Payload:   nil,
		})
	}

	sufficient_permission, err := h.project_service.UserHasProjectPermission(
		service.ProjectPermissionRead,
		user_id,
		project_id,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", project_id,
		).Error("could not get user project permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get project resources",
			Payload:   nil,
		})
	}
	if !sufficient_permission {
		c.Logger().With(
			"user", user_id,
			"project", project_id,
		).Info("insufficient permission for project resources")
		return c.NoContent(http.StatusForbidden)
	}

	resources, err := h.project_service.ProjectResources(user_id, project_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", project_id,
		).Error("could not get project resources")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get project resources",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, resources)
}

func (h *ProjectHandler) ProjectUpdate(c *echo.Context) error {
	type payloadUpdate struct {
		Project lib.ProjectId         `form:"project"`
		Update  service.ProjectUpdate `form:"update"`
	}

	user_id := userId(c)
	var payload payloadUpdate
	err := c.Bind(&payload)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not bind payload")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}

	has_permission, err := h.project_service.UserHasProjectPermission(
		service.ProjectPermissionModify,
		user_id,
		payload.Project,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", payload.Project,
		).Error("could not get project user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not update project user permissions",
			Payload:   nil,
		})
	}
	if !has_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission")
		return c.NoContent(http.StatusForbidden)
	}

	err = h.project_service.ProjectUpdate(payload.Project, payload.Update)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.Logger().With(
				"project", payload.Project,
			).Info("project does not exist")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_ITEM,
				Message:   "Project does not exist",
				Payload:   nil,
			})
		} else {
			c.Logger().With(
				"error", err,
				"project", payload.Project,
				"update", payload.Update,
			).Error("could not update project")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not update project",
				Payload:   nil,
			})
		}
	}

	return c.NoContent(http.StatusOK)
}

type ProjectUserPermissions struct {
	Permissions map[lib.UserId][]service.ProjectPermission
	Users       []service.User
}

func (h *ProjectHandler) ProjectUserPermissionsAll(c *echo.Context) error {
	user_id := userId(c)
	project_id, err := lib.ParseId[lib.ProjectId](c.QueryParam("id"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"id", c.Param("id"),
		).Info("could not parse project id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid project query",
			Payload:   nil,
		})
	}

	permissions, err := h.project_service.ProjectUserPermissionsAll(project_id)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not get project user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get project permissions",
			Payload:   nil,
		})
	}

	user_permissions := make(map[lib.UserId][]service.ProjectPermission)
	for _, permission := range permissions {
		if permission.Project != project_id {
			c.Logger().With(
				"invalid project", permission.Project,
			).Error("invalid user project permission retrieved")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not get project permissions",
				Payload:   nil,
			})
		}

		user_perms, ok := user_permissions[permission.User]
		if ok {
			user_permissions[permission.User] = append(user_perms, permission.Permission)
		} else {
			user_permissions[permission.User] = []service.ProjectPermission{permission.Permission}
		}
	}

	_, user_exists := user_permissions[user_id]
	if !(user_exists) {
		is_owner, err := h.user_service.IsDbOwner(user_id)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not get project permissions",
				Payload:   nil,
			})
		}
		if !is_owner {
			c.Logger().With(
				"user", user_id,
			).Info("user has insufficient permissions to access project permissions")
			return c.JSON(http.StatusForbidden, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INSUFFICIENT_PERMISSIONS,
				Message:   "You do not have sufficient permissions to access this data",
				Payload:   nil,
			})
		}
	}

	user_ids := make([]lib.UserId, 0, len(user_permissions))
	for user_id := range user_permissions {
		user_ids = append(user_ids, user_id)
	}
	users, err := h.user_service.UsersById(user_ids)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get users",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, ProjectUserPermissions{
		Permissions: user_permissions,
		Users:       users,
	})
}

type ProjectUserPermissionsUpdateDirectives struct {
	Remove []lib.UserId                               `form:"remove"`
	Set    map[lib.UserId][]service.ProjectPermission `form:"set"`
}
type ProjectUserPermissionsUpdate struct {
	Project lib.ProjectId                          `form:"project"`
	Update  ProjectUserPermissionsUpdateDirectives `form:"update"`
}

func (h *ProjectHandler) ProjectUserPermissionsUpdate(c *echo.Context) error {
	user_id := userId(c)
	var payload ProjectUserPermissionsUpdate
	err := c.Bind(&payload)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not bind payload")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}

	has_permission, err := h.project_service.UserHasProjectPermission(
		service.ProjectPermissionModify,
		user_id,
		payload.Project,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", payload.Project,
		).Error("could not get project user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not update project user permissions",
			Payload:   nil,
		})
	}
	if !has_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission")
		return c.NoContent(http.StatusForbidden)
	}

	err = h.project_service.ProjectUserPermissionsUpdate(payload.Project, payload.Update.Remove, payload.Update.Set)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", payload.Project,
			"remove", payload.Update.Remove,
			"set", payload.Update.Set,
		).Error("could not update project user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not update project user permissions",
			Payload:   nil,
		})
	}

	return c.NoContent(http.StatusOK)
}

// Add data to a project by creating a project data membership record.
func (h *ProjectHandler) AddData(c *echo.Context) error {
	type payloadData struct {
		Project lib.ProjectId `form:"project"`
		Data    lib.DataId    `form:"data"`
		Label   *string       `form:"label"`
	}

	user_id := userId(c)
	var payload payloadData
	err := c.Bind(&payload)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not bind payload")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}

	has_permission, err := h.project_service.UserHasProjectPermission(
		service.ProjectPermissionDataCreate,
		user_id,
		payload.Project,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", payload.Project,
		).Error("could not get project user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not add data",
			Payload:   nil,
		})
	}
	if !has_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission")
		return c.NoContent(http.StatusForbidden)
	}

	err = h.project_service.DataMembershipCreate(
		payload.Project,
		payload.Data,
		user_id,
		payload.Label,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data", payload,
		).Error("could not create project data membership")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not add data",
			Payload:   nil,
		})
	}

	return c.NoContent(http.StatusOK)
}
