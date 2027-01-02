package service

import "syredb/lib"

type RevisionError struct {
	Current lib.RevisionId
	Next    lib.RevisionId
}

func (e *RevisionError) Error() string {
	return "invlaid revision"
}

type RecordLockError struct{}

func (e RecordLockError) Error() string {
	return "could not lock record"
}

type RecordNotFoundError struct{}

func (e RecordNotFoundError) Error() string {
	return "record not found"
}

type PostgresErrorCode string

const (
	PgErrLockNotAvailable = "55P03"
)
