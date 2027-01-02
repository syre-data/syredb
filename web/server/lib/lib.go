package lib

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type SessionToken uuid.UUID
type UserId uuid.UUID
type DataId uuid.UUID
type DataSchemaId uuid.UUID
type DataTypeId uuid.UUID
type DataTypeSourceId uuid.UUID
type DataSourceId uuid.UUID
type DataTypeTransformId uuid.UUID
type ProjectId uuid.UUID
type DataOriginId uuid.UUID
type DataNoteId uuid.UUID

type RevisionId int64

func NextRevision(current RevisionId) RevisionId {
	new := time.Now().UnixMilli()
	if new <= int64(current) {
		return current + 1
	}

	return RevisionId(new)
}

func NewUserId() (UserId, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return UserId{}, err
	}
	return UserId(id), nil
}
func NewDataId() (DataId, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return DataId{}, err
	}
	return DataId(id), nil
}
func NewDataSchemaId() (DataSchemaId, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return DataSchemaId{}, err
	}
	return DataSchemaId(id), nil
}
func NewDataTypeId() (DataTypeId, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return DataTypeId{}, err
	}
	return DataTypeId(id), nil
}
func NewDataTypeSourceId() (DataTypeSourceId, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return DataTypeSourceId{}, err
	}
	return DataTypeSourceId(id), nil
}
func NewDataSourceId() (DataSourceId, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return DataSourceId{}, err
	}
	return DataSourceId(id), nil
}
func NewDataTypeTransformId() (DataTypeTransformId, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return DataTypeTransformId{}, err
	}
	return DataTypeTransformId(id), nil
}
func NewProjectId() (ProjectId, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return ProjectId{}, err
	}
	return ProjectId(id), nil
}
func NewDataOriginId() (DataOriginId, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return DataOriginId{}, err
	}
	return DataOriginId(id), nil
}
func NewDataNoteId() (DataNoteId, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return DataNoteId{}, err
	}
	return DataNoteId(id), nil
}

func (id UserId) IsNil() bool {
	return uuid.UUID(id) == uuid.Nil
}
func (id DataId) IsNil() bool {
	return uuid.UUID(id) == uuid.Nil
}
func (id DataSchemaId) IsNil() bool {
	return uuid.UUID(id) == uuid.Nil
}
func (id DataTypeId) IsNil() bool {
	return uuid.UUID(id) == uuid.Nil
}
func (id DataTypeSourceId) IsNil() bool {
	return uuid.UUID(id) == uuid.Nil
}
func (id DataSourceId) IsNil() bool {
	return uuid.UUID(id) == uuid.Nil
}
func (id DataTypeTransformId) IsNil() bool {
	return uuid.UUID(id) == uuid.Nil
}
func (id ProjectId) IsNil() bool {
	return uuid.UUID(id) == uuid.Nil
}
func (id DataOriginId) IsNil() bool {
	return uuid.UUID(id) == uuid.Nil
}
func (id DataNoteId) IsNil() bool {
	return uuid.UUID(id) == uuid.Nil
}

func (t SessionToken) String() string {
	return uuid.UUID(t).String()
}
func (id UserId) String() string {
	return uuid.UUID(id).String()
}
func (id DataId) String() string {
	return uuid.UUID(id).String()
}
func (id DataSchemaId) String() string {
	return uuid.UUID(id).String()
}
func (id DataTypeId) String() string {
	return uuid.UUID(id).String()
}
func (id DataTypeSourceId) String() string {
	return uuid.UUID(id).String()
}
func (id DataSourceId) String() string {
	return uuid.UUID(id).String()
}
func (id DataTypeTransformId) String() string {
	return uuid.UUID(id).String()
}
func (id ProjectId) String() string {
	return uuid.UUID(id).String()
}
func (id DataOriginId) String() string {
	return uuid.UUID(id).String()
}
func (id DataNoteId) String() string {
	return uuid.UUID(id).String()
}

type UUIDId interface {
	~[16]byte
	String() string
}

func ParseId[T UUIDId](s string) (T, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		var zero T
		return zero, err
	}

	return T(id), nil
}

func unmarshalID[T UUIDId](data []byte, target *T) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*target = T(uuid.Nil)
		return nil
	}

	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	parsed, err := ParseId[T](value)
	if err != nil {
		return err
	}

	*target = parsed
	return nil
}

func scanID[T UUIDId](target *T, src any) error {
	var id uuid.UUID
	if err := id.Scan(src); err != nil {
		return err
	}

	*target = T(id)
	return nil
}

func marshalIDText[T UUIDId](id T) ([]byte, error) {
	return []byte(id.String()), nil
}

func unmarshalIDText[T UUIDId](data []byte, target *T) error {
	parsed, err := ParseId[T](string(data))
	if err != nil {
		return err
	}

	*target = parsed
	return nil
}

func (t SessionToken) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}
func (t UserId) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}
func (t DataId) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}
func (t DataSchemaId) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}
func (t DataTypeId) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}
func (t DataTypeSourceId) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}
func (t DataSourceId) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}
func (t DataTypeTransformId) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}
func (t ProjectId) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}
func (t DataOriginId) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}
func (t DataNoteId) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

func (t *SessionToken) UnmarshalJSON(data []byte) error {
	return unmarshalID(data, t)
}
func (t *UserId) UnmarshalJSON(data []byte) error {
	return unmarshalID(data, t)
}
func (t *DataId) UnmarshalJSON(data []byte) error {
	return unmarshalID(data, t)
}
func (t *DataSchemaId) UnmarshalJSON(data []byte) error {
	return unmarshalID(data, t)
}
func (t *DataTypeId) UnmarshalJSON(data []byte) error {
	return unmarshalID(data, t)
}
func (t *DataTypeSourceId) UnmarshalJSON(data []byte) error {
	return unmarshalID(data, t)
}
func (t *DataSourceId) UnmarshalJSON(data []byte) error {
	return unmarshalID(data, t)
}
func (t *DataTypeTransformId) UnmarshalJSON(data []byte) error {
	return unmarshalID(data, t)
}
func (t *ProjectId) UnmarshalJSON(data []byte) error {
	return unmarshalID(data, t)
}
func (t *DataOriginId) UnmarshalJSON(data []byte) error {
	return unmarshalID(data, t)
}
func (t *DataNoteId) UnmarshalJSON(data []byte) error {
	return unmarshalID(data, t)
}

func (t *SessionToken) Scan(src any) error {
	return scanID(t, src)
}
func (t *UserId) Scan(src any) error {
	return scanID(t, src)
}
func (t *DataId) Scan(src any) error {
	return scanID(t, src)
}
func (t *DataSchemaId) Scan(src any) error {
	return scanID(t, src)
}
func (t *DataTypeId) Scan(src any) error {
	return scanID(t, src)
}
func (t *DataTypeSourceId) Scan(src any) error {
	return scanID(t, src)
}
func (t *DataSourceId) Scan(src any) error {
	return scanID(t, src)
}
func (t *DataTypeTransformId) Scan(src any) error {
	return scanID(t, src)
}
func (t *ProjectId) Scan(src any) error {
	return scanID(t, src)
}
func (t *DataOriginId) Scan(src any) error {
	return scanID(t, src)
}
func (t *DataNoteId) Scan(src any) error {
	return scanID(t, src)
}

func (t SessionToken) MarshalText() ([]byte, error) {
	return marshalIDText(t)
}
func (t UserId) MarshalText() ([]byte, error) {
	return marshalIDText(t)
}
func (t DataId) MarshalText() ([]byte, error) {
	return marshalIDText(t)
}
func (t DataSchemaId) MarshalText() ([]byte, error) {
	return marshalIDText(t)
}
func (t DataTypeId) MarshalText() ([]byte, error) {
	return marshalIDText(t)
}
func (t DataTypeSourceId) MarshalText() ([]byte, error) {
	return marshalIDText(t)
}
func (t DataSourceId) MarshalText() ([]byte, error) {
	return marshalIDText(t)
}
func (t DataTypeTransformId) MarshalText() ([]byte, error) {
	return marshalIDText(t)
}
func (t ProjectId) MarshalText() ([]byte, error) {
	return marshalIDText(t)
}
func (t DataOriginId) MarshalText() ([]byte, error) {
	return marshalIDText(t)
}
func (t DataNoteId) MarshalText() ([]byte, error) {
	return marshalIDText(t)
}

func (t *SessionToken) UnmarshalText(data []byte) error {
	return unmarshalIDText(data, t)
}
func (t *UserId) UnmarshalText(data []byte) error {
	return unmarshalIDText(data, t)
}
func (t *DataId) UnmarshalText(data []byte) error {
	return unmarshalIDText(data, t)
}
func (t *DataSchemaId) UnmarshalText(data []byte) error {
	return unmarshalIDText(data, t)
}
func (t *DataTypeId) UnmarshalText(data []byte) error {
	return unmarshalIDText(data, t)
}
func (t *DataTypeSourceId) UnmarshalText(data []byte) error {
	return unmarshalIDText(data, t)
}
func (t *DataSourceId) UnmarshalText(data []byte) error {
	return unmarshalIDText(data, t)
}
func (t *DataTypeTransformId) UnmarshalText(data []byte) error {
	return unmarshalIDText(data, t)
}
func (t *ProjectId) UnmarshalText(data []byte) error {
	return unmarshalIDText(data, t)
}
func (t *DataOriginId) UnmarshalText(data []byte) error {
	return unmarshalIDText(data, t)
}
func (t *DataNoteId) UnmarshalText(data []byte) error {
	return unmarshalIDText(data, t)
}
