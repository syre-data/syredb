package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"syredb/database"
	"syredb/lib"
	"syredb/service"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v5"
)

type ApiClientHandler struct {
	db              *database.DBConnection
	auth_service    *service.AuthService
	user_service    *service.UserService
	data_service    *service.DataService
	project_service *service.ProjectService
}

func NewApiClientHandler(
	db *database.DBConnection,
	auth_service *service.AuthService,
	user_service *service.UserService,
	data_service *service.DataService,
	project_service *service.ProjectService,
) *ApiClientHandler {
	return &ApiClientHandler{
		db:              db,
		auth_service:    auth_service,
		user_service:    user_service,
		data_service:    data_service,
		project_service: project_service,
	}
}

func (h *ApiClientHandler) Authenticate(c *echo.Context) error {
	type credentials struct {
		Email      string    `form:"email"`
		Password   string    `form:"password"`
		Expiration time.Time `form:"expiration"`
	}

	var creds credentials
	err := echo.BindBody(c, &creds)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Info("could not bind request data")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}
	if creds.Email == "" || creds.Password == "" || time.Now().After(creds.Expiration) {
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Credentials are invalid",
			Payload:   nil,
		})
	}

	var user_id lib.UserId
	user_id_query := "SELECT _id FROM user_ WHERE email=$1"
	err = h.db.Conn.QueryRow(
		c.Request().Context(),
		user_id_query,
		creds.Email,
	).Scan(&user_id)
	if errors.Is(err, pgx.ErrNoRows) {
		return c.NoContent(http.StatusUnauthorized)
	}
	if err != nil {
		c.Logger().With(
			"error", err,
			"email", creds.Email,
		).Error("could not retrieve user id")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not authenticate user",
			Payload:   nil,
		})
	}

	var hash string
	auth_query := "SELECT auth FROM user_auth_ WHERE _id=$1"
	err = h.db.Conn.QueryRow(c.Request().Context(), auth_query, user_id).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return c.NoContent(http.StatusUnauthorized)
	}
	if err != nil {
		c.Logger().With("error", err).Error("could not retrieve user auth hash")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not authenticate user",
			Payload:   nil,
		})
	}

	authenticated, err := h.auth_service.ComparePasswordAndHash(creds.Password, hash)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user id", user_id,
		).Error("could not compare password to hash")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_ITEM,
			Message:   "Could not authenticate user",
			Payload:   nil,
		})
	}

	if !authenticated {
		return c.NoContent(http.StatusUnauthorized)
	}

	token, err := h.auth_service.CreateSession(user_id, creds.Expiration)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"expires", creds.Expiration,
		).Error("could not create user session")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not create user session",
			Payload:   nil,
		})
	}

	return c.String(http.StatusOK, token.String())
}

func (h *ApiClientHandler) Deactivate(c *echo.Context) error {
	token, err := lib.ParseId[lib.SessionToken](c.FormValue("token"))
	if err != nil {
		c.Logger().With(
			"error", err,
		).Info("could not parse request token")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid token",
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

type ApiUser struct {
	Id    lib.UserId `json:"id"`
	Email string     `json:"email"`
	Name  string     `json:"name"`
}

func (h *ApiClientHandler) User(c *echo.Context) error {
	user_id := userId(c)
	user, ok, err := h.user_service.UserById(user_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("invalid user")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get user",
			Payload:   nil,
		})
	}
	if !ok {
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_ITEM,
			Message:   "Invalid user",
			Payload:   nil,
		})
	}

	info := ApiUser{
		Id:    user.Id,
		Email: user.Email,
		Name:  user.Name,
	}
	return c.JSON(http.StatusOK, info)
}

func (h *ApiClientHandler) DataType(c *echo.Context) error {
	type schemaField struct {
		Label    string            `json:"label"`
		Dtype    service.ValueType `json:"dtype"`
		Required bool              `json:"required"`
		Nullable bool              `json:"nullable"`
	}

	type dataSchema struct {
		Cardinality service.DataSchemaCardinality `json:"cardinality"`
		Fields      []schemaField                 `json:"fields"`
	}

	type dataSource struct {
		Label       string                        `json:"label"`
		Required    bool                          `json:"required"`
		Cardinality service.DataSourceCardinality `json:"cardinality"`
		MediaTypes  []string                      `json:"media_types"`
	}

	data_type_label := c.FormValue("data_type")
	if data_type_label == "" {
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "data_type form value must be set",
			Payload:   nil,
		})
	}

	var data_type service.DataType
	data_type_id, err := lib.ParseId[lib.DataTypeId](data_type_label)
	if err != nil {
		dtype, valid, err := h.data_service.DataTypeByLabel(data_type_label)
		if err != nil {
			c.Logger().With(
				"error", err,
				"data type", data_type_id,
			).Error("could not get data type")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not get data type",
				Payload:   nil,
			})
		}
		if !valid {
			return c.NoContent(http.StatusNotFound)
		}
		data_type = dtype
	} else {
		dtype, valid, err := h.data_service.DataTypeById(data_type_id)
		if err != nil {
			c.Logger().With(
				"error", err,
				"data type", data_type_id,
			).Error("could not get data type")
			return c.NoContent(http.StatusNotFound)
		}
		if !valid {
			return c.NoContent(http.StatusNotFound)
		}
		data_type = dtype
	}

	switch data_type.DataStorage() {
	case service.DataStorageFiles:
		dtype := data_type.(service.DataTypeFiles)
		sources := make([]dataSource, len(dtype.Sources))
		for idx, source := range dtype.Sources {
			sources[idx] = dataSource{
				Label:       source.Label,
				Required:    source.Required,
				Cardinality: source.Cardinality,
				MediaTypes:  source.MediaTypes,
			}
		}

		info := make(map[string]any, 3)
		info["storage"] = service.DataStorageFiles
		info["id"] = dtype.Id
		info["sources"] = sources
		return c.JSON(http.StatusOK, info)

	case service.DataStorageTable:
		dtype := data_type.(service.DataTypeTable)
		dschema, valid, err := h.data_service.DataSchemaById(dtype.Schema)
		if err != nil {
			c.Logger().With(
				"error", err,
				"data type", dtype.Id,
			).Error("could not get data schema")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not get data schema",
				Payload:   nil,
			})
		}
		if !valid {
			c.Logger().With(
				"data type", dtype.Id,
			).Error("data schema not found")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_ENTITY_NOT_FOUND,
				Message:   "Data schema not found",
				Payload:   nil,
			})
		}

		fields := make([]schemaField, len(dschema.Fields))
		for idx, field := range dschema.Fields {
			fields[idx] = schemaField{
				Label:    field.Label,
				Dtype:    field.DType,
				Required: field.Required,
				Nullable: field.Nullable,
			}
		}
		schema := dataSchema{
			Cardinality: dschema.Cardinality,
			Fields:      fields,
		}

		info := make(map[string]any, 3)
		info["storage"] = service.DataStorageTable
		info["id"] = dtype.Id
		info["schema"] = schema
		return c.JSON(http.StatusOK, info)

	default:
		panic("unexpected service.DataStorage")
	}
}

type propertyValue struct {
	Key   string               `json:"key"`
	Type  service.PropertyType `json:"dtype"`
	Value any                  `json:"value"`
}
type schemaField struct {
	Label  string `json:"label"`
	Values any    `json:"values"`
}
type dataSource struct {
	Label string `json:"label"`
	Value any    `json:"value"`
}
type dataCreate struct {
	Type       lib.DataTypeId           `json:"type"`
	Origin     string                   `json:"origin"`
	Visibility service.Visibility       `json:"visibility"`
	Timestamp  time.Time                `json:"timestamp"`
	Properties []propertyValue          `json:"properties"`
	Tags       []string                 `json:"tags"`
	Notes      []service.DataNoteCreate `json:"notes"`
	Storage    service.DataStorage      `json:"storage"`
	Fields     []schemaField            `json:"fields"`
	Sources    []dataSource             `json:"sources"`
}

func (h *ApiClientHandler) DataCreate(c *echo.Context) error {
	token := c.Get(ApiClientTokenKey).(string)
	user := userId(c)
	data_str := c.FormValue("data")
	if data_str == "" {
		c.Logger().Debug("data not present")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "data form value must be set",
			Payload:   nil,
		})
	}
	var data dataCreate
	err := json.Unmarshal([]byte(data_str), &data)
	if err != nil {
		c.Logger().With(
			"error", err,
			"token", token,
			"data", data_str,
		).Error("could not unmarshal data")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}

	var origin service.DataOrigin
	origin_id, err := lib.ParseId[lib.DataOriginId](data.Origin)
	if err != nil {
		orig, valid, err := h.data_service.DataOriginByLabel(data.Origin)
		if err != nil {
			c.Logger().With(
				"error", err,
				"origin", data.Origin,
			).Error("could not get data origin")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not get data origin",
				Payload:   nil,
			})
		}
		if !valid {
			c.Logger().With(
				"error", err,
				"origin", data.Origin,
			).Error("data origin not found")
			return c.JSON(http.StatusBadRequest, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_ENTITY_NOT_FOUND,
				Message:   "Data origin not found",
				Payload:   nil,
			})
		}
		origin = orig
	} else {
		orig, valid, err := h.data_service.DataOriginById(origin_id)
		if err != nil {
			c.Logger().With(
				"error", err,
				"origin", data.Origin,
			).Error("could not get data origin")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not get data origin",
				Payload:   nil,
			})
		}
		if !valid {
			c.Logger().With(
				"error", err,
				"origin", data.Origin,
			).Error("data origin not found")
			return c.JSON(http.StatusBadRequest, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_ENTITY_NOT_FOUND,
				Message:   "Data origin not found",
				Payload:   nil,
			})
		}
		origin = orig
	}

	if !origin.Active {
		c.Logger().With("data origin", data.Origin).Info("data origin not active")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_ITEM,
			Message:   "Data origin is inactive",
			Payload:   nil,
		})
	}

	switch data.Storage {
	case service.DataStorageFiles:
		return h.dataCreateFilesStorage(c, user, origin.Id, data)
	case service.DataStorageTable:
		return h.dataCreateTableStorage(c, user, origin.Id, data)
	default:
		c.Logger().With("data", data).Info("invalid data storage")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_ITEM,
			Message:   "Invalid data storage",
			Payload:   nil,
		})
	}
}

func (h *ApiClientHandler) dataCreateFilesStorage(
	c *echo.Context,
	user lib.UserId,
	origin lib.DataOriginId,
	data dataCreate,
) error {
	panic("TODO: dataCreateExternal")
}

func (h *ApiClientHandler) dataCreateTableStorage(
	c *echo.Context,
	user lib.UserId,
	origin lib.DataOriginId,
	data dataCreate,
) error {
	creator := service.DataCreatorUser{
		Id:         user,
		OriginType: service.UserOriginDirect,
		Origin:     origin,
	}

	properties := make([]service.Property, len(data.Properties))
	for idx, prop := range data.Properties {
		properties[idx] = service.Property{
			Key:   prop.Key,
			Type:  prop.Type,
			Value: prop.Value,
		}
	}

	notes := make([]service.DataNoteCreate, len(data.Notes))
	for idx, note := range data.Notes {
		notes[idx] = service.DataNoteCreate{
			Timestamp:  note.Timestamp,
			Visibility: service.VisibilityPrivate,
			Content:    note.Content,
		}
	}

	values := make(map[string]any, len(data.Fields))
	for _, field := range data.Fields {
		values[field.Label] = field.Values
	}

	create := service.DataCreate{
		Type:       data.Type,
		Creator:    creator,
		Timestamp:  data.Timestamp,
		Visibility: data.Visibility,
		Properties: properties,
		Notes:      notes,
		Values: service.DataCreateValues{
			Storage: service.DataStorageTable,
			Values:  values,
		},
	}
	ids, err := h.data_service.DataCreate([]service.DataCreate{create}, user)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user,
		).Error("could not create data")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not create data",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusCreated, ResourceCreatedMultiple[lib.DataId]{Ids: ids})
}

type ApiProject struct {
	Id          lib.ProjectId `json:"id"`
	Creator     lib.UserId    `json:"creator"`
	Label       string        `json:"label"`
	Description string        `json:"description"`
}

type ApiUserProjects struct {
	Projects []ApiProject `json:"projects"`
	Users    []ApiUser    `json:"users"`
}

func (h *ApiClientHandler) UserProjects(c *echo.Context) error {
	user := userId(c)
	projects, err := h.project_service.UserProjects(user)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user,
		).Error("could not create data")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get user projects",
			Payload:   nil,
		})
	}

	resources_projects := make([]ApiProject, 0)
	ids_user := make([]lib.UserId, 0)
	for _, project := range projects {
		if userHasProjectPermission(service.ProjectPermissionDataCreate, project.Permissions) {
			resources_projects = append(resources_projects, ApiProject{
				Id:          project.Project.Id,
				Creator:     project.Project.Creator,
				Label:       project.Project.Label,
				Description: project.Project.Description,
			})
		}

		if !slices.Contains(ids_user, project.Project.Creator) {
			ids_user = append(ids_user, project.Project.Creator)
		}
	}

	users, err := h.user_service.UsersById(ids_user)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user,
		).Error("could not get users")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get user projects",
			Payload:   nil,
		})
	}
	resources_users := make([]ApiUser, len(users))
	for idx, user := range users {
		resources_users[idx] = ApiUser{
			Id:    user.Id,
			Email: user.Email,
			Name:  user.Name,
		}
	}

	resources := ApiUserProjects{
		Projects: resources_projects,
		Users:    resources_users,
	}

	return c.JSON(http.StatusOK, resources)
}

func userHasProjectPermission(needle service.ProjectPermission, haystack []service.ProjectPermission) bool {
	return slices.Contains(haystack, needle) || slices.Contains(haystack, service.ProjectPermissionOwner)
}
