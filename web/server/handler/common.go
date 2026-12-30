package handler

import (
	"net/url"
	"syredb/service"

	"github.com/google/uuid"
)

type ResourceCreated struct {
	Id uuid.UUID `json:"id"`
}

func (r ResourceCreated) ToUrlQuery() url.Values {
	loc_q := url.Values{}
	loc_q.Set("id", r.Id.String())
	return loc_q
}

type ResourceCreatedMultiple struct {
	Ids uuid.UUIDs `json:"ids"`
}

type RevisionCreated struct {
	Revision int `json:"revision"`
}

func UserHasDataPermission(needle service.DataPermission, haystack []service.DataPermission) bool {
	for _, perm := range haystack {
		if perm == service.DataPermissionOwner || perm == needle {
			return true
		}
	}

	return false
}
