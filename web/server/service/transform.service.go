package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"mime/multipart"
	"path/filepath"
	"slices"
	"syredb/database"
	"syredb/lib"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
	Id          lib.DataTypeTransformId `db:"_id"`
	Revision    lib.RevisionId          `db:"_revision"`
	Creator     lib.UserId              `db:"_creator"`
	Path        string                  `db:"_path"`
	Filename    string                  `db:"_filename"`
	Cmd         string                  `db:"_cmd"`
	Args        []string                `db:"_args"`
	Description *string                 `db:"description"`
}

type DataTypeTransformRx struct {
	Id          lib.DataTypeTransformId `db:"_id"`
	Creator     lib.UserId              `db:"_creator"`
	Source      lib.DataTypeId          `db:"_source"`
	Destination lib.DataTypeId          `db:"_destination"`
	Active      bool                    `db:"active"`
	Label       string                  `db:"label"`
	Description *string                 `db:"description"`
}

type DataTypeTransform struct {
	Id          lib.DataTypeTransformId
	Creator     lib.UserId
	Source      lib.DataTypeId
	Destination lib.DataTypeId
	Active      bool
	Label       string
	Description string
	Cmd         DataTypeTransformCmdRx
}

func (s *TransformService) DataTypeTransformsAll() ([]DataTypeTransform, error) {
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

	cmd_query :=
		`SELECT DISTINCT ON (_id) 
		_id, _revision, _creator, _path, _filename, _cmd, _args, description 
		FROM data_type_transform_cmd_
		ORDER BY _id, _revision DESC`
	rows, _ = s.db.Conn.Query(s.ctx, cmd_query)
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
		transforms[idx].Active = transform_rxs[idx].Active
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

func (s *TransformService) DataTypeTransformRx(transform lib.DataTypeTransformId) (DataTypeTransformRx, error) {
	query :=
		`SELECT _id, _creator, _source, _destination, active, label, description
		FROM data_type_transform_ WHERE _id=$1`
	row, _ := s.db.Conn.Query(s.ctx, query, transform)
	rx, err := pgx.CollectExactlyOneRow(row, pgx.RowToStructByName[DataTypeTransformRx])
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get data type transform")
		return DataTypeTransformRx{}, err
	}

	return rx, nil
}

func (s *TransformService) DataTypeTransformRxs(transforms []lib.DataTypeTransformId) ([]DataTypeTransformRx, error) {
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

type DataTypeTransformCmdId struct {
	Id       lib.DataTypeTransformId
	Revision lib.RevisionId
}

func (s *TransformService) DataTypeTransformCmdRxs(ids []DataTypeTransformCmdId) ([]DataTypeTransformCmdRx, error) {
	cmd_ids := make([]lib.DataTypeTransformId, len(ids))
	revisions := make([]lib.RevisionId, len(ids))
	for idx, id := range ids {
		cmd_ids[idx] = id.Id
		revisions[idx] = id.Revision
	}
	cmd_query :=
		`SELECT _id, _revision, _creator, _path, _filename, _cmd, _args, description 
		FROM data_type_transform_cmd_
		WHERE (_id, _revision) IN (
			SELECT r.id, r.revision
			FROM unnest($1::uuid[], $2::bigint[]) AS r(id, revision)
		)`
	rows, _ := s.db.Conn.Query(s.ctx, cmd_query, cmd_ids, revisions)
	cmds, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeTransformCmdRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"commands", ids,
		).Error("could not get data type transforms commands")
		return nil, err
	}

	return cmds, nil
}

type DataTypeTransformCreate struct {
	Creator     lib.UserId
	Source      lib.DataTypeId
	Destination lib.DataTypeId
	Label       string
	Description string
	Cmd         string
	Args        []string
	Script      *multipart.FileHeader
}

func (s *TransformService) DataTypeTransformCreate(transform DataTypeTransformCreate) (lib.DataTypeTransformId, error) {
	transform_path, err := s.app_service.AppDataDir(AppDataDirTransform)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get app data path")
		return lib.DataTypeTransformId{}, err
	}

	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not begin transaction")
		return lib.DataTypeTransformId{}, err
	}
	defer tx.Rollback(s.ctx)

	var transform_id lib.DataTypeTransformId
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
		return lib.DataTypeTransformId{}, err
	}

	filename := fmt.Sprintf("%s.%s", rand.Text(), transform.Script.Filename)
	script_path := filepath.Join(transform_path, filename)

	cmd_query :=
		`INSERT INTO data_type_transform_cmd_ (_id, _creator, _path, _filename, _cmd, _args)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err = tx.Exec(
		s.ctx,
		cmd_query,
		transform_id,
		transform.Creator,
		script_path,
		transform.Script.Filename,
		transform.Cmd,
		transform.Args,
	)
	if err != nil {
		s.logger.With(
			"error", err,
			"transform", transform,
		).Error("could not create transform command")
		return lib.DataTypeTransformId{}, err
	}

	err = SaveFormFile(transform.Script, script_path)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not create transform script")
		return lib.DataTypeTransformId{}, err
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not commit transaction")
		return lib.DataTypeTransformId{}, err
	}
	return transform_id, nil
}

func (s *TransformService) DataTypeTransformCmdAllRevisions(id lib.DataTypeTransformId) ([]DataTypeTransformCmdRx, error) {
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

func (s *TransformService) DataTypeTransformCmdCurrent(transform lib.DataTypeTransformId) (DataTypeTransformCmdRx, error) {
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

type DataTypeTransformUpdate struct {
	Id          lib.DataTypeTransformId
	Active      bool
	Label       string
	Description *string
}

func (s *TransformService) DataTypeTransformUpdate(
	tx pgx.Tx,
	update DataTypeTransformUpdate,
) error {
	query :=
		`UPDATE data_type_transform_ SET active=$2, label=$3, description=$4
		WHERE _id=$1`
	_, err := tx.Exec(s.ctx, query, update.Id, update.Active, update.Label, update.Description)
	if err != nil {
		s.logger.With(
			"error", err,
			"update", update,
		).Error("could not update data type transform")
		return err
	}

	return nil
}

type DataTypeTransformCmdUpdate struct {
	Id          lib.DataTypeTransformId
	Creator     lib.UserId
	Cmd         string
	Args        []string
	File        *multipart.FileHeader
	Description *string
}

// Returns the revision id.
func (s *TransformService) DataTypeTransformCmdUpdate(
	tx pgx.Tx,
	update DataTypeTransformCmdUpdate,
) (int, error) {

	rx, err := s.DataTypeTransformCmdCurrent(update.Id)
	if err != nil {
		return -1, err
	}
	revision := lib.NextRevision(rx.Revision)

	transform_path, err := s.app_service.AppDataDir(AppDataDirTransform)
	if err != nil {
		return -1, err
	}

	var filename string
	var path string
	if update.File == nil {
		filename = rx.Filename
		path = rx.Path
	} else {
		filename = fmt.Sprintf("%s.%s", rand.Text(), update.File.Filename)
		path = filepath.Join(transform_path, filename)
	}

	query :=
		`INSERT INTO data_type_transform_cmd_ 
		(_id, _creator, _cmd, _args, description, _revision, _path, _filename)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err = tx.Exec(
		s.ctx,
		query,
		update.Id,
		update.Creator,
		update.Cmd,
		update.Args,
		update.Description,
		revision,
		path,
		filename,
	)
	if err != nil {
		s.logger.With(
			"error", err,
			"update", update,
		).Error("could not update transform command")
		return 0, err
	}

	if update.File != nil {

		err = SaveFormFile(update.File, path)
		if err != nil {
			s.logger.With(
				"error", err,
			).Error("could not save transform script")
			return -1, err
		}
	}

	return int(revision), nil
}

// Lock a data type transform record by id.
// Used before an update.
// Return value of (true, true, nil) indicates the lock was successfully acquired.
// Return value of (false, true, nil) indicates the lock was already held.
// Return value of (*, false, nil) indicates the record does not exist.
// Return value of (*, *, err) indicates an error occured while acquiring the lock.
func (s *TransformService) DataTypeTransformLock(tx pgx.Tx, id lib.DataTypeTransformId) (bool, bool, error) {
	var _id lib.DataTypeTransformId
	query :=
		`SELECT _id FROM data_type_transform_
		WHERE _id=$1 FOR UPDATE NOWAIT`
	err := tx.QueryRow(s.ctx, query, id).Scan(&_id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, false, nil
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == PgErrLockNotAvailable {
			return false, true, nil
		}

		s.logger.With("error", err).Error("could not lock record")
		return false, false, err
	}

	return true, true, nil
}

// Lock a data type transform command record by id.
// Used before an update.
// Return value of (true, true, nil) indicates the lock was successfully acquired.
// Return value of (false, true, nil) indicates the lock was already held.
// Return value of (*, false, nil) indicates the record does not exist.
// Return value of (*, *, err) indicates an error occured while acquiring the lock.
func (s *TransformService) DataTypeTransformCmdLock(tx pgx.Tx, id lib.DataTypeTransformId) (bool, bool, error) {
	var _id lib.DataTypeTransformId
	query :=
		`SELECT _id FROM data_type_transform_cmd_
		WHERE _id=$1 FOR UPDATE NOWAIT`
	err := tx.QueryRow(s.ctx, query, id).Scan(&_id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, false, nil
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == PgErrLockNotAvailable {
			return false, true, nil
		}

		s.logger.With("error", err).Error("could not lock record")
		return false, false, err
	}

	return true, true, nil
}
