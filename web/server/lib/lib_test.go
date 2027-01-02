package lib

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestParseId(t *testing.T) {
	const valid = "019c4d6e-7b7a-7e3f-8f85-33c1684141ac"

	id, err := ParseId[UserId](valid)
	if err != nil {
		t.Fatalf("ParseId() error = %v", err)
	}
	if id.String() != valid {
		t.Fatalf("ParseId() = %q, want %q", id.String(), valid)
	}
}

func TestParseIdInvalid(t *testing.T) {
	id, err := ParseId[DataId]("not-a-uuid")
	if err == nil {
		t.Fatal("ParseId() error = nil, want an error")
	}
	if !id.IsNil() {
		t.Fatalf("ParseId() = %q, want nil ID", id.String())
	}
}

func TestSessionTokenJSON(t *testing.T) {
	const value = `"01a27dab-0d3c-7fa8-89b2-de99b22e1bc5"`

	var token SessionToken
	if err := json.Unmarshal([]byte(value), &token); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if token.String() != value[1:len(value)-1] {
		t.Fatalf("Unmarshal token = %q, want %s", token.String(), value)
	}

	encoded, err := json.Marshal(token)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(encoded) != value {
		t.Fatalf("json.Marshal() = %s, want %s", encoded, value)
	}
}

func TestSessionTokenJSONRejectsInvalidUUID(t *testing.T) {
	var token SessionToken
	if err := json.Unmarshal([]byte(`"not-a-uuid"`), &token); err == nil {
		t.Fatal("json.Unmarshal() error = nil, want invalid UUID error")
	}
}

func TestIDJSONNullBecomesZero(t *testing.T) {
	ids := []json.Unmarshaler{
		new(SessionToken),
		new(UserId),
		new(DataId),
		new(DataSchemaId),
		new(DataTypeId),
		new(DataTypeSourceId),
		new(DataSourceId),
		new(DataTypeTransformId),
		new(ProjectId),
		new(DataOriginId),
		new(DataNoteId),
	}

	for _, id := range ids {
		value := reflect.ValueOf(id).Elem()
		value.Index(0).SetUint(1)

		if err := id.UnmarshalJSON([]byte("null")); err != nil {
			t.Fatalf("%T.UnmarshalJSON(null) error = %v", id, err)
		}
		if !value.IsZero() {
			t.Errorf("%T.UnmarshalJSON(null) did not reset ID to zero", id)
		}
	}
}

func TestIDScanNullBecomesZero(t *testing.T) {
	ids := []interface{ Scan(any) error }{
		new(SessionToken),
		new(UserId),
		new(DataId),
		new(DataSchemaId),
		new(DataTypeId),
		new(DataTypeSourceId),
		new(DataSourceId),
		new(DataTypeTransformId),
		new(ProjectId),
		new(DataOriginId),
		new(DataNoteId),
	}

	for _, id := range ids {
		value := reflect.ValueOf(id).Elem()
		value.Index(0).SetUint(1)

		if err := id.Scan(nil); err != nil {
			t.Fatalf("%T.Scan(nil) error = %v", id, err)
		}
		if !value.IsZero() {
			t.Errorf("%T.Scan(nil) did not reset ID to zero", id)
		}
	}
}

func TestDataTypeIDMapJSON(t *testing.T) {
	const idString = "019c4d6e-7b7a-7e3f-8f85-33c1684141ac"
	id, err := ParseId[DataTypeId](idString)
	if err != nil {
		t.Fatalf("ParseId() error = %v", err)
	}

	encoded, err := json.Marshal(map[DataTypeId]int{id: 7})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	want := `{"` + idString + `":7}`
	if string(encoded) != want {
		t.Fatalf("json.Marshal() = %s, want %s", encoded, want)
	}

	var decoded map[DataTypeId]int
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if decoded[id] != 7 {
		t.Fatalf("decoded[%q] = %d, want 7", idString, decoded[id])
	}
}
