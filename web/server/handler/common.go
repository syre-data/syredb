package handler

import (
	"net/url"
	"syredb/lib"
	"syredb/service"
)

type ResourceCreated[T lib.UUIDId] struct {
	Id T `json:"id"`
}

func (r ResourceCreated[T]) ToUrlQuery() url.Values {
	loc_q := url.Values{}
	loc_q.Set("id", r.Id.String())
	return loc_q
}

type ResourceCreatedMultiple[T lib.UUIDId] struct {
	Ids []T `json:"ids"`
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
