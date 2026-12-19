package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"mime/multipart"
	"path/filepath"
	"slices"
	"syredb/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type TransformService struct {
	ctx         context.Context
	logger      *slog.Logger
	db          *database.DBConnection
	app_service *AppService
}

func NewTransformService(
	ctx context.Context,
	logger *slog.Logger,
	db *database.DBConnection,
	app_service *AppService,
) *TransformService {
	return &TransformService{
		ctx:         ctx,
		logger:      logger,
		db:          db,
		app_service: app_service,
	}
}

type DataTypeTransformCmdRx struct {
	Id          uuid.UUID `db:"_id"`
	Revision    int       `db:"_revision"`
	Creator     uuid.UUID `db:"_creator"`
	Path        string    `db:"_path"`
	Filename    string    `db:"_filename"`
	Cmd         string    `db:"_cmd"`
	Args        []string  `db:"_args"`
	Description *string   `db:"description"`
}

type DataTypeTransformRx struct {
	Id          uuid.UUID `db:"_id"`
	Creator     uuid.UUID `db:"_creator"`
	Source      uuid.UUID `db:"_source"`
	Destination uuid.UUID `db:"_destination"`
	Active      bool      `db:"active"`
	Label       string    `db:"label"`
	Description *string   `db:"description"`
}

type DataTypeTransform struct {
	Id          uuid.UUID
	Creator     uuid.UUID
	Source      uuid.UUID
	Destination uuid.UUID
	Active      bool
	Label       string
	Description string
	Cmd         DataTypeTransformCmdRx
}

func (s *TransformService) DataTypeTransformsGetAll() ([]DataTypeTransform, error) {
	transform_query :=
		`SELECT _id, _creator, _source, _destination, active, label, description
		FROM data_type_transform_`
	rows, _ := s.db.Conn.Query(s.ctx, transform_query)
	transform_rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeTransformRx])
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get data type transforms")
		return nil, err
	}

	transform_ids := make(uuid.UUIDs, len(transform_rxs))
	for idx, transform := range transform_rxs {
		transform_ids[idx] = transform.Id
	}
	cmd_query :=
		`SELECT DISTINCT ON (_id) 
		_id, _revision, _creator, _path, _filename, _cmd, _args, description 
		FROM data_type_transform_cmd_
		WHERE _id=ANY($1)
		ORDER BY _id, _revision DESC`
	rows, _ = s.db.Conn.Query(s.ctx, cmd_query, transform_ids)
	cmd_rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeTransformCmdRx])
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get data type transform commands")
		return nil, err
	}

	transforms := make([]DataTypeTransform, len(transform_rxs))
	for idx := range transforms {
		var description string
		if transform_rxs[idx].Description == nil {
			description = ""
		} else {
			description = *transform_rxs[idx].Description
		}

		transforms[idx].Id = transform_rxs[idx].Id
		transforms[idx].Creator = transform_rxs[idx].Creator
		transforms[idx].Source = transform_rxs[idx].Source
		transforms[idx].Destination = transform_rxs[idx].Destination
		transforms[idx].Label = transform_rxs[idx].Label
		transforms[idx].Description = description

		cmd_idx := slices.IndexFunc(cmd_rxs, func(cmd DataTypeTransformCmdRx) bool {
			return cmd.Id == transform_rxs[idx].Id
		})
		if cmd_idx < 0 {
			panic("invalid data type transform command")
		}

		transforms[idx].Cmd = cmd_rxs[cmd_idx]
	}

	return transforms, nil
}

func (s *TransformService) DataTypeTransformRxGet(transform uuid.UUID) (DataTypeTransformRx, error) {
	transform_query :=
		`SELECT _id, _creator, _source, _destination, active, label, description
		FROM data_type_transform_ WHERE _id=$1`
	rows, _ := s.db.Conn.Query(s.ctx, transform_query, transform)
	rx, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DataTypeTransformRx])
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get data type transforms")
		return DataTypeTransformRx{}, err
	}

	return rx, nil
}

func (s *TransformService) DataTypeTransformRxByIds(transforms uuid.UUIDs) ([]DataTypeTransformRx, error) {
	transform_query :=
		`SELECT _id, _creator, _source, _destination, active, label, description
		FROM data_type_transform_ WHERE _id=ANY($1)`
	rows, _ := s.db.Conn.Query(s.ctx, transform_query, transforms)
	transform_rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeTransformRx])
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get data type transforms")
		return nil, err
	}

	return transform_rxs, nil
}

type DataTypeTransformCreate struct {
	Creator     uuid.UUID
	Source      uuid.UUID
	Destination uuid.UUID
	Label       string
	Description string
	Cmd         string
	Args        []string
	Script      *multipart.FileHeader
}

func (s *TransformService) DataTypeTransformCreate(transform DataTypeTransformCreate) (uuid.UUID, error) {
	transform_path, err := s.app_service.AppDataDir(AppDataDirTransform)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get app data path")
		return uuid.Nil, err
	}

	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not begin transaction")
		return uuid.Nil, err
	}
	defer tx.Rollback(s.ctx)

	var transform_id uuid.UUID
	transform_query :=
		`INSERT INTO data_type_transform_ 
		(_creator, _source, _destination, label, description) 
		VALUES ($1, $2, $3, $4, $5) RETURNING _id`
	err = tx.QueryRow(
		s.ctx,
		transform_query,
		transform.Creator,
		transform.Source,
		transform.Destination,
		transform.Label,
		transform.Description,
	).Scan(&transform_id)
	if err != nil {
		s.logger.With(
			"error", err,
			"transform", transform,
		).Error("could not create transform")
		return uuid.Nil, err
	}

	filename := fmt.Sprintf("%s.%s", rand.Text(), transform.Script.Filename)
	script_path := filepath.Join(transform_path, filename)

	var revision int
	cmd_query :=
		`INSERT INTO data_type_transform_cmd_ (_id, _creator, _path, _filename, _cmd, _args)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING _revision`
	err = tx.QueryRow(
		s.ctx,
		cmd_query,
		transform_id,
		transform.Creator,
		script_path,
		transform.Script.Filename,
		transform.Cmd,
		transform.Args,
	).Scan(&revision)
	if err != nil {
		s.logger.With(
			"error", err,
			"transform", transform,
		).Error("could not create transform command")
		return uuid.Nil, err
	}

	err = SaveFormFile(transform.Script, script_path)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not create transform script")
		return uuid.Nil, err
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not commit transaction")
		return uuid.Nil, err
	}
	return transform_id, nil
}

func (s *TransformService) DataTypeTransformCmdAllRevisions(id uuid.UUID) ([]DataTypeTransformCmdRx, error) {
	query :=
		`SELECT _id, _revision, _creator, _path, _filename, _cmd, _args, description
		FROM data_type_transform_cmd_ WHERE _id=$1
		ORDER BY _revision DESC`
	rows, _ := s.db.Conn.Query(s.ctx, query, id)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeTransformCmdRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"id", id,
		).Error("could not get data type transforms cmds")
		return nil, err
	}

	return rxs, nil
}

func (s *TransformService) DataTypeTransformCmdCurrent(transform uuid.UUID) (DataTypeTransformCmdRx, error) {
	query :=
		`SELECT _id, _revision, _creator, _path, _filename, _cmd, _args, description
		FROM data_type_transform_cmd_ WHERE _id=$1
		ORDER BY _revision DESC LIMIT 1`
	var rx DataTypeTransformCmdRx
	err := s.db.Conn.QueryRow(s.ctx, query, transform).Scan(
		&rx.Id,
		&rx.Revision,
		&rx.Creator,
		&rx.Path,
		&rx.Filename,
		&rx.Cmd,
		&rx.Args,
		&rx.Description,
	)
	if err != nil {
		s.logger.With(
			"error", err,
			"transform", transform,
		).Error("could not get data type transform script path")
		return DataTypeTransformCmdRx{}, err
	}

	return rx, nil
}
