package handler

import (
	"fmt"
	"net/http"
	"syredb/database"
	"syredb/query"
	"syredb/service"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type QueryHandler struct {
	db            *database.DBConnection
	query_service *service.QueryService
	data_service  *service.DataService
}

func NewQueryHandler(
	db *database.DBConnection,
	query_service *service.QueryService,

) *QueryHandler {
	return &QueryHandler{
		db:            db,
		query_service: query_service,
	}
}

// Query project data. Returns ids of matching data.
func (h *QueryHandler) ProjectDataFilter(c *echo.Context) error {
	type dataQuery struct {
		Query   string
		Project uuid.UUID
	}

	user_id := userId(c)

	var req dataQuery
	err := c.Bind(&req)
	if err != nil {
		c.Logger().With(
			"user", user_id,
		).Error("could not bind data search query")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}

	exprs, err := query.Parse(req.Query)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"query", req.Query,
		).Error("could not parse serach query")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_ITEM,
			Message:   "Invalid query",
			Payload:   fmt.Sprintf("{details: %v}", err),
		})
	}

	var data uuid.UUIDs
	if req.Project == uuid.Nil {
		data, err = h.query_service.QueryData(user_id, exprs)
		if err != nil {
			c.Logger().With(
				"error", err,
				"user", user_id,
				"query", req.Query,
			).Error("could not query data")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not query data",
				Payload:   nil,
			})
		}
	} else {
		data, err = h.query_service.QueryProjectData(user_id, req.Project, exprs)
		if err != nil {
			c.Logger().With(
				"error", err,
				"user", user_id,
				"project", req.Project,
				"query", req.Query,
			).Error("could not query project data")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not query data",
				Payload:   nil,
			})
		}
	}

	return c.JSON(http.StatusOK, data)
}

func (h *QueryHandler) DataQuery(c *echo.Context) error {
	type dataQuery struct {
		Query string
	}

	const err_msg = "Could not query data"
	user_id := userId(c)

	var req dataQuery
	err := c.Bind(&req)
	if err != nil {
		c.Logger().With(
			"user", user_id,
		).Error("could not bind data search query")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}

	exprs, err := query.Parse(req.Query)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"query", req.Query,
		).Error("could not parse serach query")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_ITEM,
			Message:   "Invalid query",
			Payload:   fmt.Sprintf("{details: %v}", err),
		})
	}

	data, err := h.query_service.QueryData(user_id, exprs)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"query", req.Query,
		).Error("could not query data")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, data)
}
