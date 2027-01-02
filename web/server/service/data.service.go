package service

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syredb/database"
	"syredb/lib"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DataPermission string

const (
	DataPermissionOwner            DataPermission = "owner"
	DataPermissionRead             DataPermission = "read"
	DataPermissionReadValues       DataPermission = "read_values"
	DataPermissionModify           DataPermission = "modify"
	DataPermissionNoteCreate       DataPermission = "note_create"
	DataPermissionPropertiesModify DataPermission = "properties_modify"
)

type ValueType string

const (
	ValueTypeString    ValueType = "string"
	ValueTypeInt       ValueType = "int"
	ValueTypeUint      ValueType = "uint"
	ValueTypeFloat     ValueType = "float"
	ValueTypeBoolean   ValueType = "boolean"
	ValueTypeTimestamp ValueType = "timestamp"
)

type SaveDataHierarchy string

const (
	SaveDataHierarchyFlat             SaveDataHierarchy = "flat"
	SaveDataHierarchyDataSchema       SaveDataHierarchy = "data_schema"
	SaveDataHierarchySample           SaveDataHierarchy = "sample"
	SaveDataHierarchySampleDataSchema SaveDataHierarchy = "sample-data_scmeha"
	SaveDataHierarchyDataSchemaSample SaveDataHierarchy = "data_schema-sample"
)

type OrderByDataColumn string

const (
	OrderByDataColumnTimestamp  = "timestamp"
	OrderByDataColumnDataType   = "data_type"
	OrderByDataColumnCreator    = "creator"
	OrderByDataColumnVisibility = "visibility"
)

func orderByDataColumnToField(col OrderByDataColumn) string {
	switch col {
	case OrderByDataColumnTimestamp:
		return "timestamp"
	case OrderByDataColumnDataType:
		return "_type"
	case OrderByDataColumnCreator:
		panic("TODO: data in other table")
	case OrderByDataColumnVisibility:
		return "visibility"
	default:
		panic("invalid column key")
	}
}

// TODO: Rename `DataIdRevision`
// Primary key for entities with both an id and a revision.
type IdRevision struct {
	Id       lib.DataId     `db:"_id"`
	Revision lib.RevisionId `db:"_revision"`
}

type DataRx struct {
	Id          lib.DataId      `db:"_id"`
	Revision    lib.RevisionId  `db:"_revision"`
	Type        lib.DataTypeId  `db:"_type"`
	CreatorType DataCreatorType `db:"_creator_type"`
	Timestamp   time.Time       `db:"timestamp"`
	Visibility  Visibility      `db:"visibility"`
}

type DataWithOrigin struct {
	Data   DataRx
	Origin lib.DataOriginId
}

// NB: Creator can be id of either a user or data type transform
type DataWithCreatorAndOrigin struct {
	Data    DataRx
	Creator uuid.UUID
	Origin  lib.DataOriginId
}

func ParseSaveDataHierarchy(value string) (SaveDataHierarchy, error) {
	switch value {
	case "flat":
		return SaveDataHierarchyFlat, nil
	case "data_schema":
		return SaveDataHierarchyDataSchema, nil
	case "sample":
		return SaveDataHierarchySample, nil
	case "sample-data_scmeha":
		return SaveDataHierarchySampleDataSchema, nil
	case "data_schema-sample":
		return SaveDataHierarchyDataSchemaSample, nil
	default:
		return "", errors.New("invalid value")
	}
}

type PropertyQuantityValue struct {
	Magnitude float64
	Unit      string
}

type DataService struct {
	ctx               context.Context
	logger            *slog.Logger
	db                *database.DBConnection
	app_ctx           *AppContext
	app_service       *AppService
	user_service      *UserService
	transform_service *TransformService
}

func NewDataService(
	ctx context.Context,
	logger *slog.Logger,
	db *database.DBConnection,
	app_ctx *AppContext,
	app_service *AppService,
	user_service *UserService,
	data_type_transform_service *TransformService,
) *DataService {
	return &DataService{
		ctx:               ctx,
		logger:            logger,
		db:                db,
		app_ctx:           app_ctx,
		app_service:       app_service,
		user_service:      user_service,
		transform_service: data_type_transform_service,
	}
}

type DataStorage string

const (
	DataStorageTable DataStorage = "table"
	DataStorageFiles DataStorage = "files"
)

type DataSourceCardinality string

const (
	DataSourceCardinalitySingle   DataSourceCardinality = "single"
	DataSourceCardinalityMultiple DataSourceCardinality = "multiple"
)

type DataTypeTableStorageRx struct {
	DataType lib.DataTypeId   `db:"_data_type"`
	Schema   lib.DataSchemaId `db:"_schema"`
}

type DataTypeFilesSourceRx struct {
	Id          lib.DataTypeSourceId  `db:"_id"`
	DataType    lib.DataTypeId        `db:"_data_type"`
	Label       string                `db:"_label"`
	Required    bool                  `db:"_required"`
	Cardinality DataSourceCardinality `db:"_cardinality"`
	Description string                `db:"description"`
	MediaTypes  []string              `db:"media_types"`
}

type DataTypeRx struct {
	Id          lib.DataTypeId `db:"_id"`
	Creator     lib.UserId     `db:"_creator"`
	Storage     DataStorage    `db:"_storage"`
	Label       string         `db:"label"`
	Description string         `db:"description"`
	Active      bool           `db:"active"`
}

type DataType interface {
	DataStorage() DataStorage
}

type DataTypeTable struct {
	Id          lib.DataTypeId
	Creator     lib.UserId
	Storage     DataStorage
	Label       string
	Description string
	Active      bool
	Schema      lib.DataSchemaId
}

func (t DataTypeTable) DataStorage() DataStorage {
	return DataStorageTable
}

type DataTypeFiles struct {
	Id          lib.DataTypeId
	Creator     lib.UserId
	Storage     DataStorage
	Label       string
	Description string
	Active      bool
	Sources     []DataTypeFilesSourceRx
}

type UserOriginType string

const (
	UserOriginWebClient UserOriginType = "web_client"
	UserOriginDirect    UserOriginType = "direct"
)

func UserOriginTypeFromId(id lib.DataOriginId, origin_web_client lib.DataOriginId) UserOriginType {
	if id == origin_web_client {
		return UserOriginWebClient
	} else {
		return UserOriginDirect
	}
}

func (t DataTypeFiles) DataStorage() DataStorage {
	return DataStorageFiles
}

type DataCreator interface {
	Type() DataCreatorType
}

type DataCreatorUser struct {
	Id         lib.UserId
	OriginType UserOriginType
	Origin     lib.DataOriginId
}

func (t DataCreatorUser) Type() DataCreatorType {
	return DataCreatorTypeUser
}

type DataCreatorUserJson struct {
	Type       DataCreatorType  `json:"_type"`
	Id         lib.UserId       `json:"id"`
	OriginType UserOriginType   `json:"originType"`
	Origin     lib.DataOriginId `json:"origin"`
}

func (c DataCreatorUser) MarshalJSON() ([]byte, error) {
	r := DataCreatorUserJson{
		Type:       c.Type(),
		Id:         c.Id,
		OriginType: c.OriginType,
		Origin:     c.Origin,
	}

	return json.Marshal(r)
}

func (c *DataCreatorUser) UnmarshalJSON(data []byte) error {
	var r DataCreatorUserJson
	err := json.Unmarshal(data, &r)
	if err != nil {
		return err
	}
	if r.Type != c.Type() {
		return fmt.Errorf("invalid data creator type %q: expected %q", r.Type, c.Type())
	}

	*c = DataCreatorUser{
		Id:         r.Id,
		OriginType: r.OriginType,
		Origin:     r.Origin,
	}
	return nil
}

type DataCreatorTransform struct {
	Id       lib.DataTypeTransformId
	Revision lib.RevisionId
}

func (t DataCreatorTransform) Type() DataCreatorType {
	return DataCreatorTypeTransform
}

type DataCreatorTransformJson struct {
	Type     DataCreatorType         `json:"_type"`
	Id       lib.DataTypeTransformId `json:"id"`
	Revision lib.RevisionId          `json:"revision"`
}

func (c DataCreatorTransform) MarshalJSON() ([]byte, error) {
	r := DataCreatorTransformJson{
		Type:     c.Type(),
		Id:       c.Id,
		Revision: c.Revision,
	}

	return json.Marshal(r)
}

func (c *DataCreatorTransform) UnmarshalJSON(data []byte) error {
	var r DataCreatorTransformJson
	err := json.Unmarshal(data, &r)
	if err != nil {
		return err
	}
	if r.Type != c.Type() {
		return fmt.Errorf("invalid data creator type %q: expected %q", r.Type, c.Type())
	}

	*c = DataCreatorTransform{Id: r.Id, Revision: r.Revision}
	return nil
}

type DataCreatorUserRx struct {
	Data    lib.DataId       `db:"_data"`
	Creator lib.UserId       `db:"_creator"`
	Origin  lib.DataOriginId `db:"_origin"`
}

func (t DataCreatorUserRx) Type() DataCreatorType {
	return DataCreatorTypeUser
}

// Data user creator with data id
type DataCreatorUserWithId struct {
	Data       lib.DataId
	Creator    lib.UserId
	OriginType UserOriginType
	Origin     lib.DataOriginId
}

func (t DataCreatorUserWithId) Type() DataCreatorType {
	return DataCreatorTypeUser
}

type DataCreatorTransformRx struct {
	Data     lib.DataId              `db:"_data"`
	Creator  lib.DataTypeTransformId `db:"_creator"`
	Revision lib.RevisionId          `db:"_revision"`
}

func (t DataCreatorTransformRx) Type() DataCreatorType {
	return DataCreatorTypeTransform
}

func (s *DataService) UserHasDataPermission(
	user lib.UserId,
	data lib.DataId,
	permission DataPermission,
) (bool, error) {
	query :=
		`SELECT EXISTS(SELECT 1 
		FROM data_user_permission_ 
		WHERE _user=$1 AND _data=$2 AND _permission=ANY($3)
		)`

	var exists bool
	err := s.db.Conn.QueryRow(
		s.ctx,
		query,
		user,
		data,
		[]DataPermission{DataPermissionOwner, permission},
	).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}

func (s *DataService) DataTypesAll() ([]DataType, error) {
	data_type_query :=
		`SELECT _id, _creator, _storage, label, description, active
		FROM data_type_ ORDER BY label`
	rows, _ := s.db.Conn.Query(s.ctx, data_type_query)
	data_type_rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeRx])
	if err != nil {
		s.logger.With("error", err).Error("could not get data types")
		return nil, err
	}

	data_type_table := make([]DataTypeTable, 0, len(data_type_rxs))
	data_type_files := make([]DataTypeFiles, 0, len(data_type_rxs))
	for _, rx := range data_type_rxs {
		switch rx.Storage {
		case DataStorageTable:
			data := DataTypeTable{
				Id:          rx.Id,
				Creator:     rx.Creator,
				Storage:     rx.Storage,
				Label:       rx.Label,
				Description: rx.Description,
				Active:      rx.Active,
			}
			data_type_table = append(data_type_table, data)
		case DataStorageFiles:
			data := DataTypeFiles{
				Id:          rx.Id,
				Creator:     rx.Creator,
				Storage:     rx.Storage,
				Label:       rx.Label,
				Description: rx.Description,
				Active:      rx.Active,
			}
			data_type_files = append(data_type_files, data)
		}
	}

	table_ids := make([]lib.DataTypeId, len(data_type_table))
	for idx, rx := range data_type_table {
		table_ids[idx] = rx.Id
	}
	table_query :=
		`SELECT _data_type, _schema FROM data_type_schema_
		WHERE _data_type=ANY($1)`
	rows, _ = s.db.Conn.Query(s.ctx, table_query, table_ids)
	table_schemas, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeTableStorageRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data types", table_ids,
		).Error("could not get data type table storage")
		return nil, err
	}
	for _, rx := range table_schemas {
		idx := slices.IndexFunc(data_type_table, func(data DataTypeTable) bool {
			return data.Id == rx.DataType
		})
		if idx < 0 {
			panic("invalid data type table storage")
		}

		data_type_table[idx].Schema = rx.Schema
	}

	files_ids := make([]lib.DataTypeId, len(data_type_files))
	for idx, rx := range data_type_files {
		files_ids[idx] = rx.Id
	}
	files_query :=
		`SELECT _id, _data_type, _label, _required, _cardinality, description, media_types
		FROM data_type_source_ WHERE _data_type=ANY($1)`
	rows, _ = s.db.Conn.Query(s.ctx, files_query, files_ids)
	files_sources, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeFilesSourceRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data types", files_ids,
		).Error("could not get data type sources")
		return nil, err
	}
	for _, source := range files_sources {
		idx := slices.IndexFunc(data_type_files, func(data DataTypeFiles) bool {
			return data.Id == source.DataType
		})
		if idx < 0 {
			panic("invalid data type source")
		}

		data_type_files[idx].Sources = append(data_type_files[idx].Sources, source)
	}

	data_types := make([]DataType, 0, len(data_type_rxs))
	for _, data := range data_type_table {
		data_types = append(data_types, data)
	}
	for _, data := range data_type_files {
		data_types = append(data_types, data)
	}

	return data_types, nil
}

func (s *DataService) DataTypesById(ids []lib.DataTypeId) ([]DataType, error) {
	if len(ids) == 0 {
		return []DataType{}, nil
	}

	data_type_query :=
		`SELECT _id, _creator, _storage, label, description, active
		FROM data_type_ WHERE _id=ANY($1)`
	rows, _ := s.db.Conn.Query(s.ctx, data_type_query, ids)
	data_type_rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeRx])
	if err != nil {
		s.logger.With("error", err).Error("could not get data types")
		return nil, err
	}

	data_type_table := make([]DataTypeTable, 0, len(data_type_rxs))
	data_type_files := make([]DataTypeFiles, 0, len(data_type_rxs))
	for _, rx := range data_type_rxs {
		switch rx.Storage {
		case DataStorageTable:
			data := DataTypeTable{
				Id:          rx.Id,
				Creator:     rx.Creator,
				Storage:     rx.Storage,
				Label:       rx.Label,
				Description: rx.Description,
				Active:      rx.Active,
			}
			data_type_table = append(data_type_table, data)
		case DataStorageFiles:
			data := DataTypeFiles{
				Id:          rx.Id,
				Creator:     rx.Creator,
				Storage:     rx.Storage,
				Label:       rx.Label,
				Description: rx.Description,
				Active:      rx.Active,
			}
			data_type_files = append(data_type_files, data)
		}
	}

	table_ids := make([]lib.DataTypeId, len(data_type_table))
	for idx, rx := range data_type_table {
		table_ids[idx] = rx.Id
	}
	table_query :=
		`SELECT _data_type, _schema FROM data_type_schema_
		WHERE _data_type=ANY($1)`
	rows, _ = s.db.Conn.Query(s.ctx, table_query, table_ids)
	table_schemas, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeTableStorageRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data types", table_ids,
		).Error("could not get data type table storage")
		return nil, err
	}
	for _, rx := range table_schemas {
		idx := slices.IndexFunc(data_type_table, func(data DataTypeTable) bool {
			return data.Id == rx.DataType
		})
		if idx < 0 {
			panic("invalid data type table storage")
		}

		data_type_table[idx].Schema = rx.Schema
	}

	files_ids := make([]lib.DataTypeId, len(data_type_files))
	for idx, rx := range data_type_files {
		files_ids[idx] = rx.Id
	}
	files_query :=
		`SELECT _id, _data_type, _label, _required, _cardinality, description, media_types
		FROM data_type_source_ WHERE _data_type=ANY($1)`
	rows, _ = s.db.Conn.Query(s.ctx, files_query, files_ids)
	files_sources, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeFilesSourceRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data types", files_ids,
		).Error("could not get data type sources")
		return nil, err
	}
	for _, source := range files_sources {
		idx := slices.IndexFunc(data_type_files, func(data DataTypeFiles) bool {
			return data.Id == source.DataType
		})
		if idx < 0 {
			panic("invalid data type source")
		}

		data_type_files[idx].Sources = append(data_type_files[idx].Sources, source)
	}

	data_types := make([]DataType, 0, len(data_type_rxs))
	for _, data := range data_type_table {
		data_types = append(data_types, data)
	}
	for _, data := range data_type_files {
		data_types = append(data_types, data)
	}

	return data_types, nil
}

// Get a data type by its id.
// First return value is the data type, if valid.
// Second return value is whether the data type is valid. i.e. Was the data type found.
// Third return value is any error.
func (s *DataService) DataTypeById(id lib.DataTypeId) (DataType, bool, error) {
	q :=
		`SELECT _id, _creator, _storage, label, description, active
		FROM data_type_ WHERE _id=$1`
	rows, _ := s.db.Conn.Query(s.ctx, q, id)
	data_type, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DataTypeRx])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, nil
		} else {
			s.logger.With("error", err).Error("could not get data types")
			return nil, false, err
		}
	}

	return s.dataTypeRxInfo(data_type)
}

// Get a data type by its label.
// First return value is the data type, if valid.
// Second return value is if teh data type is valid. i.e. If it was found.
// Thrid return value is any error.
func (s *DataService) DataTypeByLabel(label string) (DataType, bool, error) {
	q :=
		`SELECT _id, _creator, _storage, label, description, active
		FROM data_type_ WHERE label=$1`
	rows, _ := s.db.Conn.Query(s.ctx, q, label)
	data_type, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DataTypeRx])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, nil
		} else {
			s.logger.With("error", err).Error("could not get data types")
			return nil, false, err
		}
	}

	return s.dataTypeRxInfo(data_type)
}

// Get info for a data type, both table and files.
// First return value is the data type, if valid.
// Second return value is if the data type is valid. i.e. If it was found.
// Third return value is any error.
func (s *DataService) dataTypeRxInfo(data_type DataTypeRx) (DataType, bool, error) {
	switch data_type.Storage {
	case DataStorageTable:
		data_type_table := DataTypeTable{
			Id:          data_type.Id,
			Creator:     data_type.Creator,
			Storage:     DataStorageTable,
			Label:       data_type.Label,
			Description: data_type.Description,
			Active:      data_type.Active,
		}
		table_query :=
			`SELECT _schema FROM data_type_schema_
			WHERE _data_type=$1`
		err := s.db.Conn.QueryRow(s.ctx, table_query, data_type.Id).Scan(&data_type_table.Schema)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, false, nil
			} else {
				s.logger.With(
					"error", err,
					"data type", data_type.Id,
				).Error("could not get data type table storage")
				return nil, false, err
			}
		}

		return data_type_table, true, nil

	case DataStorageFiles:
		data_type_files := DataTypeFiles{
			Id:          data_type.Id,
			Creator:     data_type.Creator,
			Storage:     DataStorageFiles,
			Label:       data_type.Label,
			Description: data_type.Description,
			Active:      data_type.Active,
		}
		files_query :=
			`SELECT _id, _data_type, _label, _required, _cardinality, description, media_types
			FROM data_type_source_ WHERE _data_type=$1`
		rows, _ := s.db.Conn.Query(s.ctx, files_query, data_type.Id)
		files_sources, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataTypeFilesSourceRx])
		if err != nil {
			s.logger.With(
				"error", err,
				"data type", data_type.Id,
			).Error("could not get data type sources")
			return nil, false, err
		}

		data_type_files.Sources = files_sources

		return data_type_files, true, nil

	default:
		panic("invalid data_type.Storage")
	}

}

type DataTypeResources struct {
	DataCount  int
	RecentData []DataWithCreatorAndOrigin
	Users      []User
	Transforms []DataTypeTransformRx
}

// Get a data type's resources.
// user_id is used to filter out data.
// If data_limit < 0, get all data.
//
// First return value is the data type, if valid.
// Second return value is whether the data type is valid. i.e. Was the data type found.
// Third return value is any error.
func (s *DataService) DataTypeResources(
	id lib.DataTypeId,
	user_id lib.UserId,
	data_limit int,
) (DataTypeResources, bool, error) {
	var type_exists bool
	validate_type_query := "SELECT EXISTS(SELECT 1 FROM data_type_ WHERE _id=$1)"
	err := s.db.Conn.QueryRow(s.ctx, validate_type_query, id).Scan(&type_exists)
	if errors.Is(err, pgx.ErrNoRows) {
		return DataTypeResources{}, false, nil
	}
	if err != nil {
		s.logger.With(
			"error", err,
			"id", id,
		).Error("could not validate data type")
		return DataTypeResources{}, false, err
	}

	var data_count int
	data_count_query := "SELECT COUNT(*) FROM data_ WHERE _type=$1"
	err = s.db.Conn.QueryRow(s.ctx, data_count_query, id).Scan(&data_count)
	if err != nil {
		s.logger.With(
			"error", err,
			"id", id,
		).Error("could not get data count")
		return DataTypeResources{}, false, err
	}

	recent_data_rx, err := s.dataTypeRecentData(id, user_id, data_limit)
	if err != nil {
		return DataTypeResources{}, false, err
	}

	created_by_user := []lib.DataId{}
	created_by_transform := []lib.DataId{}
	for _, datum := range recent_data_rx {
		switch datum.CreatorType {
		case DataCreatorTypeTransform:
			created_by_transform = append(created_by_transform, datum.Id)
		case DataCreatorTypeUser:
			created_by_user = append(created_by_user, datum.Id)
		default:
			panic(fmt.Sprintf("unexpected service.DataCreatorType: %#v", datum.CreatorType))
		}
	}

	query_users := "SELECT _data, _creator, _origin FROM data_creator_user_ WHERE _data=ANY($1)"
	rows, _ := s.db.Conn.Query(s.ctx, query_users, created_by_user)
	creator_users, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataCreatorUserRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", created_by_user,
		).Error("could not get user creators")
		return DataTypeResources{}, false, err
	}

	user_ids := make([]lib.UserId, len(creator_users))
	for idx, creator := range creator_users {
		user_ids[idx] = creator.Creator
	}
	users, err := s.user_service.UsersById(user_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"user ids", creator_users,
		).Error("could not get users")
		return DataTypeResources{}, false, err
	}

	query_transforms :=
		`SELECT _data, _creator, _revision FROM data_creator_transform_ 
		WHERE _data=ANY($1)`
	rows, _ = s.db.Conn.Query(s.ctx, query_transforms, created_by_transform)
	creator_transforms, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataCreatorTransformRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"transforms", created_by_transform,
		).Error("could not get transform creators")
		return DataTypeResources{}, false, err
	}

	transform_ids := make([]lib.DataTypeTransformId, len(creator_transforms))
	for idx, creator := range creator_transforms {
		transform_ids[idx] = creator.Creator
	}
	transforms, err := s.transform_service.DataTypeTransformRxs(transform_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"transforms", creator_transforms,
		).Error("could not get transforms")
		return DataTypeResources{}, false, err
	}

	recent_data := make([]DataWithCreatorAndOrigin, len(recent_data_rx))
	for idx, datum := range recent_data_rx {
		var creator uuid.UUID
		origin := lib.DataOriginId{}
		switch datum.CreatorType {
		case DataCreatorTypeTransform:
			idx_created_by := slices.IndexFunc(creator_transforms, func(rx DataCreatorTransformRx) bool {
				return rx.Data == datum.Id
			})
			creator = uuid.UUID(creator_transforms[idx_created_by].Creator)
		case DataCreatorTypeUser:
			idx_created_by := slices.IndexFunc(creator_users, func(rx DataCreatorUserRx) bool {
				return rx.Data == datum.Id
			})
			creator = uuid.UUID(creator_users[idx_created_by].Creator)
			origin = creator_users[idx_created_by].Origin
		default:
			panic(fmt.Sprintf("unexpected service.DataCreatorType: %#v", datum.CreatorType))
		}
		recent_data[idx] = DataWithCreatorAndOrigin{
			Data:    datum,
			Creator: creator,
			Origin:  origin,
		}
	}

	resources := DataTypeResources{
		DataCount:  data_count,
		RecentData: recent_data,
		Users:      users,
		Transforms: transforms,
	}
	return resources, true, nil
}

// Get a data type's resources.
// user_id is used to filter out data.
// If data_limit < 0, get all data.
func (s *DataService) dataTypeRecentData(
	id lib.DataTypeId,
	user_id lib.UserId,
	data_limit int,
) ([]DataRx, error) {
	query :=
		`SELECT d._id, d._revision, d._type, d._creator_type, d.timestamp, d.visibility
		FROM data_ AS d 
		JOIN data_user_permission_ AS p ON p._data=d._id 
		WHERE d._type=$1 AND (d.visibility=$2 OR p._user=$3)
		ORDER BY d._id DESC`
	args := []any{id, VisibilityPublic, user_id}
	if data_limit > -1 {
		query += " LIMIT $4"
		args = append(args, data_limit)
	}

	rows, _ := s.db.Conn.Query(s.ctx, query, args...)
	data, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data type", id,
			"user", user_id,
			"data limit", data_limit,
		).Error("could not get data type recent data")
		return nil, err
	}

	return data, nil
}

type DataTypeSourceCreate struct {
	Cardinality DataSourceCardinality
	Required    bool
	MediaTypes  []string
	Label       string
	Description *string
}

func (s *DataService) dataTypeSourcesCreate(
	tx pgx.Tx,
	data_type lib.DataTypeId,
	sources []DataTypeSourceCreate,
) ([]lib.DataTypeSourceId, error) {
	if len(sources) == 0 {
		return []lib.DataTypeSourceId{}, nil
	}

	var query strings.Builder
	query.WriteString(
		`INSERT INTO data_type_source_ 
		(_data_type, _label, _cardinality, _required, description, media_types)
		VALUES`,
	)

	const fieldsPerRecord = 5
	const recordOffset = 1
	args := make([]any, len(sources)*fieldsPerRecord+recordOffset)
	args[0] = data_type
	for idx, source := range sources {
		label_idx := idx*fieldsPerRecord + recordOffset
		cardinality_idx := label_idx + 1
		required_idx := cardinality_idx + 1
		description_idx := required_idx + 1
		media_types_idx := description_idx + 1

		args[label_idx] = source.Label
		args[cardinality_idx] = source.Cardinality
		args[required_idx] = source.Required
		args[media_types_idx] = source.MediaTypes
		if source.Description == nil {
			args[description_idx] = nil
		} else {
			args[description_idx] = *source.Description
		}

		if idx > 0 {
			query.WriteString(", ")
		}
		fmt.Fprintf(
			&query,
			"($1, $%d, $%d, $%d, $%d, $%d)",
			label_idx+1,
			cardinality_idx+1,
			required_idx+1,
			description_idx+1,
			media_types_idx+1,
		)
	}
	query.WriteString(" RETURNING _id")

	rows, _ := tx.Query(s.ctx, query.String(), args...)
	ids, err := pgx.CollectRows(rows, pgx.RowTo[lib.DataTypeSourceId])
	if err != nil {
		s.logger.With(
			"error", err,
			"data type", data_type,
			"sources", sources,
		).Error("could not create data type sources")
		return nil, err
	}

	return ids, nil
}

func (s *DataService) dataTypeCreate(
	tx pgx.Tx,
	creator lib.UserId,
	storage DataStorage,
	label string,
	description *string,
) (lib.DataTypeId, error) {
	var type_id lib.DataTypeId
	type_query :=
		`INSERT INTO data_type_ (_creator, _storage, label, description)
		VALUES ($1, $2, $3, $4) RETURNING _id`
	err := tx.QueryRow(
		s.ctx,
		type_query,
		creator,
		storage,
		label,
		description,
	).Scan(&type_id)
	if err != nil {
		s.logger.With(
			"error", err,
			"creator", creator,
			"storage", storage,
			"label", label,
			"description", description,
		).Error("could not create data type")
		return lib.DataTypeId{}, err
	}

	return type_id, nil
}

func (s *DataService) DataTypeCreateTable(
	creator lib.UserId,
	label string,
	description *string,
	data_schema lib.DataSchemaId,
) (lib.DataTypeId, error) {
	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not begin transaction")
		return lib.DataTypeId{}, err
	}
	defer tx.Rollback(s.ctx)

	type_id, err := s.dataTypeCreate(
		tx,
		creator,
		DataStorageTable,
		label,
		description,
	)
	if err != nil {
		return lib.DataTypeId{}, err
	}

	storage_query := "INSERT INTO data_type_schema_ (_data_type, _schema) VALUES ($1, $2)"
	_, err = tx.Exec(s.ctx, storage_query, type_id, data_schema)
	if err != nil {
		s.logger.With(
			"error", err,
			"data schema", data_schema,
		).Error("could not create data type storage")
		return lib.DataTypeId{}, err
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not commit transaction")
		return lib.DataTypeId{}, err
	}

	return type_id, nil
}

func (s *DataService) DataTypeCreateFiles(
	creator lib.UserId,
	label string,
	description *string,
	sources []DataTypeSourceCreate,
) (lib.DataTypeId, error) {
	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not begin transaction")
		return lib.DataTypeId{}, err
	}
	defer tx.Rollback(s.ctx)

	var id lib.DataTypeId
	query := fmt.Sprintf(
		`INSERT INTO data_type_ (_creator, _storage, label, description) 
		VALUES ($1, '%s', $2, $3) RETURNING _id`,
		DataStorageFiles,
	)
	err = tx.QueryRow(s.ctx, query, creator, label, description).Scan(&id)
	if err != nil {
		s.logger.With("error", err).Error("could not create data type")
		return lib.DataTypeId{}, err
	}

	_, err = s.dataTypeSourcesCreate(tx, id, sources)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not create data type sources")
		return lib.DataTypeId{}, err
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not commit transaction")
		return lib.DataTypeId{}, err
	}

	return id, nil
}

type DataTypeSourceUpdate struct {
	Id          lib.DataTypeSourceId
	Description string
	MediaTypes  []string
}

type DataTypeUpdate struct {
	Id          lib.DataTypeId
	Active      bool
	Label       string
	Description string
	Sources     []DataTypeSourceUpdate
}

func (s *DataService) DataTypeUpdate(update DataTypeUpdate) error {
	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not begin transaction")
		return err
	}
	defer tx.Rollback(s.ctx)

	query :=
		`UPDATE data_type_ SET active=$1, label=$2, description=$3 
		WHERE _id=$4`
	_, err = tx.Exec(s.ctx, query, update.Active, update.Label, update.Description, update.Id)
	if err != nil {
		s.logger.With(
			"error", err,
			"update", update,
		).Error("could not update data type")
		return err
	}

	for _, source := range update.Sources {
		err = s.DataTypeSourceUpdate(tx, source)
		if err != nil {
			s.logger.With(
				"error", err,
				"update", source,
			).Error("could not update data type source")
			return err
		}
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With(
			"error", err,
			"update", update,
		).Error("could not commit transaction")
		return err
	}

	return nil
}

func (s *DataService) DataTypeSourceUpdate(tx pgx.Tx, update DataTypeSourceUpdate) error {
	query :=
		`UPDATE data_type_source_ SET description=$1, media_types=$2 
		WHERE _id=$3`
	_, err := tx.Exec(s.ctx, query, update.Description, update.MediaTypes, update.Id)
	if err != nil {
		s.logger.With(
			"error", err,
			"update", update,
		).Error("could not update data type source")
		return err
	}

	return nil
}

type DataSchemaCardinality string

const (
	DataSchemaCardinalitySingle   DataSchemaCardinality = "single"
	DataSchemaCardinalityMultiple DataSchemaCardinality = "multiple"
)

type DataSchemaRx struct {
	Id          lib.DataSchemaId      `db:"_id"`
	Creator     lib.UserId            `db:"_creator"`
	Cardinality DataSchemaCardinality `db:"_cardinality"`
	Label       string                `db:"label"`
	Description string                `db:"description"`
}

type DataSchemaFieldRx struct {
	Id          lib.DataSchemaId `db:"_id"`
	Key         string           `db:"_key"`
	DType       ValueType        `db:"_dtype"`
	Required    bool             `db:"_required"`
	Nullable    bool             `db:"_nullable"`
	Label       string           `db:"label"`
	Index       uint             `db:"index"`
	Description string           `db:"description"`
}

type DataSchemaField struct {
	Key         string    `db:"_key"`
	DType       ValueType `db:"_dtype"`
	Required    bool      `db:"_required"`
	Nullable    bool      `db:"_nullable"`
	Label       string    `db:"label"`
	Index       uint      `db:"index"`
	Description string    `db:"description"`
}

type DataSchema struct {
	Id          lib.DataSchemaId
	Creator     lib.UserId
	Cardinality DataSchemaCardinality
	Label       string
	Description string
	Fields      []DataSchemaField
}

func (s *DataService) DataSchemasGetAll() ([]DataSchema, error) {
	schemas_query :=
		`SELECT _id, _creator, _cardinality, label, description
		FROM data_schema_ ORDER BY _id DESC`
	rows, err := s.db.Conn.Query(s.ctx, schemas_query)
	if err != nil {
		s.logger.With("error", err).Error("could not get data schemas")
		return nil, err
	}

	schemas_rx, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataSchemaRx])
	if err != nil {
		s.logger.With("error", err).Error("could not collect data schemas")
		return nil, err
	}

	fields_query :=
		`SELECT _id, _key, _dtype, _required, _nullable, label, index, description 
		FROM data_schema_field_`
	rows, err = s.db.Conn.Query(s.ctx, fields_query)
	if err != nil {
		s.logger.With("error", err).Error("could not get data schema fields")
		return nil, err
	}

	fields_rx, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataSchemaFieldRx])
	if err != nil {
		s.logger.With("error", err).Error("could not collect data schema fields")
		return nil, err
	}

	schemas := make([]DataSchema, len(schemas_rx))
	for idx, schema_rx := range schemas_rx {
		var fields []DataSchemaField
		for _, field := range fields_rx {
			if field.Id == schema_rx.Id {
				fields = append(fields, DataSchemaField{
					Label:       field.Label,
					DType:       field.DType,
					Index:       field.Index,
					Description: field.Description,
				})
			}
		}
		slices.SortFunc(fields, func(a DataSchemaField, b DataSchemaField) int {
			return int(a.Index) - int(b.Index)
		})

		schemas[idx] = DataSchema{
			Id:          schema_rx.Id,
			Creator:     schema_rx.Creator,
			Cardinality: schema_rx.Cardinality,
			Label:       schema_rx.Label,
			Description: schema_rx.Description,
			Fields:      fields,
		}
	}

	return schemas, nil
}

func (s *DataService) DataSchemasById(schema_ids []lib.DataSchemaId) ([]DataSchema, error) {
	if len(schema_ids) == 0 {
		return nil, nil
	}

	schemas_query :=
		`SELECT _id, _creator, _cardinality, label, description
		FROM data_schema_ WHERE _id=ANY($1) ORDER BY _id DESC`
	rows, err := s.db.Conn.Query(s.ctx, schemas_query, schema_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"data schemas", schema_ids,
		).Error("could not get data schemas")
		return nil, err
	}

	schemas_rx, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataSchemaRx])
	if err != nil {
		s.logger.With("error", err).Error("could not collect data schemas")
		return nil, err
	}

	fields_query :=
		`SELECT _id, _key, _dtype, _required, _nullable, label, index, description 
		FROM data_schema_field_ WHERE _id=ANY($1)`
	rows, err = s.db.Conn.Query(s.ctx, fields_query, schema_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"data schemas", schema_ids,
		).Error("could not get data schema fields")
		return nil, err
	}

	fields_rx, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataSchemaFieldRx])
	if err != nil {
		s.logger.With("error", err).Error("could not collect data schema fields")
		return nil, err
	}

	schemas := make([]DataSchema, len(schemas_rx))
	for idx, schema_rx := range schemas_rx {
		var fields []DataSchemaField
		for _, field := range fields_rx {
			if field.Id == schema_rx.Id {
				fields = append(fields, DataSchemaField{
					Label:       field.Label,
					DType:       field.DType,
					Index:       field.Index,
					Description: field.Description,
				})
			}
		}

		slices.SortFunc(fields, func(a DataSchemaField, b DataSchemaField) int {
			return int(a.Index) - int(b.Index)
		})
		schemas[idx] = DataSchema{
			Id:          schema_rx.Id,
			Creator:     schema_rx.Creator,
			Cardinality: schema_rx.Cardinality,
			Label:       schema_rx.Label,
			Description: schema_rx.Description,
			Fields:      fields,
		}
	}

	return schemas, nil
}

// Get a data schema by its id.
// First return value is the data schema, if valid.
// Second return value is if the schema is valid. i.e. It was found.
// Third return type is any error.
func (s *DataService) DataSchemaById(schema_id lib.DataSchemaId) (DataSchema, bool, error) {
	schemas_query :=
		`SELECT _id, _creator, _cardinality, label, description
		FROM data_schema_ WHERE _id=$1`
	rows, _ := s.db.Conn.Query(s.ctx, schemas_query, schema_id)
	schema_rx, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DataSchemaRx])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataSchema{}, false, nil
		} else {
			s.logger.With(
				"error", err,
				"schema", schema_id,
			).Error("could not get data schema")
			return DataSchema{}, false, err
		}
	}

	fields_query :=
		`SELECT _id, _key, _dtype, _required, _nullable, label, index, description 
		FROM data_schema_field_ WHERE _id=$1`
	rows, err = s.db.Conn.Query(s.ctx, fields_query, schema_id)
	if err != nil {
		s.logger.With(
			"error", err,
			"schema", schema_id,
		).Error("could not get data schema fields")
		return DataSchema{}, false, err
	}

	fields_rx, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataSchemaFieldRx])
	if err != nil {
		s.logger.With("error", err).Error("could not collect data schema fields")
		return DataSchema{}, false, err
	}

	var fields []DataSchemaField
	for _, field := range fields_rx {
		if field.Id == schema_rx.Id {
			fields = append(fields, DataSchemaField{
				Label:       field.Label,
				DType:       field.DType,
				Required:    field.Required,
				Nullable:    field.Nullable,
				Index:       field.Index,
				Description: field.Description,
			})
		}
	}

	schema := DataSchema{
		Id:          schema_rx.Id,
		Creator:     schema_rx.Creator,
		Cardinality: schema_rx.Cardinality,
		Label:       schema_rx.Label,
		Description: schema_rx.Description,
		Fields:      fields,
	}

	return schema, true, nil
}

type InvalidSampleDataColumnLabels struct {
	Labels []string
}

func (e *InvalidSampleDataColumnLabels) Error() string {
	return fmt.Sprintf(
		"INVALID_SAMPLE_DATA_COLUMN_LABELS [%s]",
		strings.Join(e.Labels, ","),
	)
}

func validateDataSchemaStorageTableColumnLabels(schema []DataSchemaField) error {
	err := &InvalidSampleDataColumnLabels{}
	for _, col := range schema {
		if !(isValidTableColumnLabel(col.Label)) {
			err.Labels = append(err.Labels, col.Label)
		}
	}

	if len(err.Labels) > 0 {
		return err
	} else {
		return nil

	}
}

func isValidTableColumnLabel(label string) bool {
	const pattern = `^\w[\w_]+$`
	match, err := regexp.MatchString(pattern, label)
	if err != nil {
		panic(err)
	}

	return match
}

type DataSchemaCreate struct {
	Cardinality DataSchemaCardinality
	Schema      []DataSchemaField
	Label       string
	Description string
}

func (s *DataService) DataSchemaCreate(
	user_id lib.UserId,
	data_schema DataSchemaCreate,
) (lib.DataSchemaId, error) {
	err := validateDataSchemaStorageTableColumnLabels(data_schema.Schema)
	if err != nil {
		s.logger.With("error", err).Error("invalid data schema column labels")
		return lib.DataSchemaId{}, err
	}

	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not begin transaction to create data schema")
		return lib.DataSchemaId{}, err
	}
	defer tx.Rollback(s.ctx)

	schema_id, err := s.dataSchemaCreate(tx, user_id, data_schema)
	if err != nil {
		return lib.DataSchemaId{}, err
	}

	err = s.dataSchemaCreateSchema(tx, schema_id, data_schema.Schema)
	if err != nil {
		return lib.DataSchemaId{}, err
	}

	err = s.dataSchemaStorageTableCreate(
		tx,
		schema_id,
		data_schema.Cardinality,
		data_schema.Schema,
	)
	if err != nil {
		return lib.DataSchemaId{}, err
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not commit transaction")
		return lib.DataSchemaId{}, err
	}

	return schema_id, nil
}

func (s *DataService) dataSchemaCreate(
	tx pgx.Tx,
	user_id lib.UserId,
	data_schema DataSchemaCreate,
) (lib.DataSchemaId, error) {
	create_schema_query :=
		`INSERT INTO data_schema_ (_creator, _cardinality, label, description) 
		VALUES ($1, $2, $3, $4) RETURNING _id`
	var schema_id lib.DataSchemaId
	err := tx.QueryRow(
		s.ctx,
		create_schema_query,
		user_id,
		data_schema.Cardinality,
		data_schema.Label,
		data_schema.Description,
	).Scan(&schema_id)

	if err != nil {
		s.logger.With("error", err).Error("could not create data schema")
		return lib.DataSchemaId{}, err
	}

	return schema_id, nil
}

func (s *DataService) dataSchemaCreateSchema(
	tx pgx.Tx,
	schema_id lib.DataSchemaId,
	schema []DataSchemaField,
) error {
	var query strings.Builder
	query.WriteString(
		`INSERT INTO data_schema_field_ 
		(_id, _key, _dtype, label, index, description) VALUES `,
	)

	const numFields = 5
	const argsOffset = 1
	args := make([]any, len(schema)*numFields+argsOffset)
	args[0] = schema_id
	for idx, field := range schema {
		if idx > 0 {
			query.WriteString(", ")
		}

		idx_key := idx*numFields + argsOffset
		idx_dtype := idx_key + 1
		idx_label := idx_dtype + 1
		idx_index := idx_label + 1
		idx_description := idx_index + 1
		fmt.Fprintf(
			&query,
			"($1, $%d, $%d, $%d, $%d, $%d)",
			idx_key+1,
			idx_dtype+1,
			idx_label+1,
			idx_index+1,
			idx_description+1,
		)

		description := new(string)
		if len(field.Description) > 0 {
			description = &field.Description
		}

		args[idx_key] = field.Key
		args[idx_dtype] = field.DType
		args[idx_label] = field.Label
		args[idx_index] = idx
		args[idx_description] = description
	}

	_, err := tx.Exec(s.ctx, query.String(), args...)
	if err != nil {
		s.logger.With(
			"error", err,
			"schema_id", schema_id,
			"schema", schema,
			"query", query.String(),
			"args", args,
		).Error("could not create data schema fields")
		return err
	}

	return nil
}

func dataStorageTableColumnsFromSchema(
	schema []DataSchemaField,
	cardinality DataSchemaCardinality,
) []string {
	table_cols := make([]string, len(schema))
	for idx, col := range schema {
		var dtype string
		switch col.DType {
		case ValueTypeBoolean:
			dtype = "BOOLEAN"
		case ValueTypeFloat:
			dtype = "DOUBLE PRECISION"
		case ValueTypeInt:
			dtype = "BIGINT"
		case ValueTypeUint:
			dtype = "BIGINT"
		case ValueTypeString:
			dtype = "TEXT"
		case ValueTypeTimestamp:
			dtype = "TIMESTAMP WITH TIME ZONE"
		default:
			panic(fmt.Sprintf("unexpected value type %s for column %s", col.DType, col.Label))
		}

		if cardinality == DataSchemaCardinalityMultiple {
			dtype += "[]"
		}

		var nullable string
		if col.Nullable {
			nullable = ""
		} else {
			nullable = "NOT NULL"
		}

		colName := (pgx.Identifier{col.Label}).Sanitize()
		table_cols[idx] = fmt.Sprintf(
			"%s %s %s",
			colName,
			dtype,
			nullable,
		)
	}

	return table_cols
}

func DataStorageTableNameFromSchemaId(schema_id lib.DataSchemaId) string {
	const tableNamePrefix = "data_schema"
	schema_name := strings.ReplaceAll(schema_id.String(), "-", "_")
	return fmt.Sprintf(
		"%s_%s_",
		tableNamePrefix,
		schema_name,
	)
}

func dataSchemaTableEqualColumnLengthConstraintQuery(
	table_name string,
	schema []DataSchemaField,
) string {
	constraints := make([]string, len(schema)-1)
	for idx, col := range schema[1:] {
		constraints[idx] = fmt.Sprintf(
			"array_length(%s, 1) = array_length(%s, 1)",
			schema[0].Label,
			col.Label,
		)
	}

	query :=
		fmt.Sprintf(
			"ALTER TABLE %s ADD CONSTRAINT equal_column_length_check CHECK (%s)",
			table_name,
			strings.Join(constraints, " AND "),
		)

	return query
}

func (s *DataService) dataSchemaStorageTableCreate(
	tx pgx.Tx,
	schema_id lib.DataSchemaId,
	cardinality DataSchemaCardinality,
	schema []DataSchemaField,
) error {
	const COL_LABEL_DATA_ID = "_data"

	for _, field := range schema {
		if field.Label == COL_LABEL_DATA_ID {
			return fmt.Errorf("invalid column label %s is reserved", COL_LABEL_DATA_ID)
		}
	}

	table_cols := dataStorageTableColumnsFromSchema(schema, cardinality)
	table_name := DataStorageTableNameFromSchemaId(schema_id)
	create_table_query := fmt.Sprintf(
		`CREATE TABLE %s (
			%s UUID REFERENCES data_(_id) PRIMARY KEY,
			%s
		)`,
		table_name,
		COL_LABEL_DATA_ID,
		strings.Join(table_cols, ", "),
	)

	_, err := tx.Exec(s.ctx, create_table_query)
	if err != nil {
		s.logger.With(
			"error", err,
			"schema", schema_id,
		).Error("could not create data table for schema")
		return err
	}

	if cardinality == DataSchemaCardinalityMultiple && len(schema) > 1 {
		table_constraint_query :=
			dataSchemaTableEqualColumnLengthConstraintQuery(
				table_name,
				schema,
			)

		_, err = tx.Exec(s.ctx, table_constraint_query)
		if err != nil {
			s.logger.With(
				"error", err,
				"schema", schema_id,
			).Error("could not create data table constraint for schema")
			return err
		}
	}

	return nil
}

type DataSchemaUpdate struct {
	Id          lib.DataSchemaId
	Label       string
	Description *string
}

func (s *DataService) DataSchemaUpdate(update DataSchemaUpdate) error {
	query := "UPDATE data_schema_ SET label=$1, description=$2 WHERE _id=$3"
	_, err := s.db.Conn.Exec(s.ctx, query, update.Label, update.Description, update.Id)
	if err != nil {
		s.logger.With(
			"error", err,
			"update", update,
		).Error("could not update data schema")
	}

	return nil
}

type DataSchemaResources struct {
	DataSchema DataSchema
	Creator    User
}

func (s *DataService) DataSchema(schema_id lib.DataSchemaId) (DataSchemaResources, error) {
	schema_query := `
		SELECT _id, _creator, _cardinality, label, description
		FROM data_schema_ WHERE _id=$1 ORDER BY _id DESC`
	rows, err := s.db.Conn.Query(s.ctx, schema_query, schema_id)
	if err != nil {
		s.logger.With("error", err).Error("could not get data schemas")
		return DataSchemaResources{}, err
	}

	schema_rx, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DataSchemaRx])
	if err != nil {
		s.logger.With("error", err).Error("could not collect data schemas")
		return DataSchemaResources{}, err
	}

	fields_query :=
		`SELECT _id, _key, _dtype, _required, _nullable, label, index, description 
		FROM data_schema_field_ WHERE _id=$1`
	rows, err = s.db.Conn.Query(s.ctx, fields_query, schema_id)
	if err != nil {
		s.logger.With("error", err).Error("could not get data schema fields")
		return DataSchemaResources{}, err
	}

	fields_rx, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataSchemaFieldRx])
	if err != nil {
		s.logger.With("error", err).Error("could not collect data schema fields")
		return DataSchemaResources{}, err
	}

	fields := make([]DataSchemaField, len(fields_rx))
	for idx, field := range fields_rx {
		fields[idx] = DataSchemaField{
			Key:         field.Key,
			DType:       field.DType,
			Label:       field.Label,
			Index:       field.Index,
			Description: field.Description,
		}
	}
	slices.SortFunc(fields, func(a DataSchemaField, b DataSchemaField) int {
		return int(a.Index) - int(b.Index)
	})

	schema := DataSchema{
		Id:          schema_rx.Id,
		Creator:     schema_rx.Creator,
		Cardinality: schema_rx.Cardinality,
		Label:       schema_rx.Label,
		Description: schema_rx.Description,
		Fields:      fields,
	}

	creator_query := "SELECT _id, account_status, email, name FROM user_ WHERE _id=$1"
	rows, _ = s.db.Conn.Query(s.ctx, creator_query, schema.Creator)
	creator_rx, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[UserRx])
	if err != nil {
		s.logger.With("error", err, "user", schema.Creator).Error("could not get data schema creator")
		return DataSchemaResources{}, err
	}

	permissions_query := "SELECT _permission FROM db_user_permission_ WHERE _user=$1"
	rows, _ = s.db.Conn.Query(s.ctx, permissions_query, schema.Creator)
	permissions, err := pgx.CollectRows(rows, pgx.RowTo[DbPermission])
	if err != nil {
		s.logger.With("error", err, "user", schema.Creator).Error("could not get data schema creator permissions")
		return DataSchemaResources{}, err
	}

	creator := User{
		Id:            creator_rx.Id,
		AccountStatus: creator_rx.AccountStatus,
		Email:         creator_rx.Email,
		Name:          creator_rx.Name,
		DbPermissions: permissions,
	}

	return DataSchemaResources{
		DataSchema: schema,
		Creator:    creator,
	}, nil
}

func (s *DataService) ParseDataFileToSchema(
	file_path string,
	schema_id lib.DataSchemaId,
) ([]SchemaFieldValues, error) {
	file, err := os.Open(file_path)
	if err != nil {
		s.logger.With("error", err, "file", file_path).Error("could not open data file")
		return nil, err
	}

	fields, err := s.getDataSchemaFields(schema_id)
	if err != nil {
		return nil, err
	}

	ext := filepath.Ext(file_path)
	data, err := parse_data_file_to_schema(ext, file, fields)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (s *DataService) getDataSchemaFields(schema_id lib.DataSchemaId) ([]DataSchemaField, error) {
	query :=
		`SELECT _key, _dtype, _required, _nullable, label, index, description 
		FROM data_schema_field_ WHERE _id=$1`
	rows, _ := s.db.Conn.Query(s.ctx, query, schema_id)
	fields, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataSchemaField])
	if err != nil {
		s.logger.With("error", err, "schema", schema_id).Error("could not get data schema")
		return nil, err
	}

	return fields, nil
}

type InvalidFileExtensionError struct{}

func (e *InvalidFileExtensionError) Error() string {
	return "INVALID_FILE_EXTENSION"
}

type IncompatibleDataSizeError struct {
	expected int
	found    int
}

func (e *IncompatibleDataSizeError) Error() string {
	return "INCOMPATIBLE_DATA_SIZE"
}

// Values a single `DType` if Cardinality is `single`,
// a slice of `DType` if Cardinality is `multiple`.
type SchemaFieldValues struct {
	Key         string
	Label       string
	DType       ValueType
	Cardinality DataSchemaCardinality
	Values      any
}

func parse_data_file_to_schema(ext string, file *os.File, fields []DataSchemaField) ([]SchemaFieldValues, error) {
	switch ext {
	case ".csv", ".tsv":
		return parseDataFileToSchemaCsv(file, fields)
	default:
		return nil, &InvalidFileExtensionError{}
	}
}

type ParseCsvError struct {
	Record uint
	Column int
	Err    error
}

func (e *ParseCsvError) Error() string {
	return fmt.Sprintf(
		"record %d, column %d: `%v`",
		e.Record,
		e.Column,
		e.Err,
	)
}

type InvalidDataTypeError struct {
	Value string
	DType ValueType
}

func (e *InvalidDataTypeError) Error() string {
	return fmt.Sprintf(
		"invalid data type, could not parse `%s` as `%s`",
		e.Value,
		e.DType,
	)
}

func parseDataFileToSchemaCsv(file *os.File, fields []DataSchemaField) ([]SchemaFieldValues, error) {
	panic("TODO: parse_data_file_to_schema_csv")

	// reader := csv.NewReader(file)
	// var record_idx uint = 0
	// errs := []ParseCsvError{}
	// data := make([]SchemaFieldValues, len(fields))

	// for idx := range data {
	// 	data[idx].Label = fields[idx].Label
	// 	data[idx].DType = fields[idx].DType
	// }

	// for {
	// 	record, err := reader.Read()
	// 	if err != nil {
	// 		if errors.Is(err, io.EOF) {
	// 			break
	// 		}

	// 		errs = append(errs, ParseCsvError{Record: record_idx, Column: 0, Err: err})
	// 		continue
	// 	}

	// 	if len(record) != len(fields) {
	// 		return []SchemaFieldValues{}, &IncompatibleDataSizeError{expected: len(fields), found: len(record)}
	// 	}

	// 	for idx, val_str := range record {
	// 		switch fields[idx].DType {

	// 		case ValueTypeBoolean:
	// 			var val bool
	// 			switch val_str {
	// 			case "true":
	// 				val = true
	// 			case "false":
	// 				val = false
	// 			default:
	// 				errs = append(errs, ParseCsvError{Record: record_idx, Column: idx, Err: err})
	// 				continue
	// 			}
	// 			data[idx].Values = append(data[idx].Values, val)

	// 		case ValueTypeFloat:
	// 			val, err := strconv.ParseFloat(val_str, 64)
	// 			if err != nil {
	// 				errs = append(errs, ParseCsvError{Record: record_idx, Column: idx, Err: err})
	// 				continue
	// 			}
	// 			data[idx].Values = append(data[idx].Values, val)

	// 		case ValueTypeInt:
	// 			val, err := strconv.ParseInt(val_str, 0, 32)
	// 			if err != nil {
	// 				errs = append(errs, ParseCsvError{Record: record_idx, Column: idx, Err: err})
	// 				continue
	// 			}
	// 			data[idx].Values = append(data[idx].Values, val)
	// 		case ValueTypeUint:
	// 			val, err := strconv.ParseInt(val_str, 0, 32)
	// 			if err != nil {
	// 				errs = append(errs, ParseCsvError{Record: record_idx, Column: idx, Err: err})
	// 				continue
	// 			}
	// 			if val < 0 {
	// 				errs = append(errs, ParseCsvError{Record: record_idx, Column: idx, Err: errors.New("value less than 0")})
	// 				continue
	// 			}
	// 			data[idx].Values = append(data[idx].Values, uint(val))
	// 		case ValueTypeString:
	// 			data[idx].Values = append(data[idx].Values, val_str)
	// 		case ValueTypeTimestamp:
	// 			val, err := time.Parse(time.RFC3339, val_str)
	// 			if err != nil {
	// 				errs = append(errs, ParseCsvError{Record: record_idx, Column: idx, Err: err})
	// 				continue
	// 			}
	// 			data[idx].Values = append(data[idx].Values, val)
	// 		default:
	// 			return []SchemaFieldValues{}, errors.New("unexpected app.DataType")
	// 		}
	// 	}
	// }

	// if len(errs) > 0 {
	// 	err_msgs := make([]string, len(errs))
	// 	for idx, err := range errs {
	// 		err_msgs[idx] = err.Error()
	// 	}
	// 	msg := fmt.Sprintf("invalid data file: [%s]", strings.Join(err_msgs, ", "))
	// 	return []SchemaFieldValues{}, errors.New(msg)
	// }

	// return data, nil
}

const DATA_ORIGIN_WEB_CLIENT_LABEL = "__web_client__"

type DataOriginRx struct {
	Id          lib.DataOriginId `db:"_id"`
	Creator     lib.UserId       `db:"_creator"`
	Label       string           `db:"label"`
	Description string           `db:"description"`
	Active      bool             `db:"active"`
}

type DataOriginTypeRx struct {
	Id   lib.DataOriginId `db:"_id"`
	Type lib.DataTypeId   `db:"_type"`
}

type DataOrigin struct {
	Id          lib.DataOriginId
	Label       string
	Description string
	Active      bool
	DataTypes   []lib.DataTypeId
}

func (s *DataService) DataOriginTypes(origin lib.DataOriginId) ([]lib.DataTypeId, error) {
	query :=
		`SELECT _type FROM data_origin_type_
		WHERE _id=$1`
	rows, _ := s.db.Conn.Query(s.ctx, query, origin)
	types, err := pgx.CollectRows(rows, pgx.RowTo[lib.DataTypeId])
	if err != nil {
		s.logger.With(
			"error", err,
			"origin", origin,
		).Error("could not get data origin types")
		return nil, err
	}

	return types, nil
}

// Get a data origin record by label.
// First return value is the origin, if valid.
// Second return value is whether the origin is valid. i.e. If it was found.
// Third return value is an error that ocurred.
func (s *DataService) DataOriginRxByLabel(label string) (DataOriginRx, bool, error) {
	query :=
		`SELECT _id, _creator, label, description, active FROM data_origin_
		WHERE label=$1`
	rows, _ := s.db.Conn.Query(s.ctx, query, label)
	rx, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DataOriginRx])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataOriginRx{}, false, nil
		} else {
			s.logger.With(
				"error", err,
				"label", label,
			).Error("could not get data origin")
			return DataOriginRx{}, false, err
		}
	}

	return rx, true, nil
}

// Get a data origin by label.
// First return value is the origin, if valid.
// Second return value is whether the origin is valid. i.e. If it was found.
// Third return value is an error that ocurred.
func (s *DataService) DataOriginByLabel(label string) (DataOrigin, bool, error) {
	rx, ok, err := s.DataOriginRxByLabel(label)
	if err != nil || !ok {
		return DataOrigin{}, ok, err
	}

	types, err := s.DataOriginTypes(rx.Id)
	if err != nil {
		return DataOrigin{}, true, err
	}

	origin := DataOrigin{
		Id:          rx.Id,
		Label:       rx.Label,
		Description: rx.Description,
		Active:      rx.Active,
		DataTypes:   types,
	}

	return origin, true, nil
}

// Get data origin records by their ids.
func (s *DataService) DataOriginRxsById(ids []lib.DataOriginId) ([]DataOriginRx, error) {
	query :=
		`SELECT _id, _creator, label, description, active FROM data_origin_
		WHERE _id=ANY($1)`
	rows, _ := s.db.Conn.Query(s.ctx, query, ids)
	origins, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataOriginRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"ids", ids,
		).Error("could not get data origins")
		return nil, err
	}
	return origins, nil
}

// Get a data origin record by its id.
// First return value is the data origin, if valid.
// Second return value is whether the data origin is valid. i.e. If it was found.
// Third return value is any error.
func (s *DataService) DataOriginRxById(id lib.DataOriginId) (DataOriginRx, bool, error) {
	query :=
		`SELECT _id, _creator, label, description, active FROM data_origin_
		WHERE _id=$1`
	rows, _ := s.db.Conn.Query(s.ctx, query, id)
	origin, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DataOriginRx])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataOriginRx{}, false, nil
		}
		s.logger.With(
			"error", err,
			"ids", id,
		).Error("could not get data origin")
		return DataOriginRx{}, false, err
	}
	return origin, true, nil
}

// Get a data origin by its id.
// First return value is the data origin, if valid.
// Second return value is whether the data origin is valid. i.e. If it was found.
// Third return value is any error.
func (s *DataService) DataOriginById(id lib.DataOriginId) (DataOrigin, bool, error) {
	rx, ok, err := s.DataOriginRxById(id)
	if err != nil || !ok {
		return DataOrigin{}, ok, err
	}

	types, err := s.DataOriginTypes(rx.Id)
	if err != nil {
		return DataOrigin{}, true, err
	}

	origin := DataOrigin{
		Id:          rx.Id,
		Label:       rx.Label,
		Description: rx.Description,
		Active:      rx.Active,
		DataTypes:   types,
	}

	return origin, true, nil
}

func (s *DataService) DataOriginsAll() ([]DataOrigin, error) {
	query :=
		`SELECT _id, _creator, label, description, active FROM data_origin_
		WHERE _id<>$1`
	rows, _ := s.db.Conn.Query(s.ctx, query, s.app_ctx.OriginWebClient)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataOriginRx])
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get data origins")
		return nil, err
	}

	query_datatypes := "SELECT _id, _type FROM data_origin_type_"
	rows, _ = s.db.Conn.Query(s.ctx, query_datatypes)
	dtypes, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataOriginTypeRx])
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get data origin types")
		return nil, err
	}

	origins := make([]DataOrigin, len(rxs))
	for idx, rx := range rxs {
		origin_types := make([]lib.DataTypeId, 0)
		for _, dtype := range dtypes {
			if dtype.Id == rx.Id {
				origin_types = append(origin_types, dtype.Type)
			}
		}

		origins[idx] = DataOrigin{
			Id:          rx.Id,
			Label:       rx.Label,
			Description: rx.Description,
			Active:      rx.Active,
			DataTypes:   origin_types,
		}
	}

	return origins, nil
}

type DataOriginCreate struct {
	Creator     lib.UserId
	Label       string
	Description string
	Active      bool
	DataTypes   []lib.DataTypeId
}

func (s *DataService) DataOriginCreate(origin DataOriginCreate) (lib.DataOriginId, error) {
	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not begin transaction")
		return lib.DataOriginId{}, err
	}
	defer tx.Rollback(s.ctx)

	var id lib.DataOriginId
	query :=
		`INSERT INTO data_origin_ (_creator, label, description, active)
		VALUES ($1, $2, $3, $4) RETURNING _id`
	err = tx.QueryRow(
		s.ctx,
		query,
		origin.Creator,
		origin.Label,
		origin.Description,
		origin.Active,
	).Scan(&id)
	if err != nil {
		s.logger.With(
			"error", err,
			"user", origin.Creator,
			"origin", origin,
		).Error("could not create data origin")
		return lib.DataOriginId{}, err
	}

	if len(origin.DataTypes) > 0 {
		var query_dtypes strings.Builder
		args_dtypes := make([]any, len(origin.DataTypes)+1)
		query_dtypes.WriteString("INSERT INTO data_origin_type_ (_id, _type) VALUES ")
		args_dtypes[0] = id
		for idx, dtype := range origin.DataTypes {
			if idx > 0 {
				query_dtypes.WriteString(", ")
			}

			idx_arg := idx + 1
			fmt.Fprintf(
				&query_dtypes,
				"($1, $%d)",
				idx_arg+1,
			)
			args_dtypes[idx_arg] = dtype
		}
		_, err = tx.Exec(s.ctx, query_dtypes.String(), args_dtypes...)
		if err != nil {
			s.logger.With(
				"error", err,
				"data types", origin.DataTypes,
			).Error("could not create data origin types")
			return lib.DataOriginId{}, err
		}
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not commit transaction")
		return lib.DataOriginId{}, err
	}

	return id, nil
}

func (s *DataService) DataOriginUpdate(update DataOrigin) error {
	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not begin transaction")
		return err
	}
	defer tx.Rollback(s.ctx)

	query :=
		`UPDATE data_origin_ SET label=$2, description=$3, active=$4 
		WHERE _id=$1`
	_, err = tx.Exec(s.ctx, query, update.Id, update.Label, update.Description, update.Active)
	if err != nil {
		s.logger.With(
			"error", err,
			"update", update,
		).Error("could not update data origin")
		return err
	}

	query_dtypes_remove := "DELETE FROM data_origin_type_ WHERE _id=$1"
	_, err = tx.Exec(s.ctx, query_dtypes_remove, update.Id)
	if err != nil {
		s.logger.With(
			"error", err,
			"update", update,
		).Error("could not remove data origin types")
		return err
	}

	if len(update.DataTypes) > 0 {
		var query_dtypes strings.Builder
		args_dtypes := make([]any, len(update.DataTypes)+1)
		query_dtypes.WriteString("INSERT INTO data_origin_type_ (_id, _type) VALUES ")
		args_dtypes[0] = update.Id
		for idx, dtype := range update.DataTypes {
			if idx > 0 {
				query_dtypes.WriteString(", ")
			}

			idx_arg := idx + 1
			fmt.Fprintf(
				&query_dtypes,
				"($1, $%d)",
				idx_arg+1,
			)
			args_dtypes[idx_arg] = dtype
		}
		_, err = tx.Exec(s.ctx, query_dtypes.String(), args_dtypes...)
		if err != nil {
			s.logger.With(
				"error", err,
				"data types", update.DataTypes,
			).Error("could not create data origin types")
			return err
		}
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not commit transaction")
		return err
	}

	return nil
}

// DataValues represents the actual data stored.
// Values is `[]SchemaFieldValues` if `Storage“ is `table`,
// `[]DataSource“ if `files`.
type DataValues struct {
	Data    lib.DataId
	Storage DataStorage
	Values  any
}

// DataValuesById gets the values associated with a data.
func (s *DataService) DataValuesById(data lib.DataId) (DataValues, error) {
	type dataStorageInfo struct {
		Data     lib.DataId     `db:"data"`
		DataType lib.DataTypeId `db:"type"`
		Storage  DataStorage    `db:"storage"`
	}

	storage_query :=
		`SELECT d._id as data, t._id as type, t._storage as storage
		FROM data_ as d JOIN data_type_ as t ON d._type=t._id
		WHERE d._id=$1`
	rows, _ := s.db.Conn.Query(s.ctx, storage_query, data)
	info, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[dataStorageInfo])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get data storage info")

		return DataValues{}, err
	}

	var vals any
	switch info.Storage {
	case DataStorageFiles:
		vals, err = s.dataValuesByIdFilesSource(info.Data)
		if err != nil {
			s.logger.With(
				"error", err,
				"data", info.Data,
				"storage", DataStorageFiles,
			).Error("could not get data values")
			return DataValues{}, err
		}
	case DataStorageTable:
		vals, err = s.dataValuesByIdTable(info.Data)
		if err != nil {
			s.logger.With(
				"error", err,
				"data", info.Data,
				"storage", DataStorageTable,
			).Error("could not get data values")
			return DataValues{}, err
		}
	}

	values := DataValues{
		Data:    info.Data,
		Storage: info.Storage,
		Values:  vals,
	}

	return values, nil
}

// DataValuesByIds gets the values associated with data.
func (s *DataService) DataValuesByIds(data_ids []lib.DataId) ([]DataValues, error) {
	if len(data_ids) == 0 {
		return []DataValues{}, nil
	}

	type dataStorageInfo struct {
		Data     lib.DataId     `db:"data"`
		DataType lib.DataTypeId `db:"type"`
		Storage  DataStorage    `db:"storage"`
	}
	storage_query :=
		`SELECT d._id as data, t._id as type, t._storage as storage
		FROM data_ as d JOIN data_type_ as t ON d._type=t._id
		WHERE d._id=ANY($1)`
	rows, _ := s.db.Conn.Query(s.ctx, storage_query, data_ids)
	data_info, err := pgx.CollectRows(rows, pgx.RowToStructByName[dataStorageInfo])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data_ids,
		).Error("could not get data storage info")

		return nil, err
	}

	data_values := make([]DataValues, len(data_info))
	for idx, info := range data_info {
		var values any
		switch info.Storage {
		case DataStorageFiles:
			values, err = s.dataValuesByIdFilesSource(info.Data)
			if err != nil {
				s.logger.With(
					"error", err,
					"data", info.Data,
					"storage", DataStorageFiles,
				).Error("could not get data values")
				return nil, err
			}
		case DataStorageTable:
			values, err = s.dataValuesByIdTable(info.Data)
			if err != nil {
				s.logger.With(
					"error", err,
					"data", info.Data,
					"storage", DataStorageTable,
				).Error("could not get data values")
				return nil, err
			}
		}

		data_values[idx] = DataValues{
			Data:    info.Data,
			Storage: info.Storage,
			Values:  values,
		}
	}

	return data_values, nil
}

type SourceFileInfo struct {
	Path     string
	Filename string
	Label    string
	Index    uint
}

// DataSource is a files stored data source.
// `Sources` is `SourceFileInfo` if `Cardinality` is `single` or
// `[]SourceFileInfo` if `Cardinality` is `multiple`.
type DataSource struct {
	Label       string
	Cardinality DataSourceCardinality
	Source      any
}

// Get data sources of a files stored data.
func (s *DataService) dataValuesByIdFilesSource(
	data lib.DataId,
) ([]DataSource, error) {
	type sourceInfo struct {
		Cardinality DataSourceCardinality `db:"cardinality"`
		SourceLabel string                `db:"source_label"`
		Path        string                `db:"path"`
		Filename    string                `db:"filename"`
		Index       uint                  `db:"index"`
		FileLabel   string                `db:"file_label"`
	}

	query :=
		`SELECT 
			s._path as path, 
			s._filename as filename,
			s.index as index,
			s.label as file_label,
			t._cardinality as cardinality, 
			t._label as source_label
		FROM data_source_ s JOIN data_type_source_ t
		ON s._source=t._id WHERE s._data=$1`
	rows, _ := s.db.Conn.Query(s.ctx, query, data)
	info, err := pgx.CollectRows(rows, pgx.RowToStructByName[sourceInfo])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get data sources")
		return nil, err
	}

	single_sources := make(map[string]SourceFileInfo)
	multi_sources := make(map[string][]SourceFileInfo)
	for _, i := range info {
		src := SourceFileInfo{
			Path:     i.Path,
			Filename: i.Filename,
			Label:    i.FileLabel,
			Index:    i.Index,
		}
		if i.Cardinality == DataSourceCardinalitySingle {
			single_sources[i.SourceLabel] = src
		} else {
			srcs := multi_sources[i.SourceLabel]
			multi_sources[i.SourceLabel] = append(srcs, src)
		}
	}

	sources := make([]DataSource, 0, len(single_sources)+len(multi_sources))
	for key, src := range single_sources {
		sources = append(sources, DataSource{
			Label:       key,
			Cardinality: DataSourceCardinalitySingle,
			Source:      src,
		})
	}
	for key, srcs := range multi_sources {
		sources = append(sources, DataSource{
			Label:       key,
			Cardinality: DataSourceCardinalityMultiple,
			Source:      srcs,
		})
	}

	return sources, nil
}

func (s *DataService) dataValuesByIdTable(
	data lib.DataId,
) ([]SchemaFieldValues, error) {
	type schemaFieldInfo struct {
		Key   string    `db:"_key"`
		DType ValueType `db:"_dtype"`
		Label string    `db:"label"`
		Index uint      `db:"index"`
	}

	var schema_id lib.DataSchemaId
	schema_id_query :=
		`SELECT s._schema FROM 
		data_ d JOIN data_type_ t ON d._type=t._id
		JOIN data_type_schema_ s ON s._data_type=t._id
		WHERE d._id=$1`
	err := s.db.Conn.QueryRow(s.ctx, schema_id_query, data).Scan(&schema_id)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get data schema")
		return nil, err
	}

	var schema_cardinality DataSchemaCardinality
	schema_cardinality_query :=
		`SELECT _cardinality FROM data_schema_ 
		WHERE _id=$1`
	err = s.db.Conn.QueryRow(s.ctx, schema_cardinality_query, schema_id).Scan(&schema_cardinality)
	if err != nil {
		s.logger.With(
			"error", err,
			"schema", schema_id,
		).Error("could not get data schema cardinality")
		return nil, err
	}

	schema_fields_query :=
		`SELECT _key, _dtype, label, index FROM
		data_schema_field_ WHERE _id=$1`
	rows, _ := s.db.Conn.Query(s.ctx, schema_fields_query, schema_id)
	fields, err := pgx.CollectRows(rows, pgx.RowToStructByName[schemaFieldInfo])
	field_keys := make([]string, len(fields))
	for idx, field := range fields {
		field_keys[idx] = field.Key
	}
	data_query := fmt.Sprintf(
		"SELECT %s FROM %s WHERE _data=$1",
		strings.Join(field_keys, ", "),
		DataStorageTableNameFromSchemaId(schema_id),
	)
	rows, err = s.db.Conn.Query(s.ctx, data_query, data)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get data values")
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		s.logger.With(
			"query", data_query,
			"data", data,
		).Error("data values not found")
		return nil, pgx.ErrNoRows
	}
	rx_fields := rows.FieldDescriptions()
	rx_values, err := rows.Values()
	if err != nil {
		s.logger.With(
			"error", err,
			"schema", schema_id,
		).Error("could not get data schema values")
		return nil, err
	}

	values := make([]SchemaFieldValues, len(fields))
	for _, field := range fields {
		rx_idx := slices.IndexFunc(rx_fields, func(desc pgconn.FieldDescription) bool {
			return desc.Name == field.Key
		})
		if rx_idx < 0 {
			s.logger.With(
				"fields", rx_fields,
				"field", field,
			).Error("invalid data schema field")
			panic("invalid data schema field")
		}

		fidx := field.Index
		values[fidx].Key = field.Key
		values[fidx].Label = field.Label
		values[fidx].DType = field.DType
		values[fidx].Cardinality = schema_cardinality
		values[fidx].Values = rx_values[rx_idx]
	}

	return values, nil
}

// Values is []SchemaFieldValues with all the data if cardinality is single,
// DataValuesPreviewTableMultiple if multiple.
type DataValuesPreviewTable struct {
	Cardinality DataSchemaCardinality
	Values      any
}

type DataValuesPreviewTableMultiple struct {
	RecordCount int
	Values      []SchemaFieldValues
}

// Preview is a DataValuesPreviewTable if Storage is table,
// []DataSource if files.
type DataValuesPreview struct {
	Storage DataStorage
	Preview any
}

// DataValuesPreviewById gets values preview associated with a data.
// First return value is the data preview.
// Second return value is if teh preview is valid. i.e. Was found.
// Third return value is any error.
func (s *DataService) DataValuesPreviewById(
	data lib.DataId,
	limit int,
) (DataValuesPreview, bool, error) {
	type dataStorageInfo struct {
		Data     lib.DataId     `db:"data"`
		DataType lib.DataTypeId `db:"type"`
		Storage  DataStorage    `db:"storage"`
	}

	storage_query :=
		`SELECT d._id as data, t._id as type, t._storage as storage
		FROM data_ as d JOIN data_type_ as t ON d._type=t._id
		WHERE d._id=$1`
	rows, _ := s.db.Conn.Query(s.ctx, storage_query, data)
	info, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[dataStorageInfo])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataValuesPreview{}, false, nil
		} else {
			s.logger.With(
				"error", err,
				"data", data,
			).Error("could not get data storage info")
			return DataValuesPreview{}, false, err
		}
	}

	var preview any
	switch info.Storage {
	case DataStorageFiles:
		preview, err = s.dataValuesByIdFilesSource(info.Data)
		if err != nil {
			s.logger.With(
				"error", err,
				"data", info.Data,
				"storage", DataStorageFiles,
			).Error("could not get data values")
			return DataValuesPreview{}, false, err
		}
	case DataStorageTable:
		data_type_rx, valid, err := s.DataTypeById(info.DataType)
		if err != nil {
			s.logger.With(
				"error", err,
				"data type", info.DataType,
			).Error("could not get data type")
			return DataValuesPreview{}, false, err
		}
		if !valid {
			s.logger.With(
				"data type", info.DataType,
			).Error("could not get data type")
			return DataValuesPreview{}, false, fmt.Errorf("data type not found")
		}
		data_type := data_type_rx.(DataTypeTable)
		schema, valid, err := s.DataSchemaById(data_type.Schema)
		if err != nil {
			s.logger.With(
				"error", err,
				"schema", data_type.Schema,
			).Error("could not get data schema")
			return DataValuesPreview{}, false, err
		}
		if !valid {
			s.logger.With(
				"schema", data_type.Schema,
			).Error("data schema not found")
			return DataValuesPreview{}, false, fmt.Errorf("data schema not found")
		}

		switch schema.Cardinality {
		case DataSchemaCardinalityMultiple:
			values, err := s.dataValuesPreviewByIdTableMultiple(info.Data, schema, limit)
			if err != nil {
				s.logger.With(
					"error", err,
					"data", info.Data,
				).Error("could not get data values")
				return DataValuesPreview{}, false, err
			}
			preview = DataValuesPreviewTable{
				Cardinality: DataSchemaCardinalityMultiple,
				Values:      values,
			}
		case DataSchemaCardinalitySingle:
			values_rx, err := s.DataValuesById(info.Data)
			if err != nil {
				s.logger.With(
					"error", err,
					"data", info.Data,
				).Error("could not get data values")
				return DataValuesPreview{}, false, err
			}
			values := values_rx.Values.([]SchemaFieldValues)
			preview = DataValuesPreviewTable{
				Cardinality: DataSchemaCardinalitySingle,
				Values:      values,
			}
		default:
			panic(fmt.Sprintf("unexpected service.DataSchemaCardinality: %#v", schema.Cardinality))
		}
	}

	values := DataValuesPreview{
		Storage: info.Storage,
		Preview: preview,
	}

	return values, true, nil
}

// Get preview of an table stored data values.
func (s *DataService) dataValuesPreviewByIdTableMultiple(
	data lib.DataId,
	schema DataSchema,
	limit int,
) (DataValuesPreviewTableMultiple, error) {
	field_labels := make([]string, len(schema.Fields))
	for idx, field := range schema.Fields {
		field_labels[idx] = field.Label
	}
	data_query := fmt.Sprintf(
		"SELECT %s FROM %s WHERE _data=$1",
		strings.Join(field_labels, ", "),
		DataStorageTableNameFromSchemaId(schema.Id),
	)
	rows, err := s.db.Conn.Query(s.ctx, data_query, data)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get data values")
		return DataValuesPreviewTableMultiple{}, err
	}
	defer rows.Close()

	if !rows.Next() {
		s.logger.With(
			"query", data_query,
			"data", data,
		).Error("data values not found")
		return DataValuesPreviewTableMultiple{}, pgx.ErrNoRows
	}
	rx_fields := rows.FieldDescriptions()
	rx_values, err := rows.Values()
	if err != nil {
		s.logger.With(
			"error", err,
			"schema", schema.Id,
		).Error("could not get data schema values")
		return DataValuesPreviewTableMultiple{}, err
	}

	record_count := -1
	values := make([]SchemaFieldValues, len(schema.Fields))
	for _, field := range schema.Fields {
		rx_idx := slices.IndexFunc(rx_fields, func(desc pgconn.FieldDescription) bool {
			return desc.Name == field.Label
		})
		if rx_idx < 0 {
			s.logger.With(
				"fields", rx_fields,
				"field", field,
			).Error("invalid data schema field")
			panic("invalid data schema field")
		}

		vals := rx_values[rx_idx].([]any)
		if record_count < 0 {
			record_count = len(vals)
		} else if len(vals) != record_count {
			s.logger.With(
				"data", data,
			).Error("invalid value length")
			return DataValuesPreviewTableMultiple{}, fmt.Errorf("invalid data length")
		}

		end := min(limit, len(vals))
		fidx := field.Index
		values[fidx].Label = field.Label
		values[fidx].DType = field.DType
		values[fidx].Cardinality = schema.Cardinality
		values[fidx].Values = vals[:end]
	}

	preview := DataValuesPreviewTableMultiple{
		RecordCount: record_count,
		Values:      values,
	}
	return preview, nil
}

type DataRelationRx struct {
	Parent lib.DataId `db:"_parent"`
	Child  lib.DataId `db:"_child"`
}

type DataTree struct {
	Tree       map[lib.DataId][]lib.DataId
	Data       []DataRx
	Users      []User
	Transforms []DataTypeTransform
}

func (s *DataService) DataDescendantsTree(root lib.DataId) (map[lib.DataId][]lib.DataId, error) {
	query :=
		`WITH RECURSIVE descendants AS (
			SELECT _parent, _child
			FROM data_relation_
			WHERE _parent=$1
			UNION ALL
			SELECT r._parent, r._child
			FROM data_relation_ AS r
			JOIN descendants d ON r._parent=d._child
		)
		SELECT _parent, _child FROM descendants`
	rows, _ := s.db.Conn.Query(s.ctx, query, root)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataRelationRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"root", root,
		).Error("could not get data relations")
		return nil, err
	}

	tree := make(map[lib.DataId][]lib.DataId)
	for _, rx := range rxs {
		children, ok := tree[rx.Parent]
		if ok {
			tree[rx.Parent] = append(children, rx.Child)
		} else {
			tree[rx.Parent] = []lib.DataId{rx.Child}
		}
	}

	return tree, nil
}

func (s *DataService) DataDescendantsTreeManyRoots(roots []lib.DataId) (map[lib.DataId][]lib.DataId, error) {
	query :=
		`WITH RECURSIVE descendants AS (
			SELECT _parent, _child
			FROM data_relation_
			WHERE _parent=ANY($1)
			UNION ALL
			SELECT r._parent, r._child
			FROM data_relation_ AS r
			JOIN descendants d ON r._parent=d._child
		)
		SELECT _parent, _child FROM descendants`
	rows, _ := s.db.Conn.Query(s.ctx, query, roots)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataRelationRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"roots", roots,
		).Error("could not get data relations")
		return nil, err
	}

	tree := make(map[lib.DataId][]lib.DataId)
	for _, rx := range rxs {
		children, ok := tree[rx.Parent]
		if ok && !slices.Contains(children, rx.Child) {
			tree[rx.Parent] = append(children, rx.Child)
		} else {
			tree[rx.Parent] = []lib.DataId{rx.Child}
		}
	}

	return tree, nil
}

func (s *DataService) DataChildren(parent lib.DataId) ([]lib.DataId, error) {
	query := "SELECT _child FROM data_relation_ WHERE _parent=$1"
	rows, _ := s.db.Conn.Query(s.ctx, query, parent)
	children, err := pgx.CollectRows(rows, pgx.RowTo[lib.DataId])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", parent,
		).Error("could not get data relations")
		return nil, err
	}

	return children, nil
}

func (s *DataService) DataChildrenMany(parents lib.DataId) (map[lib.DataId][]lib.DataId, error) {
	type relation struct {
		Parent lib.DataId `db:"_parent"`
		Child  lib.DataId `db:"_child"`
	}

	query := "SELECT _parent, _child FROM data_relation_ WHERE _parent=ANY($1)"
	rows, _ := s.db.Conn.Query(s.ctx, query, parents)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[relation])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", parents,
		).Error("could not get data relations")
		return nil, err
	}

	children := make(map[lib.DataId][]lib.DataId, len(parents))
	for _, rx := range rxs {
		_, exists := children[rx.Parent]
		if !exists {
			children[rx.Parent] = []lib.DataId{rx.Child}
		} else {
			children[rx.Parent] = append(children[rx.Parent], rx.Child)
		}
	}

	return children, nil
}

func (s *DataService) DataChildrenRxMap(data []lib.DataId) (map[lib.DataId][]DataRx, error) {
	type record struct {
		Parent      lib.DataId      `db:"parent"`
		Id          lib.DataId      `db:"id"`
		Revision    lib.RevisionId  `db:"revision"`
		Type        lib.DataTypeId  `db:"type"`
		CreatorType DataCreatorType `db:"creator_type"`
		Timestamp   time.Time       `db:"timestamp"`
		Visibility  Visibility      `db:"visibility"`
	}

	query :=
		`SELECT 
			r._parent AS parent,
			d._id AS id, 
			d._revision as revision,
			d._type AS type, 
			d._creator_type AS creator_type, 
			d.timestamp AS timestamp, 
			d.visibility AS visibility
		FROM data_ d JOIN data_relation_ r ON d._id=r._child
		WHERE r._parent=ANY($1)`
	rows, _ := s.db.Conn.Query(s.ctx, query, data)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[record])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get data children")
		return nil, err
	}

	children := make(map[lib.DataId][]DataRx, len(data))
	for _, rx := range rxs {
		child := DataRx{
			Id:          rx.Id,
			Revision:    rx.Revision,
			Type:        rx.Type,
			CreatorType: rx.CreatorType,
			Timestamp:   rx.Timestamp,
			Visibility:  rx.Visibility,
		}

		_, exists := children[rx.Parent]
		if !exists {
			children[rx.Parent] = []DataRx{child}
		} else {
			children[rx.Parent] = append(children[rx.Parent], child)
		}
	}

	return children, nil
}

type RecentDataRx struct {
	Id         lib.DataId
	Type       lib.DataTypeId
	Timestamp  time.Time
	Visibility Visibility
	Creator    DataCreator
}

// Get most recently created data the user has permissions for,
// ordered from most to least recent.
// Set limit to -1 for no limit.
func (s *DataService) DataRecentOfUser(user lib.UserId, limit int) ([]RecentDataRx, error) {
	type dataRx struct {
		Id              lib.DataId       `db:"id"`
		Type            lib.DataTypeId   `db:"type"`
		Timestamp       time.Time        `db:"timestamp"`
		Visibility      Visibility       `db:"visibility"`
		Creator         lib.UserId       `db:"creator"`
		Origin          lib.DataOriginId `db:"origin"`
		OriginWebClient lib.DataOriginId `db:"origin_wc"`
	}

	if limit == 0 {
		return []RecentDataRx{}, nil
	}

	args := make([]any, 4)
	var query strings.Builder
	query.WriteString(
		`SELECT 
			d._id as id, 
			d._type as type,
			d.timestamp as timestamp,
			d.visibility as visibility,
			c._creator as creator,
			c._origin as origin,
			w._origin as origin_wc
		FROM data_ AS d
		JOIN data_user_permission_ as p ON p._data=d._id
		LEFT JOIN data_creator_user_ AS c ON c._data=d._id
		LEFT JOIN data_origin_web_client_ AS w ON w._data=d._id
		WHERE 
			d._creator_type=$2
			AND EXISTS (SELECT 1
				FROM data_user_permission_ p
				WHERE p._user=$1 
				AND (p._permission=$3 OR p._permission=$4)
			)
		ORDER BY d._id DESC`,
	)
	args[0] = user
	args[1] = DataCreatorTypeUser
	args[2] = DataPermissionOwner
	args[3] = DataPermissionRead

	if limit > 0 {
		query.WriteString(" LIMIT $5")
		args = append(args, limit)
	}

	rows, _ := s.db.Conn.Query(s.ctx, query.String(), args...)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[dataRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"user", user,
			"limit", limit,
		).Error("could not get recent data")
		return nil, err
	}

	data := make([]RecentDataRx, len(rxs))
	for idx, rx := range rxs {
		origin_type := UserOriginTypeFromId(rx.Origin, s.app_ctx.OriginWebClient)
		var origin lib.DataOriginId
		switch origin_type {
		case UserOriginDirect:
			origin = rx.Origin
		case UserOriginWebClient:
			origin = rx.OriginWebClient
		default:
			panic(fmt.Sprintf("unexpected service.UserOriginType: %#v", origin_type))
		}
		creator := DataCreatorUser{
			Id:         rx.Creator,
			OriginType: origin_type,
			Origin:     origin,
		}

		data[idx] = RecentDataRx{
			Id:         rx.Id,
			Type:       rx.Type,
			Timestamp:  rx.Timestamp,
			Visibility: rx.Visibility,
			Creator:    creator,
		}
	}

	return data, nil
}

// Conver vlaues into a CSV string.
func (s *DataService) TableValuesToCsv(fields []SchemaFieldValues) (string, error) {
	var records strings.Builder
	writer := csv.NewWriter(&records)

	header := make([]string, len(fields))
	for idx, field := range fields {
		header[idx] = field.Label
	}
	err := writer.Write(header)
	if err != nil {
		return "", err
	}
	writer.Flush()
	if writer.Error() != nil {
		return "", err
	}

	switch fields[0].Cardinality {
	case DataSchemaCardinalityMultiple:
		value_strs := make([][]string, len(fields))
		for idx, field := range fields {
			value_strs[idx] = valuesToStrings(field.DType, field.Values.([]any))
		}
		height := len(value_strs[0])
		record := make([]string, len(fields))
		for ridx := range height {
			for fidx, values := range value_strs {
				record[fidx] = values[ridx]
			}
			err = writer.Write(record)
			if err != nil {
				return "", err
			}
		}
		writer.Flush()
		if writer.Error() != nil {
			return "", err
		}
	case DataSchemaCardinalitySingle:
		record := make([]string, len(fields))
		for idx, field := range fields {
			record[idx] = valueToString(field.DType, field.Values)
		}
		err = writer.WriteAll([][]string{record})
		if err != nil {
			return "", err
		}
	default:
		panic("unexpected DataSchemaCardinality")
	}

	return records.String(), nil
}

func valueToString(dtype ValueType, value any) string {
	fmtstr := dataTypeFormatString(dtype)
	return fmt.Sprintf(fmtstr, castValueToGoType(dtype, value))
}

func valuesToStrings(dtype ValueType, values []any) []string {
	strs := make([]string, len(values))
	fmtstr := dataTypeFormatString(dtype)
	for idx, val := range values {
		strs[idx] = fmt.Sprintf(fmtstr, castValueToGoType(dtype, val))
	}

	return strs
}

func castValueToGoType(dtype ValueType, value any) any {
	switch dtype {
	case ValueTypeBoolean:
		return value.(bool)
	case ValueTypeFloat:
		return value.(float64)
	case ValueTypeInt:
		return value.(int64)
	case ValueTypeUint:
		return value.(int64)
	case ValueTypeString:
		return value.(string)
	case ValueTypeTimestamp:
		return value.(time.Time)
	default:
		panic(fmt.Sprintf("unexpected ValueType: %#v", dtype))
	}
}

func dataTypeFormatString(dtype ValueType) string {
	switch dtype {
	case ValueTypeBoolean:
		return "%t"
	case ValueTypeFloat:
		return "%f"
	case ValueTypeInt:
		return "%d"
	case ValueTypeUint:
		return "%d"
	case ValueTypeString:
		return "\"%s\""
	case ValueTypeTimestamp:
		return "%v"
	default:
		panic(fmt.Sprintf("unexpected ValueType: %#v", dtype))
	}
}

func (s *DataService) DataSourceByLabel(data lib.DataId, source string) (DataSource, error) {
	type rxSource struct {
		Id          lib.DataTypeSourceId  `db:"id"`
		Cardinality DataSourceCardinality `db:"cardinality"`
	}
	type rxSourceInfo struct {
		Path     string `db:"_path"`
		Filename string `db:"_filename"`
		Index    uint   `db:"index"`
		Label    string `db:"label"`
	}

	query :=
		`SELECT 
			s._id AS id, 
			s._cardinality AS cardinality
		FROM data_type_source_ s JOIN data_type_ t ON s._data_type=t._id
			JOIN data_ d ON d._type=t._id
		WHERE d._id=$1 AND s._label=$2`
	rows, _ := s.db.Conn.Query(s.ctx, query, data, source)
	src, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[rxSource])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
			"source", source,
		).Error("could not get data source info")
		return DataSource{}, err
	}

	query =
		`SELECT _path, _filename, index, label FROM data_source_
		WHERE _data=$1 AND _source=$2`
	rows, _ = s.db.Conn.Query(s.ctx, query, data, src.Id)
	sources, err := pgx.CollectRows(rows, pgx.RowToStructByName[rxSourceInfo])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
			"source", source,
		).Error("could not get data sources")
		return DataSource{}, err
	}

	switch src.Cardinality {
	case DataSourceCardinalitySingle:
		if len(sources) != 1 {
			panic("invalid cardinality")
		}

		data_source := DataSource{
			Label:       source,
			Cardinality: DataSourceCardinalitySingle,
			Source: SourceFileInfo{
				Path:     sources[0].Path,
				Filename: sources[0].Filename,
				Index:    sources[0].Index,
				Label:    sources[0].Label,
			},
		}
		return data_source, nil
	case DataSourceCardinalityMultiple:
		infos := make([]SourceFileInfo, len(sources))
		for idx, info := range sources {
			infos[idx].Path = info.Path
			infos[idx].Filename = info.Filename
			infos[idx].Index = info.Index
			infos[idx].Label = info.Label
		}

		data_source := DataSource{
			Label:       source,
			Cardinality: DataSourceCardinalityMultiple,
			Source:      infos,
		}
		return data_source, nil

	default:
		panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", src.Cardinality))
	}
}

func (s *DataService) dataStorageFilesGetData(file_path string) ([]byte, error) {
	data, err := os.ReadFile(file_path)
	if err != nil {
		s.logger.With(
			"error", err,
			"file path", file_path,
		).Error("could not read file data")

		return nil, err
	}

	return data, nil
}

// SaveProjectDataAll saves all sample data in a project into a zip archive.
// It returns the path of the save location.
func (s *DataService) SaveProjectDataAll(project lib.ProjectId, hierarchy []SaveDataHierarchy) (string, error) {
	panic("TODO: SaveProjectDataAll")
	// type ProjectSampleRx struct {
	// 	Sample uuid.UUID
	// 	Label  string
	// }
	// sample_query := "SELECT _sample, label FROM project_sample_membership_ WHERE _project=$1"
	// rows, _ := s.db.Conn.Query(s.ctx, sample_query, project)
	// project_samples, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ProjectSampleRx, error) {
	// 	var record ProjectSampleRx
	// 	err := row.Scan(&record.Sample, &record.Label)
	// 	return record, err
	// })
	// if err != nil {
	// 	s.logger.With("error", err).Error("could not get project samples")
	// 	return "", err
	// }
	// if len(project_samples) == 0 {
	// 	return "", nil
	// }

	// type SampleDataRx struct {
	// 	Id         uuid.UUID
	// 	Sample     uuid.UUID
	// 	DataSchema uuid.UUID
	// 	Timestamp  time.Time
	// }
	// sample_ids := make(uuid.UUIDs, len(project_samples))
	// for idx, sample := range project_samples {
	// 	sample_ids[idx] = sample.Sample
	// }
	// data_query := "SELECT _id, _sample, _schema, timestamp FROM sample_data_ WHERE _sample=ANY($1)"
	// rows, _ = s.db.Conn.Query(s.ctx, data_query, sample_ids)
	// sample_data, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (SampleDataRx, error) {
	// 	var record SampleDataRx
	// 	err := row.Scan(&record.Id, &record.Sample, &record.DataSchema, &record.Timestamp)
	// 	return record, err
	// })
	// if err != nil {
	// 	s.logger.With("error", err).Error("could not get project sample data")
	// 	return "", err
	// }

	// type DataSchemaRx struct {
	// 	Id    uuid.UUID
	// 	Label string
	// }
	// data_schema_ids := uuid.UUIDs{}
	// for _, data := range sample_data {
	// 	if !slices.Contains(data_schema_ids, data.DataSchema) {
	// 		data_schema_ids = append(data_schema_ids, data.DataSchema)
	// 	}
	// }
	// schema_query := "SELECT _id, label FROM data_schema_ WHERE _id=ANY($1)"
	// rows, _ = s.db.Conn.Query(s.ctx, schema_query, data_schema_ids)
	// data_schemas, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (DataSchemaRx, error) {
	// 	var record DataSchemaRx
	// 	err := row.Scan(&record.Id, &record.Label)
	// 	return record, err
	// })
	// if err != nil {
	// 	s.logger.With("error", err).Error("could not get project data schemas")
	// 	return "", err
	// }

	// sample_data_ids := make(uuid.UUIDs, len(sample_data))
	// for idx, data := range sample_data {
	// 	sample_data_ids[idx] = data.Id
	// }
	// stored_data, err := s.DataValuesById(sample_data_ids)
	// if err != nil {
	// 	return "", err
	// }
	// if len(stored_data) != len(sample_data) {
	// 	s.logger.With("sample data", sample_data, "stored data", stored_data).Error("incompatible number of data found")
	// 	panic("found invalid number of data")
	// }

	// buf := new(bytes.Buffer)
	// archive := zip.NewWriter(buf)
	// for _, stored := range stored_data {
	// 	data_sample_idx := slices.IndexFunc(sample_data, func(record SampleDataRx) bool {
	// 		return record.Id == stored.Data
	// 	})
	// 	if data_sample_idx < 0 {
	// 		s.logger.With(
	// 			"sample data", stored.Data,
	// 		).Error("could not find sample data label record")
	// 		panic("could not find sample data label record")
	// 	}
	// 	data_info := sample_data[data_sample_idx]

	// 	project_sample_idx := slices.IndexFunc(project_samples, func(record ProjectSampleRx) bool {
	// 		return record.Sample == data_info.Sample
	// 	})
	// 	project_sample := project_samples[project_sample_idx]

	// 	data_schema_idx := slices.IndexFunc(data_schemas, func(record DataSchemaRx) bool {
	// 		return record.Id == data_info.DataSchema
	// 	})
	// 	data_schema := data_schemas[data_schema_idx]

	// 	var file_name string
	// 	var data []byte
	// 	switch stored.Storage {
	// 	case DataStorageExternal:
	// 		file_path := stored.Data.(string)
	// 		base := filepath.Base(file_path)
	// 		ext := filepath.Ext(base)
	// 		fname := base[:-(len(ext) + 1)]
	// 		file_name = fmt.Sprintf(
	// 			"%s.%s.%s",
	// 			fname,
	// 			stored.Data.String(),
	// 			ext,
	// 		)
	// 		data, err = s.data_storage_external_get_data(file_path)
	// 		if err != nil {
	// 			s.logger.With("stored data", stored_data).Error("could not get stored sample data")
	// 			return "", err
	// 		}
	// 	case DataStorageInternal:
	// 		file_name = fmt.Sprintf(
	// 			"%s-%s.%s.csv",
	// 			data_info.Timestamp.Format(time.DateOnly),
	// 			data_info.Timestamp.Format(time.TimeOnly),
	// 			stored.Data.String(),
	// 		)
	// 		data, err = s.StoredDataToCsv(stored.Data.([]ColumnData))
	// 		if err != nil {
	// 			s.logger.With("stored data", stored_data).Error("could not get stored sample data")
	// 			return "", err
	// 		}
	// 	default:
	// 		panic(fmt.Sprintf("unexpected app.DataStorage: %#v", stored.Storage))
	// 	}

	// 	file_path, err := s.save_data_file_path(hierarchy, file_name, project_sample.Label, data_schema.Label)
	// 	if err != nil {
	// 		return "", err
	// 	}

	// 	file, err := archive.Create(file_path)
	// 	if err != nil {
	// 		s.logger.With(
	// 			"error", err,
	// 			"data", stored.Data,
	// 		).Error("could not create archive file")
	// 		return "", err
	// 	}

	// 	_, err = file.Write(data)
	// 	if err != nil {
	// 		s.logger.With(
	// 			"error", err,
	// 			"stored data", stored,
	// 		).Error("could not write data to archive file")
	// 	}
	// }

	// err = archive.Close()
	// if err != nil {
	// 	s.logger.With("error", err).Error("could not close archive")
	// 	return "", nil
	// }

	// save_filter := FileFilter{
	// 	DisplayName: "ZIP archive",
	// 	Pattern:     "*.zip",
	// }
	// return s.fs_service.SaveFileSingle(buf.Bytes(), "Save data", []FileFilter{save_filter})
}

func (s *DataService) save_data_file_path(
	hierarchy []SaveDataHierarchy,
	file_name_base string,
	sample_label string,
	data_schema_label string,
) (string, error) {
	hierarchy_components := map[SaveDataHierarchy]string{
		SaveDataHierarchyDataSchema: data_schema_label,
		SaveDataHierarchySample:     sample_label,
	}
	var file_path strings.Builder
	for _, level := range hierarchy {
		component, present := hierarchy_components[level]
		if !present {
			s.logger.With("levels", hierarchy).Error("repeated save data hierarchy level")
			return "", errors.New("invalid save data hierarchy, repeated level")
		}
		file_path.WriteString(component)
		file_path.WriteString("/")
		delete(hierarchy_components, level)
	}

	sample_label, file_name_sample := hierarchy_components[SaveDataHierarchySample]
	if file_name_sample {
		file_path.WriteString(sample_label)
		file_path.WriteString(".")
	}
	schema_label, file_name_schema := hierarchy_components[SaveDataHierarchyDataSchema]
	if file_name_schema {
		file_path.WriteString(schema_label)
		file_path.WriteString(".")
	}
	file_path.WriteString(file_name_base)

	return file_path.String(), nil
}

// Get data by its id
// First return value is the data, if valid.
// Second return value is if the data is valid. i.e. If it was found.
// Third return value is any error.
func (s *DataService) DataById(id lib.DataId) (DataRx, bool, error) {
	query :=
		`SELECT _id, _revision, _type, _creator_type, timestamp, visibility
		FROM data_ WHERE _id=$1`
	rows, err := s.db.Conn.Query(s.ctx, query, id)
	if err != nil {
		s.logger.With(
			"error", err,
			"id", id,
		).Error("could not get data")
		return DataRx{}, false, err
	}
	data, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DataRx])
	if errors.Is(err, pgx.ErrNoRows) {
		return DataRx{}, false, nil
	}
	if err != nil {
		s.logger.With(
			"error", err,
			"id", id,
		).Error("could not get data")
		return DataRx{}, false, err
	}

	return data, true, nil
}

func (s *DataService) DataByIds(ids []lib.DataId) ([]DataRx, error) {
	query :=
		`SELECT _id, _revision, _type, _creator_type, timestamp, visibility
		FROM data_ WHERE _id=ANY($1)`
	rows, err := s.db.Conn.Query(s.ctx, query, ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", ids,
		).Error("could not get data")
		return nil, err
	}
	data, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", ids,
		).Error("could not get data")
		return nil, err
	}

	return data, nil
}

func (s *DataService) DataProperties(id lib.DataId) ([]Property, error) {
	query := "SELECT _key, _type, value FROM data_property_ WHERE _data=$1"
	rows, _ := s.db.Conn.Query(s.ctx, query, id)
	properties, err := pgx.CollectRows(rows, pgx.RowToStructByName[Property])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", id,
		).Error("could not get data properties")
		return nil, err
	}

	return properties, nil
}

// Get properties for the given data by key.
func (s *DataService) DataPropertiesByKeys(data lib.DataId, keys []string) ([]Property, error) {
	if len(keys) == 0 {
		return []Property{}, nil
	}

	query :=
		`SELECT _key, _type, value FROM data_property_ 
		WHERE _data=$1 AND _key=ANY($2)`
	rows, _ := s.db.Conn.Query(s.ctx, query, data, keys)
	properties, err := pgx.CollectRows(rows, pgx.RowToStructByName[Property])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
			"keys", keys,
		).Error("could not get data properties")
		return nil, err
	}

	return properties, nil
}

func (s *DataService) DataPropertiesById(data []lib.DataId) (map[lib.DataId][]Property, error) {
	query := "SELECT _data, _key, _type, value FROM data_property_ WHERE _data=ANY($1)"
	rows, _ := s.db.Conn.Query(s.ctx, query, data)
	properties, err := pgx.CollectRows(rows, pgx.RowToStructByName[PropertyRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get data properties")
		return nil, err
	}

	data_properties := make(map[lib.DataId][]Property)
	for _, property := range properties {
		prop := Property{
			Key:   property.Key,
			Type:  property.Type,
			Value: property.Value,
		}

		data_props, ok := data_properties[property.Data]
		if ok {
			data_properties[property.Data] = append(data_props, prop)
		} else {
			data_properties[property.Data] = []Property{prop}
		}
	}

	return data_properties, nil
}

func (s *DataService) DataNotes(id lib.DataId) ([]DataNote, error) {
	type rxTimestamp struct {
		Id        lib.DataNoteId `db:"_id"`
		Timestamp time.Time      `db:"timestamp"`
	}
	type rxContent struct {
		Id      lib.DataNoteId `db:"_id"`
		Content string         `db:"content"`
	}

	query_base :=
		`SELECT _id, _data, _creator, visibility  
		FROM data_note_ WHERE _data=$1`
	rows, _ := s.db.Conn.Query(s.ctx, query_base, id)
	notes_rx, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataNoteRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", id,
		).Error("could not get data note base records")
		return nil, err
	}
	notes := make([]DataNote, len(notes_rx))
	note_ids := make([]lib.DataNoteId, len(notes_rx))
	for idx, rx := range notes_rx {
		note_ids[idx] = rx.Id
		notes[idx].Id = rx.Id
		notes[idx].Data = rx.Data
		notes[idx].Creator = rx.Creator
		notes[idx].Visibility = rx.Visibility
	}

	query_ts :=
		`SELECT DISTINCT ON (_id) 
		_id, timestamp 
		FROM data_note_timestamp_
		WHERE _id=ANY($1)
		ORDER BY _id, _data_revision DESC`
	rows, _ = s.db.Conn.Query(s.ctx, query_ts, note_ids)
	ts_rx, err := pgx.CollectRows(rows, pgx.RowToStructByName[rxTimestamp])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", id,
		).Error("could not get data note timestamps")
		return nil, err
	}
	if len(ts_rx) != len(notes) {
		s.logger.With(
			"notes", len(notes),
			"timestamps", len(ts_rx),
		).Error("invalid data note timestamp")
		return nil, fmt.Errorf("invalid query response")
	}

	query_content :=
		`SELECT DISTINCT ON (_id) 
		_id, content 
		FROM data_note_content_
		WHERE _id=ANY($1)
		ORDER BY _id, _data_revision DESC`
	rows, _ = s.db.Conn.Query(s.ctx, query_content, note_ids)
	content_rx, err := pgx.CollectRows(rows, pgx.RowToStructByName[rxContent])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", id,
		).Error("could not get data note content")
		return nil, err
	}
	if len(content_rx) != len(notes) {
		s.logger.With(
			"notes", len(notes),
			"content", len(content_rx),
		).Error("invalid data note content")
		return nil, fmt.Errorf("invalid query response")
	}

	for idx, note := range notes {
		idx_timestamp := slices.IndexFunc(ts_rx, func(rx rxTimestamp) bool {
			return rx.Id == note.Id
		})
		if idx_timestamp < 0 {
			s.logger.With(
				"note", note,
				"timestamps", ts_rx,
			).Error("invalid data note timestamp")
			return nil, fmt.Errorf("invalid query response")
		}

		idx_content := slices.IndexFunc(content_rx, func(rx rxContent) bool {
			return rx.Id == note.Id
		})
		if idx_content < 0 {
			s.logger.With(
				"note", note,
				"content", content_rx,
			).Error("invalid data note content")
			return nil, fmt.Errorf("invalid query response")
		}

		notes[idx].Timestamp = ts_rx[idx_timestamp].Timestamp
		notes[idx].Content = content_rx[idx_content].Content
	}

	return notes, nil
}

// Get user permissions for data.
func (s *DataService) DataUserPermissions(
	user lib.UserId,
	data lib.DataId,
) ([]DataPermission, error) {
	query :=
		`SELECT _permission FROM data_user_permission_ 
		WHERE _data=$1 AND _user=$2`
	rows, _ := s.db.Conn.Query(s.ctx, query, data, user)
	permissions, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataPermission])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
			"user", user,
		).Error("could not get data user permissions")
		return nil, err
	}

	return permissions, nil
}

// Get user permissions for each data.
// If no permissions for a data are found, its id is excluded as a key in the return value.
func (s *DataService) DataUserPermissionMany(
	user lib.UserId,
	data []lib.DataId,
) (map[lib.DataId][]DataPermission, error) {
	type permissionRx struct {
		Data       lib.DataId     `db:"_data"`
		Permission DataPermission `db:"_permission"`
	}

	query :=
		`SELECT _data, _permission FROM data_user_permission_ 
		WHERE _data=ANY($1) AND _user=$2`
	rows, _ := s.db.Conn.Query(s.ctx, query, data, user)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[permissionRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
			"user", user,
		).Error("could not get data user permissions")
		return nil, err
	}

	permissions := make(map[lib.DataId][]DataPermission)
	for _, rx := range rxs {
		data_perms, ok := permissions[rx.Data]
		if ok {
			permissions[rx.Data] = append(data_perms, rx.Permission)

		} else {
			permissions[rx.Data] = []DataPermission{rx.Permission}
		}
	}

	return permissions, nil
}

type ProjectDataWithMembership struct {
	Data              DataRx
	MembershipCreator lib.UserId
	ProjectLabel      *string
}

func (s *DataService) ProjectDataAll(project lib.ProjectId) ([]ProjectDataWithMembership, error) {
	type dataMembership struct {
		Data    lib.DataId `db:"_data"`
		Creator lib.UserId `db:"_creator"`
		Label   *string    `db:"label"`
	}

	query :=
		`SELECT _data, _creator, label FROM project_data_membership_
		WHERE _project=$1`
	rows, _ := s.db.Conn.Query(s.ctx, query, project)
	memberships, err := pgx.CollectRows(rows, pgx.RowToStructByName[dataMembership])
	if err != nil {
		s.logger.With(
			"error", err,
			"project", project,
		).Error("could not get project data memberships")
		return nil, err
	}

	data_ids := make([]lib.DataId, len(memberships))
	for idx, mem := range memberships {
		data_ids[idx] = mem.Data
	}
	data, err := s.DataByIds(data_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"project", project,
		).Error("could not get project data")
		return nil, err
	}

	info := make([]ProjectDataWithMembership, len(memberships))
	for idx, mem := range memberships {
		data_idx := slices.IndexFunc(data, func(d DataRx) bool {
			return d.Id == mem.Data
		})
		if data_idx < 0 {
			panic("data not found")
		}

		info[idx].Data = data[data_idx]
		info[idx].MembershipCreator = mem.Creator
		info[idx].ProjectLabel = mem.Label
	}

	return info, nil
}

type DataCreatorType string

const (
	DataCreatorTypeUser      DataCreatorType = "user"
	DataCreatorTypeTransform DataCreatorType = "transform"
)

type DataNoteRx struct {
	Id         lib.DataNoteId `db:"_id"`
	Data       lib.DataId     `db:"_data"`
	Creator    lib.UserId     `db:"_creator"`
	Visibility Visibility     `db:"visibility"`
}

type DataNoteTimestampRx struct {
	Id           lib.DataNoteId `db:"_id"`
	DataRevision lib.RevisionId `db:"_data_revision"`
	Creator      lib.UserId     `db:"_creator"`
	Timestamp    time.Time      `db:"timestamp"`
}

type DataNoteContentRx struct {
	Id           lib.DataNoteId `db:"_id"`
	DataRevision lib.RevisionId `db:"_data_revision"`
	Creator      lib.UserId     `db:"_creator"`
	Content      string         `db:"content"`
}

type DataNote struct {
	Id         lib.DataNoteId
	Data       lib.DataId
	Creator    lib.UserId
	Visibility Visibility
	Timestamp  time.Time
	Content    string
}

type DataNoteCreate struct {
	Visibility Visibility
	Timestamp  time.Time
	Content    string
}

type DataCreate struct {
	Type       lib.DataTypeId
	Creator    DataCreatorUser
	Timestamp  time.Time
	Visibility Visibility
	Properties []Property
	Notes      []DataNoteCreate
	Values     DataCreateValues
}

// Values is only valid if storage is table.
// Sources is only valid if storage` is files.
type DataCreateValues struct {
	Storage DataStorage
	Values  map[string]any
	Sources map[lib.DataTypeSourceId]DataCreateValuesSources
}

type DataCreateValuesSources struct {
	Cardinality DataSourceCardinality
	Source      SourceFileInfo
	Sources     []SourceFileInfo
}

// Create data.
// All-or-nothing transaction.
func (s *DataService) DataCreate(
	data []DataCreate,
	owner lib.UserId,
) ([]lib.DataId, error) {
	if len(data) == 0 {
		return []lib.DataId{}, nil
	}

	data_type_ids := make([]lib.DataTypeId, 0, len(data))
	for _, datum := range data {
		if !slices.Contains(data_type_ids, datum.Type) {
			data_type_ids = append(data_type_ids, datum.Type)
		}
	}
	data_types, err := s.DataTypesById(data_type_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"data types", data_type_ids,
		).Error("could not get data types")
		return nil, err
	}

	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not begin transaction")
		return nil, err
	}
	defer tx.Rollback(s.ctx)

	data_rids, err := s.dataInsert(tx, data)
	if err != nil {
		return nil, err
	}
	data_ids := make([]lib.DataId, len(data_rids))
	for idx, rid := range data_rids {
		data_ids[idx] = rid.Id
	}

	err = s.dataCreatePermissions(tx, data_ids, owner)
	if err != nil {
		return nil, err
	}

	err = s.dataCreateCreatorUser(tx, data, data_ids)
	if err != nil {
		return nil, err
	}

	err = s.dataCreateProperties(tx, data, data_rids)
	if err != nil {
		return nil, err
	}

	_, err = s.dataCreateNotes(tx, data, data_rids)
	if err != nil {
		return nil, err
	}

	for idx, datum := range data {
		data_type_idx := slices.IndexFunc(data_types, func(dtype DataType) bool {
			switch dtype.DataStorage() {
			case DataStorageFiles:
				dt := dtype.(DataTypeFiles)
				return dt.Id == datum.Type
			case DataStorageTable:
				dt := dtype.(DataTypeTable)
				return dt.Id == datum.Type
			default:
				panic("unexpected service.DataStorage")
			}
		})
		if data_type_idx < 0 {
			panic("invalid data type")
		}

		err = s.dataCreateValues(tx, datum, data_ids[idx], data_types[data_type_idx])
		if err != nil {
			return nil, err
		}
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not create data")
		return nil, err
	}

	return data_ids, nil
}

func (s *DataService) dataCreateValues(
	tx pgx.Tx,
	data DataCreate,
	id lib.DataId,
	data_type DataType,
) error {
	switch data_type.DataStorage() {
	case DataStorageFiles:
		_, err := s.dataCreateValuesFiles(tx, data, id)
		return err
	case DataStorageTable:
		dt := data_type.(DataTypeTable)
		return s.dataCreateValuesTable(tx, data, id, dt)
	default:
		panic("unexpected service.DataStorage")
	}
}

func (s *DataService) dataCreateValuesTable(
	tx pgx.Tx,
	data DataCreate,
	id lib.DataId,
	data_type DataTypeTable,
) error {
	if data.Values.Storage != DataStorageTable {
		panic("values must be table stored")
	}

	schema, valid, err := s.DataSchemaById(data_type.Schema)
	if err != nil {
		s.logger.With(
			"error", err,
			"schema", data_type.Schema,
		).Error("could not get data schema")
		return err
	}
	if !valid {
		s.logger.With(
			"schema", data_type.Schema,
		).Error("data schema not found")
		return fmt.Errorf("data schema not found")
	}

	field_labels := make([]string, len(schema.Fields))
	for idx, field := range schema.Fields {
		field_labels[idx] = field.Label
	}
	var values_query strings.Builder
	fmt.Fprintf(
		&values_query,
		`INSERT INTO %s (_data, %s) VALUES ($1`,
		DataStorageTableNameFromSchemaId(data_type.Schema),
		strings.Join(field_labels, ", "),
	)
	args := make([]any, len(schema.Fields)+1)
	args[0] = id
	for idx, field := range schema.Fields {
		idx_arg := idx + 1
		fmt.Fprintf(&values_query, ", $%d", idx_arg+1)
		args[idx_arg] = data.Values.Values[field.Label]
	}
	values_query.WriteString(")")
	_, err = tx.Exec(s.ctx, values_query.String(), args...)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not store data values")
		return err
	}

	return nil
}

func (s *DataService) dataCreateValuesFiles(
	tx pgx.Tx,
	data DataCreate,
	data_id lib.DataId,
) ([]lib.DataSourceId, error) {
	if data.Values.Storage != DataStorageFiles {
		panic("invalid data storage")
	}

	sources := data.Values.Sources
	if len(sources) == 0 {
		return nil, fmt.Errorf("sources are empty")
	}

	const ArgsOffset = 1
	const ArgsPerRowSingle = 2
	const ArgsPerRowMultiple = 3
	args_count := ArgsOffset
	for _, srcs := range sources {
		args_count += 1
		switch srcs.Cardinality {
		case DataSourceCardinalitySingle:
			args_count += ArgsPerRowSingle
		case DataSourceCardinalityMultiple:
			args_count += ArgsPerRowMultiple * len(srcs.Sources)
		default:
			panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", srcs.Cardinality))
		}
	}

	args := make([]any, args_count)
	args[0] = data_id
	args_idx := ArgsOffset
	var query strings.Builder
	query.WriteString(
		`INSERT INTO data_source_ (_data, _source, _path, _filename, index, label) VALUES `,
	)
	for source_id, srcs := range sources {
		if args_idx > ArgsOffset {
			query.WriteString(", ")
		}

		source_idx := args_idx
		args[source_idx] = source_id
		args_idx += 1
		switch srcs.Cardinality {
		case DataSourceCardinalitySingle:
			path_idx := args_idx
			label_idx := path_idx + 1

			fmt.Fprintf(
				&query,
				"($1, $%d, $%d, $%d, 0, $%d)",
				source_idx+1,
				path_idx+1,
				label_idx+1,
				label_idx+1,
			)

			args[path_idx] = srcs.Source.Path
			args[label_idx] = srcs.Source.Filename
			args_idx += ArgsPerRowSingle
		case DataSourceCardinalityMultiple:
			for src_idx, src := range srcs.Sources {
				if src_idx > 0 {
					query.WriteString(", ")
				}

				path_idx := args_idx
				label_idx := path_idx + 1
				index_idx := label_idx + 1

				fmt.Fprintf(
					&query,
					"($1, $%d, $%d, $%d, $%d, $%d)",
					source_idx+1,
					path_idx+1,
					label_idx+1,
					index_idx+1,
					label_idx+1,
				)

				args[path_idx] = src.Path
				args[label_idx] = src.Filename
				args[index_idx] = src_idx
				args_idx += ArgsPerRowMultiple
			}
		default:
			panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", srcs.Cardinality))
		}
	}
	query.WriteString(" RETURNING _id")

	rows, _ := tx.Query(s.ctx, query.String(), args...)
	ids, err := pgx.CollectRows(rows, pgx.RowTo[lib.DataSourceId])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
			"query", query.String(),
		).Error("could not create data sources")
		return nil, err
	}

	return ids, nil
}

func (s *DataService) ValidateValuesAsSchema(schema DataSchema, values map[string]any) error {
	switch schema.Cardinality {
	case DataSchemaCardinalitySingle:
		for _, field := range schema.Fields {
			_, exists := values[field.Label]
			if !exists && field.Required {
				return fmt.Errorf("required field %s missing", field.Label)
			}
		}

		return nil
	case DataSchemaCardinalityMultiple:
		for _, field := range schema.Fields {
			f_values, exists := values[field.Label]
			if !exists {
				if field.Required {
					return fmt.Errorf("required field %s missing", field.Label)
				} else {
					continue
				}
			}

			f_values_arr := f_values.([]any)
			if !field.Nullable {
				if slices.Contains(f_values_arr, nil) {
					return fmt.Errorf(
						"null value found in non-nullable field %s",
						field.Label,
					)
				}
			}
		}

		return nil
	}

	panic("unreachable")
}

func (s *DataService) ValidateValuesAsSources(
	sources []DataTypeFilesSourceRx,
	values map[lib.DataTypeSourceId]DataCreateValuesSources,
) error {
	for _, src := range sources {
		value, exists := values[src.Id]
		if src.Cardinality != value.Cardinality {
			return fmt.Errorf("invalid cardinality for `%s`", src.Label)
		}
		if src.Required && !exists {
			return fmt.Errorf("`%s` not found", src.Label)
		}

		switch src.Cardinality {
		case DataSourceCardinalityMultiple:
			if src.Required {
				if len(value.Sources) == 0 {
					return fmt.Errorf("`%s` not found", src.Label)
				}
			}

			for _, path := range value.Sources {
				valid, err := fileMatchesMediaTypes(path.Filename, src.MediaTypes)
				if err != nil {
					panic(fmt.Sprintf("invalid media type in `%s`", src.MediaTypes))
				}
				if !valid {
					return fmt.Errorf(
						"`%s` does not match media type filter of `%s`",
						value.Source.Path,
						src.Label,
					)
				}
			}
		case DataSourceCardinalitySingle:
			valid, err := fileMatchesMediaTypes(value.Source.Filename, src.MediaTypes)
			if err != nil {
				panic(fmt.Sprintf("invalid media type in `%s`", src.MediaTypes))
			}
			if !valid {
				return fmt.Errorf(
					"`%s` does not match media type filter of `%s`",
					value.Source.Filename,
					src.Label,
				)
			}
		default:
			panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", src.Cardinality))
		}
	}

	return nil
}

func fileMatchesMediaTypes(file string, media_types []string) (bool, error) {
	if len(media_types) == 0 {
		return true, nil
	}

	ext := filepath.Ext(file)
	if ext == "" {
		return false, nil
	}

	for _, mtype := range media_types {
		m_matches, err := extensionIsValidForMediaType(ext, mtype)
		if err != nil {
			return false, err
		}

		if m_matches {
			return true, nil
		}
	}

	return false, nil
}

func extensionIsValidForMediaType(ext string, media_type string) (bool, error) {
	if ext == media_type {
		return true, nil
	}

	valid_exts, err := mime.ExtensionsByType(media_type)
	fmt.Printf("EXTENSIONS: %s", valid_exts)
	if err != nil {
		return false, err
	}

	for _, valid := range valid_exts {
		if ext == valid {
			return true, nil
		}
	}

	return false, nil
}

func (s *DataService) dataInsert(tx pgx.Tx, data []DataCreate) ([]IdRevision, error) {
	// TODO: Use Common Table Expression to insert all in one query
	// and ensure returned ids match insert order
	data_ids := make([]IdRevision, len(data))
	data_query :=
		`INSERT INTO data_ (_type, _creator_type, timestamp, visibility) 
		VALUES ($1, $2, $3, $4) RETURNING _id, _revision`
	for idx, datum := range data {
		err := tx.QueryRow(
			s.ctx,
			data_query,
			datum.Type,
			datum.Creator.Type(),
			datum.Timestamp,
			datum.Visibility,
		).Scan(&data_ids[idx].Id, &data_ids[idx].Revision)
		if err != nil {
			s.logger.With(
				"error", err,
				"data", datum,
			).Error("could not create data")
			return nil, err
		}
	}

	return data_ids, nil
}

func (s *DataService) dataCreatePermissions(
	tx pgx.Tx,
	data_ids []lib.DataId,
	owner lib.UserId,
) error {
	const argsOffset = 2

	args := make([]any, len(data_ids)+argsOffset)
	args[0] = owner
	args[1] = DataPermissionOwner
	var query strings.Builder
	query.WriteString(
		"INSERT INTO data_user_permission_ (_data, _user, _permission) VALUES ",
	)
	for idx, id := range data_ids {
		if idx > 0 {
			query.WriteString(", ")
		}

		fmt.Fprintf(&query, "($%d, $1, $2)", idx+argsOffset+1)
		args[idx+argsOffset] = id
	}

	_, err := tx.Exec(s.ctx, query.String(), args...)
	if err != nil {
		s.logger.With(
			"error", err,
			"query", query.String(),
			"args", args,
		).Error("could not create data user permissions")
		return err
	}

	return nil
}

type DataOriginWebClientRx struct {
	Data   lib.DataId
	Origin lib.DataOriginId
}

func (s *DataService) dataCreateCreatorUser(
	tx pgx.Tx,
	data []DataCreate,
	data_ids []lib.DataId,
) error {
	const FIELDS = 3
	const FIELDS_WEB_CLIENT = 2

	origin_web_client, valid, err := s.DataOriginByLabel(DATA_ORIGIN_WEB_CLIENT_LABEL)
	if err != nil || !valid {
		// NB: web client data origin should always exist
		// if not, something has gone wrong with the database state
		s.logger.With(
			"error", err,
		).Error("could not get web client data origin")
		return err
	}

	web_client_origins := make([]DataOriginWebClientRx, 0)
	var query strings.Builder
	args := make([]any, len(data_ids)*FIELDS)
	query.WriteString(
		`INSERT INTO data_creator_user_ (_data, _creator, _origin) VALUES `,
	)
	for idx, datum := range data {
		if idx > 0 {
			query.WriteString(", ")
		}

		idx_data := idx * FIELDS
		idx_creator := idx_data + 1
		idx_origin := idx_creator + 1
		fmt.Fprintf(
			&query,
			"($%d, $%d, $%d)",
			idx_data+1,
			idx_creator+1,
			idx_origin+1,
		)

		args[idx_data] = data_ids[idx]
		args[idx_creator] = datum.Creator.Id
		switch datum.Creator.OriginType {
		case UserOriginDirect:
			args[idx_origin] = datum.Creator.Origin
		case UserOriginWebClient:
			args[idx_origin] = origin_web_client.Id
			web_client_origins = append(web_client_origins, DataOriginWebClientRx{
				Data:   data_ids[idx],
				Origin: datum.Creator.Origin,
			})
		default:
			panic("unexpected service.UserOriginType")
		}
	}
	_, err = tx.Exec(
		s.ctx,
		query.String(),
		args...,
	)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not create data creator user")
		return err
	}

	if len(web_client_origins) > 0 {
		var query_web_client strings.Builder
		args_web_client := make([]any, len(data_ids)*FIELDS_WEB_CLIENT)
		query_web_client.WriteString(
			`INSERT INTO data_origin_web_client_ (_data, _origin) VALUES `,
		)
		for idx, origin := range web_client_origins {
			if idx > 0 {
				query.WriteString(", ")
			}

			idx_data := idx * FIELDS_WEB_CLIENT
			idx_origin := idx_data + 1
			fmt.Fprintf(
				&query_web_client,
				"($%d, $%d)",
				idx_data+1,
				idx_origin+1,
			)

			args_web_client[idx_data] = origin.Data
			args_web_client[idx_origin] = origin.Origin
		}
		_, err = tx.Exec(
			s.ctx,
			query_web_client.String(),
			args_web_client...,
		)
		if err != nil {
			s.logger.With(
				"error", err,
				"origins", web_client_origins,
			).Error("could not create web client origins")
			return err
		}
	}

	return nil
}

func (s *DataService) dataCreateProperties(tx pgx.Tx, data []DataCreate, data_ids []IdRevision) error {
	num_properties := 0
	for _, datum := range data {
		num_properties += len(datum.Properties)
	}
	if num_properties == 0 {
		return nil
	}

	const numFields = 5
	args := make([]any, num_properties*numFields)
	var query strings.Builder
	query.WriteString(
		"INSERT INTO data_property_ (_data, _data_revision, _key, _type, value) VALUES ",
	)
	idx := 0
	for ddx, datum := range data {
		for _, property := range datum.Properties {
			idx_data := idx * numFields
			idx_data_revision := idx_data + 1
			idx_key := idx_data_revision + 1
			idx_type := idx_key + 1
			idx_value := idx_type + 1

			value, err := json.Marshal(property.Value)
			if err != nil {
				s.logger.With(
					"error", err,
					"property", property,
				).Error("could not encode property as JSON")
				return err
			}

			args[idx_data] = data_ids[ddx].Id
			args[idx_data_revision] = data_ids[ddx].Revision
			args[idx_key] = property.Key
			args[idx_type] = property.Type
			args[idx_value] = value

			if idx > 0 {
				query.WriteString(", ")
			}
			fmt.Fprintf(
				&query,
				"($%d, $%d, $%d, $%d, $%d)",
				idx_data+1,
				idx_data_revision+1,
				idx_key+1,
				idx_type+1,
				idx_value+1,
			)

			idx += 1
		}
	}

	_, err := tx.Exec(s.ctx, query.String(), args...)
	if err != nil {
		s.logger.With(
			"error", err,
			"query", query.String(),
			"args", args,
		).Error("could not create data properties")
		return err
	}

	return nil
}

func (s *DataService) dataCreateNotes(
	tx pgx.Tx,
	data []DataCreate,
	data_rids []IdRevision,
) ([][]lib.DataNoteId, error) {
	data_ids := make([]lib.DataId, len(data_rids))
	for idx, rid := range data_rids {
		if slices.Contains(data_ids, rid.Id) {
			panic("duplicate data id")
		}
		data_ids[idx] = rid.Id
	}

	const numFieldsRid = 1
	const numFieldsTimestamp = 3
	const numFieldsContent = 3
	num_notes := 0
	num_args_timestamp := len(data) * numFieldsRid
	num_args_content := len(data) * numFieldsRid
	created := make([][]lib.DataNoteId, len(data))
	for idx, datum := range data {
		notes_count := len(datum.Notes)
		num_notes += notes_count
		num_args_timestamp += numFieldsTimestamp * notes_count
		num_args_content += numFieldsContent * notes_count

		created[idx] = make([]lib.DataNoteId, notes_count)
	}
	if num_notes == 0 {
		return created, nil
	}

	const numFieldsBase = 3
	args_base := make([]any, num_notes*numFieldsBase)
	var query_base strings.Builder
	query_base.WriteString(
		`INSERT INTO data_note_ (_data, _creator, visibility) VALUES `,
	)
	for ddx, datum := range data {
		idx := 0
		for _, note := range datum.Notes {
			idx_data := idx * numFieldsBase
			idx_creator := idx_data + 1
			idx_visibility := idx_creator + 1

			args_base[idx_data] = data_ids[ddx]
			args_base[idx_creator] = datum.Creator.Id
			args_base[idx_visibility] = note.Visibility

			if idx > 0 {
				query_base.WriteString(", ")
			}
			fmt.Fprintf(
				&query_base,
				"($%d, $%d, $%d)",
				idx_data+1,
				idx_creator+1,
				idx_visibility+1,
			)

			idx += 1
		}
	}
	query_base.WriteString(" RETURNING _id, _data, _creator, visibility")

	rows, _ := tx.Query(s.ctx, query_base.String(), args_base...)
	notes_base_rx, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataNoteRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"query", query_base.String(),
			"args", args_base,
		).Error("could not create data notes base")
		return nil, err
	}

	for _, rx := range notes_base_rx {
		idx := slices.IndexFunc(data_rids, func(rid IdRevision) bool {
			return rid.Id == rx.Data
		})
		if idx < 0 {
			panic("invalid data id")
		}

		assigned := false
		for ndx, note := range data[idx].Notes {
			if !created[idx][ndx].IsNil() {
				continue
			}
			if note.Visibility != rx.Visibility {
				continue
			}

			created[idx][ndx] = rx.Id
			assigned = true
			break
		}
		if !assigned {
			s.logger.With(
				"note", rx,
				"notes", data[idx].Notes,
				"created", created,
			).Error("invalid note")
			panic("invalid note")
		}
	}

	args_timestamp := make([]any, num_args_timestamp)
	args_content := make([]any, num_args_content)
	var query_timestamp strings.Builder
	var query_content strings.Builder
	query_timestamp.WriteString(
		"INSERT INTO data_note_timestamp_ (_id, _data_revision, _creator, timestamp) VALUES ",
	)
	query_content.WriteString(
		"INSERT INTO data_note_content_ (_id, _data_revision, _creator, content) VALUES ",
	)
	idx_args_timestamp := 0
	idx_args_content := 0
	for idx, datum := range data {
		idx_ts_rev := idx_args_timestamp
		idx_args_timestamp += 1

		idx_content_rev := idx_args_content
		idx_args_content += 1

		rid := data_rids[idx]
		args_timestamp[idx_ts_rev] = rid.Revision
		args_content[idx_content_rev] = rid.Revision
		for ndx, note := range datum.Notes {
			is_first_note := idx+ndx == 0
			if !is_first_note {
				query_timestamp.WriteString(", ")
			}
			if !is_first_note {
				query_content.WriteString(", ")
			}

			idx_ts_note := idx_args_timestamp
			idx_ts_creator := idx_ts_note + 1
			idx_ts_timestamp := idx_ts_creator + 1
			idx_args_timestamp += 3
			args_timestamp[idx_ts_note] = created[idx][ndx]
			args_timestamp[idx_ts_creator] = datum.Creator.Id
			args_timestamp[idx_ts_timestamp] = note.Timestamp

			idx_content_note := idx_args_content
			idx_content_creator := idx_content_note + 1
			idx_content_content := idx_content_creator + 1
			idx_args_content += 3
			args_content[idx_content_note] = created[idx][ndx]
			args_content[idx_content_creator] = datum.Creator.Id
			args_content[idx_content_content] = note.Content

			fmt.Fprintf(
				&query_timestamp,
				"($%d, $%d, $%d, $%d)",
				idx_ts_note+1,
				idx_ts_rev+1,
				idx_ts_creator+1,
				idx_ts_timestamp+1,
			)
			fmt.Fprintf(
				&query_content,
				"($%d, $%d, $%d, $%d)",
				idx_content_note+1,
				idx_content_rev+1,
				idx_content_creator+1,
				idx_content_content+1,
			)
		}
	}

	_, err = tx.Exec(s.ctx, query_timestamp.String(), args_timestamp...)
	if err != nil {
		s.logger.With(
			"error", err,
			"query", query_timestamp.String(),
			"args", args_timestamp,
		).Error("could not create data notes timestamps")
		return nil, err
	}
	_, err = tx.Exec(s.ctx, query_content.String(), args_content...)
	if err != nil {
		s.logger.With(
			"error", err,
			"query", query_content.String(),
			"args", args_content,
		).Error("could not create data notes content")
		return nil, err
	}

	return created, nil
}

type DataRxUpdate struct {
	Visibility Visibility
}

// Update base fields of a data.
func (s *DataService) dataUpdate(db dbtx, data lib.DataId, update DataRxUpdate) error {
	query := "UPDATE data_ SET visibility=$2 WHERE _id=$1"
	_, err := db.Exec(s.ctx, query, data, update.Visibility)
	if err != nil {
		s.logger.With(
			"error", err,
			"update", update,
		).Error("could not update data")
		return err
	}

	return nil
}

// Update base fields of a data.
func (s *DataService) DataUpdate(data lib.DataId, update DataRxUpdate) error {
	return s.dataUpdate(s.db.Conn, data, update)
}

// Lock a data record by id.
// Used before an update.
// Return value of (true, true, nil) indicates the lock was successfully acquired.
// Return value of (false, true, nil) indicates the lock was already held.
// Return value of (*, false, nil) indicates the record does not exist.
// Return value of (*, *, err) indicates an error occured while acquiring the lock.
func (s *DataService) DataLock(tx pgx.Tx, id lib.DataId) (bool, bool, error) {
	var _id lib.DataId
	query :=
		`SELECT _id FROM data_
		WHERE _id=$1 FOR UPDATE NOWAIT`
	err := tx.QueryRow(s.ctx, query, id).Scan(&_id)
	if err != nil {
		s.logger.With(
			"error", err,
		).Info("could not lock record")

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

func (s *DataService) DataSetRevision(tx pgx.Tx, id lib.DataId, revision lib.RevisionId) error {
	query :=
		`UPDATE data_ SET _revision=$2
		WHERE _id=$1`
	_, err := tx.Exec(s.ctx, query, id, revision)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not update data revision")
		return err
	}

	return nil
}

type DataResourcesPatchResult struct {
	Revision     lib.RevisionId
	NotesCreated []lib.DataNoteId
}

type DataProjectMembershipPatch struct {
	Project         lib.ProjectId
	Label           *string
	IncludeChildren bool
}

// All or none update of data resources.
func (s *DataService) DataResourcesPatch(
	data lib.DataId,
	user lib.UserId,
	visibility *Visibility,
	properties_remove []string,
	properties_create []Property,
	properties_value_update []PropertyValueUpdate,
	notesCreate []DataNoteCreate,
	project_memberships []DataProjectMembershipPatch,
) (DataResourcesPatchResult, error) {
	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not begin db transaction")
		return DataResourcesPatchResult{}, err
	}
	defer tx.Rollback(s.ctx)

	lock, found, err := s.DataLock(tx, data)
	if err != nil {
		return DataResourcesPatchResult{}, nil
	}
	if !found {
		return DataResourcesPatchResult{}, &RecordNotFoundError{}
	}
	if !lock {
		return DataResourcesPatchResult{}, &RecordLockError{}
	}

	if visibility != nil {
		err = s.dataUpdate(tx, data, DataRxUpdate{Visibility: *visibility})
		if err != nil {
			return DataResourcesPatchResult{}, err
		}
	}

	rx, ok, err := s.DataById(data)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get data")
		return DataResourcesPatchResult{}, err
	}
	if !ok {
		return DataResourcesPatchResult{}, RecordLockError{}
	}

	revision := lib.NextRevision(rx.Revision)
	update_revision := false
	properties_updated, err := s.dataPropertiesUpdate(
		tx,
		data,
		revision,
		properties_remove,
		properties_create,
		properties_value_update,
	)
	if err != nil {
		return DataResourcesPatchResult{}, err
	}
	if properties_updated {
		update_revision = true
	}

	note_ids, err := s.dataNotesCreate(tx, data, user, notesCreate)
	if err != nil {
		return DataResourcesPatchResult{}, err
	}

	children := make([]lib.DataId, 0)
	get_children := false
	for _, membership := range project_memberships {
		if membership.IncludeChildren {
			get_children = true
			break
		}
	}
	if get_children {
		children, err = s.DataChildren(data)
		if err != nil {
			return DataResourcesPatchResult{}, err
		}
	}

	data_count := 1 + len(children)
	memberships := make([]DataProjectMembershipRx, len(project_memberships)*data_count)
	for idx, membership := range project_memberships {
		mdx := idx * data_count
		memberships[mdx] = DataProjectMembershipRx{
			Project: membership.Project,
			Data:    data,
			Creator: user,
			Label:   membership.Label,
		}
		for _, child := range children {
			mdx += 1
			memberships[mdx] = DataProjectMembershipRx{
				Project: membership.Project,
				Data:    child,
				Creator: user,
				Label:   membership.Label,
			}
		}

	}
	err = s.DataProjectMembershipCreateMany(tx, memberships)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not create project memberships")
		return DataResourcesPatchResult{}, err
	}

	if update_revision {
		err = s.DataSetRevision(tx, data, revision)
		if err != nil {
			return DataResourcesPatchResult{}, err
		}
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not commit transaction")
		return DataResourcesPatchResult{}, err
	}

	result := DataResourcesPatchResult{
		Revision:     revision,
		NotesCreated: note_ids,
	}
	return result, nil
}

func (s *DataService) DataPropertiesRemove(id lib.DataId, keys []string) error {
	if len(keys) == 0 {
		return nil
	}

	query := "DELETE FROM data_property_ WHERE _data=$1 AND _key=ANY($2)"
	_, err := s.db.Conn.Exec(s.ctx, query, id, keys)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", id,
			"keys", keys,
		).Error("could not remove data properties")
		return err
	}

	return nil
}

func (s *DataService) DataPropertiesCreate(id lib.DataId, properties []Property) error {
	if len(properties) == 0 {
		return nil
	}

	const fieldsPerValue = 3
	const argsOffset = 1
	var query strings.Builder
	query.WriteString("INSERT INTO data_property_ (_data, _key, _type, value) VALUES ")
	args := make([]any, argsOffset+len(properties)*fieldsPerValue)
	args[0] = id
	for idx, property := range properties {
		if idx > 0 {
			query.WriteString(", ")
		}

		idx_key := idx*fieldsPerValue + argsOffset
		idx_type := idx_key + 1
		idx_value := idx_type + 1

		fmt.Fprintf(&query, "($1, $%d, $%d, $%d)",
			idx_key+1,
			idx_type+1,
			idx_value+1,
		)

		value, err := json.Marshal(property.Value)
		if err != nil {
			s.logger.With(
				"error", err,
				"property", property,
			).Error("could not encode property as JSON")
			return err
		}

		args[idx_key] = property.Key
		args[idx_type] = property.Type
		args[idx_value] = value
	}

	_, err := s.db.Conn.Exec(s.ctx, query.String(), args...)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", id,
			"properties", properties,
		).Error("could not create data properties")
		return err
	}

	return nil
}

type PropertyValueUpdate struct {
	Key   string
	Value any
}

func (s *DataService) DataPropertyValuesUpdate(
	id lib.DataId,
	updates []PropertyValueUpdate,
) error {
	if len(updates) == 0 {
		return nil
	}

	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not begin db transaction")
		return err
	}
	defer tx.Rollback(s.ctx)

	for _, property := range updates {
		value, err := json.Marshal(property.Value)
		if err != nil {
			s.logger.With(
				"error", err,
				"property", property,
			).Error("could not encode property as JSON")
			return err
		}

		query := "UPDATE data_property_ SET value=$3 WHERE _data=$1 AND _key=$2"
		_, err = tx.Exec(s.ctx, query, id, property.Key, value)
		if err != nil {
			s.logger.With(
				"error", err,
				"data", id,
				"update", property,
			).Error("could not update data property value")
			return err
		}
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", id,
			"updates", updates,
		).Error("could not commit transaction")
		return err
	}

	return nil
}

// Updates data properties.
// All or nothing.
// Returns if an update occured or not.
//
// Order of operations:
// 1. Remove
// 2. Create
// 3. Update
func (s *DataService) dataPropertiesUpdate(
	tx pgx.Tx,
	data lib.DataId,
	revision lib.RevisionId,
	remove []string,
	create []Property,
	values_update []PropertyValueUpdate,
) (bool, error) {
	if len(remove)+len(create)+len(values_update) == 0 {
		return false, nil
	}

	err := s.dataPropertiesUpdateRemove(tx, data, revision, remove)
	if err != nil {
		return false, err
	}

	err = s.dataPropertiesUpdateCreate(tx, data, revision, create)
	if err != nil {
		return false, err
	}

	err = s.dataPropertiesUpdateValues(tx, data, revision, values_update)
	if err != nil {
		return false, err
	}

	return true, nil
}

// Updates data properties.
// All or nothing.
//
// Order of operations:
// 1. Remove
// 2. Create
// 3. Update
func (s *DataService) DataPropertiesUpdate(
	data lib.DataId,
	remove []string,
	create []Property,
	update []PropertyValueUpdate,
) error {
	if len(remove)+len(create)+len(update) == 0 {
		return nil
	}

	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not begin db transaction")
		return err
	}
	defer tx.Rollback(s.ctx)

	lock, found, err := s.DataLock(tx, data)
	if err != nil {
		return nil
	}
	if !found {
		return &RecordNotFoundError{}
	}
	if !lock {
		return &RecordLockError{}
	}

	rx, ok, err := s.DataById(data)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get data")
		return err
	}
	if !ok {
		return RecordLockError{}
	}

	revision := lib.NextRevision(rx.Revision)
	update_revision := false
	properties_updated, err := s.dataPropertiesUpdate(tx, data, revision, remove, create, update)
	if err != nil {
		return err
	}
	if properties_updated {
		update_revision = true
	}

	if update_revision {
		err = s.DataSetRevision(tx, data, revision)
		if err != nil {
			return err
		}
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not commit transaction")
		return err
	}

	return nil
}

func (s *DataService) dataPropertiesUpdateRemove(
	tx pgx.Tx,
	id lib.DataId,
	revision lib.RevisionId,
	keys []string,
) error {
	if len(keys) == 0 {
		return nil
	}

	const argsOffset = 2
	args := make([]any, len(keys)+argsOffset)
	args[0] = id
	args[1] = revision
	var query strings.Builder
	query.WriteString(
		"INSERT INTO data_property_remove_ (_data, _data_revision, _key) VALUES ",
	)
	for idx, key := range keys {
		if idx > 0 {
			query.WriteString(", ")
		}

		idx_key := idx + argsOffset
		args[idx_key] = key
		fmt.Fprintf(
			&query,
			"($1, $2, $%d)",
			idx_key+1,
		)
	}
	_, err := tx.Exec(s.ctx, query.String(), id, keys)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", id,
			"keys", keys,
		).Error("could not remove data properties")
		return err
	}

	return nil
}

func (s *DataService) dataPropertiesUpdateCreate(
	tx pgx.Tx,
	id lib.DataId,
	revision lib.RevisionId,
	properties []Property,
) error {
	if len(properties) == 0 {
		return nil
	}

	const fieldsPerValue = 3
	const argsOffset = 2
	var query strings.Builder
	query.WriteString(
		"INSERT INTO data_property_ (_data, _data_revision, _key, _type, value) VALUES ",
	)
	args := make([]any, argsOffset+len(properties)*fieldsPerValue)
	args[0] = id
	args[1] = revision
	for idx, property := range properties {
		if idx > 0 {
			query.WriteString(", ")
		}

		idx_key := idx*fieldsPerValue + argsOffset
		idx_type := idx_key + 1
		idx_value := idx_type + 1

		fmt.Fprintf(&query, "($1, $2, $%d, $%d, $%d)",
			idx_key+1,
			idx_type+1,
			idx_value+1,
		)

		value, err := json.Marshal(property.Value)
		if err != nil {
			s.logger.With(
				"error", err,
				"property", property,
			).Error("could not encode property as JSON")
			return err
		}

		args[idx_key] = property.Key
		args[idx_type] = property.Type
		args[idx_value] = value
	}

	_, err := tx.Exec(s.ctx, query.String(), args...)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", id,
			"properties", properties,
		).Error("could not create data properties")
		return err
	}

	return nil
}

func (s *DataService) dataPropertiesUpdateValues(
	tx pgx.Tx,
	id lib.DataId,
	revision lib.RevisionId,
	updates []PropertyValueUpdate,
) error {
	if len(updates) == 0 {
		return nil
	}

	const fieldsPerValue = 3
	const argsOffset = 2
	var query strings.Builder
	query.WriteString(
		"INSERT INTO data_property_ (_data, _data_revision, _key, _type, value) VALUES ",
	)
	args := make([]any, argsOffset+len(updates)*fieldsPerValue)
	args[0] = id
	args[1] = revision
	for idx, update := range updates {
		if idx > 0 {
			query.WriteString(", ")
		}

		idx_key := idx*fieldsPerValue + argsOffset
		idx_type := idx_key + 1
		idx_value := idx_type + 1

		fmt.Fprintf(&query, "($1, $2, $%d, $%d, $%d)",
			idx_key+1,
			idx_type+1,
			idx_value+1,
		)

		value, err := json.Marshal(update.Value)
		if err != nil {
			s.logger.With(
				"error", err,
				"property", update,
			).Error("could not encode property as JSON")
			return err
		}

		args[idx_key] = update.Key
		args[idx_value] = value
	}

	_, err := tx.Exec(s.ctx, query.String(), args...)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", id,
			"updates", updates,
		).Error("could not create data properties")
		return err
	}

	return nil
}

// All or nothing
func (s *DataService) dataNotesCreate(
	db dbtx,
	data lib.DataId,
	creator lib.UserId,
	notes []DataNoteCreate,
) ([]lib.DataNoteId, error) {
	if len(notes) == 0 {
		return []lib.DataNoteId{}, nil
	}

	const argsOffset = 2
	const fieldsPerValue = 3
	args := make([]any, argsOffset+len(notes)*fieldsPerValue)
	args[0] = data
	args[1] = creator
	var query strings.Builder
	query.WriteString("INSERT INTO data_note_ (_data, _creator, timestamp, visibility, content) VALUES ")
	for idx, note := range notes {
		if idx > 0 {
			query.WriteString(", ")
		}

		idx_timestamp := argsOffset + idx*fieldsPerValue
		idx_visibility := idx_timestamp + 1
		idx_content := idx_visibility + 1

		args[idx_timestamp] = note.Timestamp
		args[idx_visibility] = note.Visibility
		args[idx_content] = note.Content

		fmt.Fprintf(
			&query,
			"($1, $2, $%d, $%d, $%d)",
			idx_timestamp+1,
			idx_visibility+1,
			idx_content+1,
		)
	}
	query.WriteString(" RETURNING _id")

	rows, _ := db.Query(s.ctx, query.String(), args...)
	ids, err := pgx.CollectRows(rows, pgx.RowTo[lib.DataNoteId])
	if err != nil {
		s.logger.With(
			"error", err,
			"notes", notes,
		).Error("could not create data notes")
		return nil, err
	}

	return ids, nil
}

// All or nothing
func (s *DataService) DataNotesCreate(
	data lib.DataId,
	creator lib.UserId,
	notes []DataNoteCreate,
) ([]lib.DataNoteId, error) {
	return s.dataNotesCreate(s.db.Conn, data, creator, notes)
}

func (s *DataService) OrphanedDataOfUser(user lib.UserId) ([]DataRx, error) {
	query :=
		`SELECT 
			d._id as _id, 
			d._revision as _revision,
			d._type as _type, 
			d._creator_type as _creator_type, 
			d.timestamp as timestamp, 
			d.visibility as visibility 
		FROM data_ AS d
		WHERE NOT EXISTS (SELECT 1
			FROM project_data_membership_ AS m
			INNER JOIN project_user_permission_ AS p ON m._project=p._project
			WHERE m._data=d._id AND p._user=$1 AND (p._permission=$2 OR p._permission=$3)
		) AND EXISTS (SELECT 1
			FROM data_user_permission_ AS p
			WHERE p._data=d._id AND p._user=$1 AND p._permission=$4
		)`
	rows, _ := s.db.Conn.Query(
		s.ctx,
		query,
		user,
		ProjectPermissionOwner,
		ProjectPermissionDataCreate,
		DataPermissionOwner,
	)
	data, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"user", user,
		).Error("could not get orphaned data")
		return nil, err
	}

	return data, nil
}

type DataProjectResources struct {
	Project           Project
	MembershipCreator lib.UserId
	Label             *string
	Tags              []string
	Properties        []Property
	Notes             []ProjectDataNote
}

func (s *DataService) DataProjectsResources(data lib.DataId) ([]DataProjectResources, error) {
	memberships, err := s.DataProjectMemberships(data)
	if err != nil {
		return nil, err
	}

	project_ids := make([]lib.ProjectId, len(memberships))
	for idx, membership := range memberships {
		project_ids[idx] = membership.Project
	}
	projects, err := s.dataProjects(project_ids)
	if err != nil {
		return nil, err
	}

	tags, err := s.dataProjectTags(data)
	if err != nil {
		return nil, err
	}

	// properties, err := s.dataProjectProperties(data)
	// if err != nil {
	// 	return nil, err
	// }

	// notes, err := s.dataProjectNotes(data)
	// if err != nil {
	// 	return nil, err
	// }

	resources := make([]DataProjectResources, len(memberships))
	for idx, membership := range memberships {
		resources[idx].MembershipCreator = membership.Creator
		resources[idx].Label = membership.Label

		idx := slices.IndexFunc(projects, func(res Project) bool {
			return res.Id == membership.Project
		})
		if idx < 0 {
			s.logger.With(
				"project", membership.Project,
			).Error("project not found")
			panic("project not found")
		}
		resources[idx].Project = projects[idx]

		idx = slices.IndexFunc(tags, func(res projectTags) bool {
			return res.Project == membership.Project
		})
		if idx > -1 {
			resources[idx].Tags = tags[idx].Tags
		}

		// idx = slices.IndexFunc(properties, func(res projectProperties) bool {
		// 	return res.Project == membership.Project
		// })
		// if idx > -1 {
		// 	resources[idx].Properties = properties[idx].Properties
		// }

		// idx = slices.IndexFunc(notes, func(res projectNotes) bool {
		// 	return res.Project == membership.Project
		// })
		// if idx > -1 {
		// 	resources[idx].Notes = notes[idx].Notes
		// }
	}

	return resources, nil
}

type DataCreatorTransformInfo struct {
	Id          lib.DataTypeTransformId `db:"_id"`
	Label       string                  `db:"label"`
	Description string                  `db:"description"`
}

func (t DataCreatorTransformInfo) Type() DataCreatorType {
	return DataCreatorTypeTransform
}

type DataCreatorUserInfo struct {
	User   User
	Origin DataOriginRx
}

func (t DataCreatorUserInfo) Type() DataCreatorType {
	return DataCreatorTypeUser
}

// Returns `DataCreatorTransformInfo` or `DataCreatorUserInfo`.
func (s *DataService) DataCreator(data lib.DataId) (DataCreator, error) {
	var creator_type DataCreatorType
	query := "SELECT _creator_type FROM data_ WHERE _id=$1"
	err := s.db.Conn.QueryRow(s.ctx, query, data).Scan(&creator_type)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get data")
		return nil, err
	}

	switch creator_type {
	case DataCreatorTypeTransform:
		var creator DataCreatorTransformInfo
		query =
			`SELECT t._id as _id, t.label as label, t.description as description 
			FROM data_type_transform_ as t JOIN data_creator_transform_ as c ON t._id=c._creator
			WHERE c._data=$1`
		row, _ := s.db.Conn.Query(s.ctx, query, data)
		creator, err := pgx.CollectExactlyOneRow(row, pgx.RowToStructByName[DataCreatorTransformInfo])
		if err != nil {
			s.logger.With(
				"error", err,
				"data", data,
			).Error("could not get data creator transform")
			return nil, err
		}
		return creator, nil
	case DataCreatorTypeUser:
		var user_id lib.UserId
		var origin_id lib.DataOriginId
		query = "SELECT _creator, _origin FROM data_creator_user_ WHERE _data=$1"
		err := s.db.Conn.QueryRow(s.ctx, query, data).Scan(&user_id, &origin_id)
		if err != nil {
			s.logger.With(
				"error", err,
				"data", data,
			).Error("could not get data creator user")
			return nil, err
		}

		user, valid, err := s.user_service.UserById(user_id)
		if err != nil {
			s.logger.With(
				"error", err,
				"data", data,
				"user", user_id,
			).Error("could not get data creator user")
			return nil, err
		}
		if !valid {
			s.logger.With(
				"user", user_id,
			).Error("user not found")
			return nil, fmt.Errorf("user not found")
		}
		origin, valid, err := s.DataOriginRxById(origin_id)
		if err != nil || !valid {
			s.logger.With(
				"error", err,
				"data", data,
				"origin", origin_id,
			).Error("could not get data creator origin")
			return nil, err
		}

		creator := DataCreatorUserInfo{
			User:   user,
			Origin: origin,
		}
		return creator, nil
	default:
		panic(fmt.Sprintf("unexpected service.DataCreatorType: %#v", creator_type))
	}
}

type DataCreatorRxs struct {
	Users      []DataCreatorUserWithId
	Transforms []DataCreatorTransformRx
}

func (s *DataService) DataCreators(data []lib.DataId) (DataCreatorRxs, error) {
	type userCreator struct {
		Data            lib.DataId       `db:"_data"`
		Creator         lib.UserId       `db:"_creator"`
		Origin          lib.DataOriginId `db:"_origin"`
		OriginWebClient lib.DataOriginId `db:"_origin_webclient"`
	}
	query_user :=
		`SELECT c._data as _data, c._creator as _creator, c._origin as _origin, w._origin as _origin_webclient
		FROM data_creator_user_ AS c
		LEFT JOIN data_origin_web_client_ AS w ON w._data=c._data
		WHERE c._data=ANY($1)`
	rows, _ := s.db.Conn.Query(s.ctx, query_user, data)
	creator_users_rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[userCreator])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get data creator users")
		return DataCreatorRxs{}, err
	}

	creator_users := make([]DataCreatorUserWithId, len(creator_users_rxs))
	for idx, rx := range creator_users_rxs {
		origin_type := UserOriginTypeFromId(rx.Origin, s.app_ctx.OriginWebClient)
		var origin lib.DataOriginId
		switch origin_type {
		case UserOriginDirect:
			if !rx.OriginWebClient.IsNil() {
				panic("user created data has multiple origins")
			}
			origin = rx.Origin
		case UserOriginWebClient:
			origin = rx.OriginWebClient
		default:
			panic(fmt.Sprintf("unexpected service.UserOriginType: %#v", origin_type))
		}
		creator_users[idx] = DataCreatorUserWithId{
			Data:       rx.Data,
			Creator:    rx.Creator,
			OriginType: origin_type,
			Origin:     origin,
		}
	}

	query_transforms :=
		`SELECT _data, _creator, _revision FROM data_creator_transform_
		WHERE _data=ANY($1)`
	rows, _ = s.db.Conn.Query(s.ctx, query_transforms, data)
	creator_transforms, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataCreatorTransformRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get data creator transforms")
		return DataCreatorRxs{}, err
	}

	return DataCreatorRxs{
		Users:      creator_users,
		Transforms: creator_transforms,
	}, nil
}

type DataProjectMembershipRx struct {
	Project lib.ProjectId `db:"_project"`
	Data    lib.DataId    `db:"_data"`
	Creator lib.UserId    `db:"_creator"`
	Label   *string       `db:"label"`
}

// NB: Uses service context.
func (s *DataService) DataProjectMembershipCreateMany(tx dbtx, memberships []DataProjectMembershipRx) error {
	const fieldsPerRow = 4
	if len(memberships) == 0 {
		return nil
	}

	args := make([]any, fieldsPerRow*len(memberships))
	var query strings.Builder
	query.WriteString(
		"INSERT INTO project_data_membership_ (_project, _data, _creator, label) VALUES ",
	)
	for idx, membership := range memberships {
		if idx > 0 {
			query.WriteString(", ")
		}

		idx_project := idx * fieldsPerRow
		idx_data := idx_project + 1
		idx_creator := idx_data + 1
		idx_label := idx_creator + 1

		args[idx_project] = membership.Project
		args[idx_data] = membership.Data
		args[idx_creator] = membership.Creator
		args[idx_label] = membership.Label

		fmt.Fprintf(
			&query,
			"($%d, $%d, $%d, $%d)",
			idx_project+1,
			idx_data+1,
			idx_creator+1,
			idx_label+1,
		)
	}

	_, err := tx.Exec(s.ctx, query.String(), args...)
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not create project data memberships")
		return err
	}

	return nil
}

type DataProjectMembership struct {
	Project lib.ProjectId `db:"_project"`
	Creator lib.UserId    `db:"_creator"`
	Label   *string       `db:"label"`
}

// Get the project memberships for a single data.
func (s *DataService) DataProjectMemberships(data lib.DataId) ([]DataProjectMembership, error) {
	query :=
		`SELECT _project, _creator, label FROM project_data_membership_
		WHERE _data=$1`
	rows, _ := s.db.Conn.Query(s.ctx, query, data)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[DataProjectMembership])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get project data memberships")
		return nil, err
	}

	return rxs, nil
}

// Get the project memberships for multiple data.
func (s *DataService) DataProjectMembershipsMany(
	data []lib.DataId,
) ([]ProjectDataMembershipRx, error) {
	query :=
		`SELECT _project, _data, _creator, label FROM project_data_membership_
		WHERE _data=ANY($1)`
	rows, _ := s.db.Conn.Query(s.ctx, query, data)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[ProjectDataMembershipRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get project data memberships")
		return nil, err
	}

	return rxs, nil
}

func (s *DataService) dataProjects(projects []lib.ProjectId) ([]Project, error) {
	query :=
		`SELECT _id, _creator, label, description, visibility
		FROM project_ WHERE _id=ANY($1)`
	rows, _ := s.db.Conn.Query(s.ctx, query, projects)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[Project])
	if err != nil {
		s.logger.With(
			"error", err,
			"projects", projects,
		).Error("could not get projects")
		return nil, err
	}

	return rxs, nil
}

type projectTags struct {
	Project lib.ProjectId
	Tags    []string
}

func (s *DataService) dataProjectTags(data lib.DataId) ([]projectTags, error) {
	type rx struct {
		Project lib.ProjectId `db:"_project"`
		Tag     string        `db:"_tag"`
	}

	query := "SELECT _project, _tag FROM project_data_tag_ WHERE _data=$1"
	rows, _ := s.db.Conn.Query(s.ctx, query, data)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[rx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get data project tags")
		return nil, err
	}

	var tags []projectTags
	for _, r := range rxs {
		idx := slices.IndexFunc(tags, func(tag projectTags) bool {
			return tag.Project == r.Project
		})
		if idx < 0 {
			tags = append(tags, projectTags{Project: r.Project, Tags: []string{r.Tag}})
		} else {
			tags[idx].Tags = append(tags[idx].Tags, r.Tag)
		}
	}

	return tags, nil
}

type ProjectDataNote struct {
	Id         lib.DataNoteId `db:"_id"`
	Project    lib.ProjectId  `db:"_project"`
	Data       lib.DataId     `db:"_data"`
	Creator    lib.UserId     `db:"_creator"`
	Timestamp  time.Time      `db:"timestamp"`
	Visibility Visibility     `db:"visibility"`
	Content    string         `db:"content"`
}

// Return ids of all data the given user `read` or `ownership` permissions on.
func (s *DataService) UserDataAllRead(user lib.UserId) ([]lib.DataId, error) {
	query :=
		`SELECT d._id FROM data_ as d 
		JOIN data_user_permission_ as p ON d._id=p._data
		WHERE p._user=$1 AND (_permission='read' OR _permission='owner')`
	rows, _ := s.db.Conn.Query(s.ctx, query, user)
	data, err := pgx.CollectRows(rows, pgx.RowTo[lib.DataId])
	if err != nil {
		s.logger.With(
			"error", err,
			"user", user,
		).Error("could not get user data")
		return nil, err
	}

	return data, nil
}

type DataStats struct {
	DataTypeRecordCount map[lib.DataTypeId]int
	DataTypes           []DataType
}

func (s *DataService) DataStats(user lib.UserId) (DataStats, error) {
	type dataTypeCountsRx struct {
		Type  lib.DataTypeId `db:"_type"`
		Count int            `db:"count"`
	}

	query :=
		`SELECT _type, COUNT(*) as count FROM data_ d
		WHERE EXISTS (
			SELECT 1 from data_user_permission_ p
			WHERE p._data=d._id AND p._user=$1
		)
		GROUP BY _type`
	rows, _ := s.db.Conn.Query(s.ctx, query, user)
	data_type_counts_rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[dataTypeCountsRx])
	if err != nil {
		s.logger.With(
			"error", err,
		).Error("could not get data type record counts")
		return DataStats{}, err
	}
	data_type_counts := make(map[lib.DataTypeId]int)
	for _, rx := range data_type_counts_rxs {
		data_type_counts[rx.Type] = rx.Count
	}

	data_type_ids := make([]lib.DataTypeId, 0, len(data_type_counts))
	for dtype_id := range data_type_counts {
		data_type_ids = append(data_type_ids, dtype_id)
	}

	data_types, err := s.DataTypesById(data_type_ids)
	if err != nil {
		return DataStats{}, err
	}

	stats := DataStats{
		DataTypeRecordCount: data_type_counts,
		DataTypes:           data_types,
	}
	return stats, nil
}

type OrderDirection string

const (
	OrderDirectionAscending  OrderDirection = "ASC"
	OrderDirectionDescending OrderDirection = "DESC"
)

type OrderClause struct {
	Column    OrderByDataColumn
	Direction OrderDirection
}

func (c OrderClause) ToString() string {
	return fmt.Sprintf("%s %s", c.Column, c.Direction)
}

func (s *DataService) DataScan(
	user lib.UserId,
	limit int,
	offset int,
	orderby []OrderClause,
) ([]lib.DataId, error) {
	var query strings.Builder
	args := []any{user, limit, offset}

	fmt.Fprintf(
		&query,
		`SELECT _id FROM data_ d WHERE
		EXISTS (
			SELECT 1 FROM data_user_permission_ dp WHERE
			dp._data=d._id AND dp._user=$1
		)`,
	)

	if len(orderby) > 0 {
		query.WriteString(" ORDER BY ")
		for idx, clause := range orderby {
			if idx > 0 {
				query.WriteString(", ")
			}

			direction := string(clause.Direction)
			if direction != string(OrderDirectionAscending) &&
				direction != string(OrderDirectionDescending) {
				return nil, fmt.Errorf("invalid order direction %q", clause.Direction)
			}

			fmt.Fprintf(
				&query,
				"%s %s",
				orderByDataColumnToField(clause.Column),
				direction,
			)
		}
	}
	query.WriteString(" LIMIT $2 OFFSET $3")

	rows, _ := s.db.Conn.Query(s.ctx, query.String(), args...)
	data, err := pgx.CollectRows(rows, pgx.RowTo[lib.DataId])
	if err != nil {
		s.logger.With(
			"error", err,
			"user", user,
			"limit", limit,
			"offset", offset,
			"orderby", orderby,
		).Error("could not query data")
		return nil, err
	}

	return data, nil
}
