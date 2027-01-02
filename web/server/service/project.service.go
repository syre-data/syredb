package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"slices"
	"strings"
	"syredb/database"
	"syredb/lib"
	"time"

	"github.com/jackc/pgx/v5"
)

type ProjectPermission string

const (
	ProjectPermissionOwner           ProjectPermission = "owner"
	ProjectPermissionRead            ProjectPermission = "read"
	ProjectPermissionModify          ProjectPermission = "modify"
	ProjectPermissionDataCreate      ProjectPermission = "data_create"
	ProjectPermissionDataGroupCreate ProjectPermission = "data_group_create"
)

type Visibility string

const (
	VisibilityPublic  Visibility = "public"
	VisibilityPrivate Visibility = "private"
)

type ProjectService struct {
	ctx               context.Context
	logger            *slog.Logger
	db                *database.DBConnection
	user_service      *UserService
	data_service      *DataService
	transform_service *TransformService
}

func NewProjectService(
	ctx context.Context,
	logger *slog.Logger,
	db *database.DBConnection,
	user_service *UserService,
	data_service *DataService,
	transform_service *TransformService,
) *ProjectService {
	return &ProjectService{
		ctx:               ctx,
		logger:            logger,
		db:                db,
		user_service:      user_service,
		data_service:      data_service,
		transform_service: transform_service,
	}
}

type Project struct {
	Id          lib.ProjectId `db:"_id"`
	Creator     lib.UserId    `db:"_creator"`
	Label       string        `db:"label"`
	Description string        `db:"description"`
	Visibility  Visibility    `db:"visibility"`
}

// Get a project by its id.
// First return value is the project, if valid.
// Second return value is whether the project is valid. i.e. Was found.
// Thrid return value is any error.
func (s *ProjectService) ProjectById(id lib.ProjectId) (Project, bool, error) {
	query :=
		`SELECT _id, _creator, label, description, visibility FROM project_ 
		WHERE _id=$1`
	rows, _ := s.db.Conn.Query(s.ctx, query, id)
	project, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Project])
	if errors.Is(err, pgx.ErrNoRows) {
		return Project{}, false, nil
	}
	if err != nil {
		s.logger.With(
			"error", err,
			"project", id,
		).Error("could not get project")
		return Project{}, false, err
	}

	return project, true, nil
}

// Get multiple projects by id.
func (s *ProjectService) ProjectsById(id []lib.ProjectId) ([]Project, error) {
	query :=
		`SELECT _id, _creator, label, description, visibility FROM project_ 
		WHERE _id=ANY($1)`
	rows, _ := s.db.Conn.Query(s.ctx, query, id)
	projects, err := pgx.CollectRows(rows, pgx.RowToStructByName[Project])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		s.logger.With(
			"error", err,
			"project", id,
		).Error("could not get projects")
		return nil, err
	}

	return projects, nil
}

type ProjectUserPermissionRx struct {
	Project    lib.ProjectId     `db:"_project"`
	User       lib.UserId        `db:"_user"`
	Permission ProjectPermission `db:"_permission"`
}

func (s *ProjectService) UserPermissions(user lib.UserId) ([]ProjectUserPermissionRx, error) {
	query :=
		`SELECT _project, _user, _permission FROM project_user_permission_
		WHERE _user=$1`
	rows, _ := s.db.Conn.Query(s.ctx, query, user)
	permissions, err := pgx.CollectRows(rows, pgx.RowToStructByName[ProjectUserPermissionRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"user", user,
		).Error("could not collect user project permissions")
		return nil, err
	}

	return permissions, nil
}

// Get all projects where user has at least one permission.
// Sorted in reverse chronological order.
func (s *ProjectService) UserProjects(user lib.UserId) ([]ProjectWithUserPermission, error) {
	permissions, err := s.UserPermissions(user)
	if err != nil {
		return nil, err
	}

	project_permissions := make(map[lib.ProjectId][]ProjectPermission)
	for _, perm := range permissions {
		prj_perms, ok := project_permissions[perm.Project]
		if ok {
			project_permissions[perm.Project] = append(prj_perms, perm.Permission)
		} else {
			project_permissions[perm.Project] = []ProjectPermission{perm.Permission}
		}
	}

	project_ids := slices.Collect(maps.Keys(project_permissions))
	query :=
		`SELECT _id, _creator, label, description, visibility FROM project_ 
		WHERE _id=ANY($1) ORDER BY _id DESC`
	rows, _ := s.db.Conn.Query(s.ctx, query, project_ids)
	projects, err := pgx.CollectRows(rows, pgx.RowToStructByName[Project])
	if err != nil {
		s.logger.With(
			"error", err,
			"projects", project_ids,
		).Error("could not collect projects")
		return nil, err
	}

	resources := make([]ProjectWithUserPermission, len(projects))
	for idx, prj := range projects {
		prj_permissions, ok := project_permissions[prj.Id]
		if !ok {
			panic("invalid project id")
		}

		resources[idx] = ProjectWithUserPermission{
			Project:     prj,
			Permissions: prj_permissions,
		}
	}

	return resources, nil
}

type ProjectCreate struct {
	Label       string
	Description string
	Visibility  Visibility
}

// Create a new project.
// Creates a project data permission for the creator of owner.
func (s *ProjectService) CreateProject(
	user_id lib.UserId,
	project ProjectCreate,
) (lib.ProjectId, error) {
	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		return lib.ProjectId{}, err
	}
	defer tx.Rollback(s.ctx)

	var project_id lib.ProjectId
	create_project_query :=
		`INSERT INTO project_ (_creator, label, description, visibility) 
		VALUES ($1, $2, $3, $4) 
		RETURNING _id`
	err = tx.QueryRow(
		s.ctx,
		create_project_query,
		user_id,
		project.Label,
		project.Description,
		project.Visibility,
	).Scan(&project_id)
	if err != nil {
		s.logger.With("error", err).Error("could not create project")
		return lib.ProjectId{}, err
	}

	set_user_permission_query :=
		`INSERT INTO project_user_permission_ (_project, _user, _permission) 
		VALUES ($1, $2, $3)`
	_, err = tx.Exec(
		s.ctx,
		set_user_permission_query,
		project_id,
		user_id,
		ProjectPermissionOwner,
	)
	if err != nil {
		s.logger.With("error", err).Error("could not create user project permission")
		return lib.ProjectId{}, err
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.With("error", err).Error("could not create project")
		return lib.ProjectId{}, err
	}

	return project_id, nil
}

type ProjectUpdate struct {
	Label       string
	Description string
	Visibility  Visibility
}

// If project does not exist, returns a pgx.NoRowsErr.
func (s *ProjectService) ProjectUpdate(project lib.ProjectId, update ProjectUpdate) error {
	query := "UPDATE project_ SET label=$2, description=$3, visibility=$4 WHERE _id=$1"
	tag, err := s.db.Conn.Exec(s.ctx, query, project, update.Label, update.Description, update.Visibility)
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return err
}

// Get user permissions for a project.
func (s *ProjectService) ProjectUserPermissions(
	project lib.ProjectId,
	user lib.UserId,
) ([]ProjectPermission, error) {
	query :=
		`SELECT _permission FROM project_user_permission_ 
		WHERE _project=$1 AND _user=$2`
	rows, _ := s.db.Conn.Query(
		s.ctx,
		query,
		project,
		user,
	)
	permissions, err := pgx.CollectRows(rows, pgx.RowTo[ProjectPermission])
	if err != nil {
		s.logger.With(
			"error", err,
			"user", user,
			"project", project,
		).Error("could not retrieve project user permissions")
		return nil, err
	}

	return permissions, nil
}

// Get a user's permissions on multiple projects.
func (s *ProjectService) ProjectsUserPermissions(
	projects []lib.ProjectId,
	user lib.UserId,
) (map[lib.ProjectId][]ProjectPermission, error) {
	type rx struct {
		Project    lib.ProjectId     `db:"_project"`
		Permission ProjectPermission `db:"_permission"`
	}
	query :=
		`SELECT _project, _permission FROM project_user_permission_ 
		WHERE _project=ANY($1) AND _user=$2`
	rows, _ := s.db.Conn.Query(
		s.ctx,
		query,
		projects,
		user,
	)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[rx])
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			s.logger.With(
				"error", err,
				"user", user,
				"project", projects,
			).Error("could not retrieve projects' user permissions")
		}
		return nil, err
	}

	permissions := make(map[lib.ProjectId][]ProjectPermission)
	for _, r := range rxs {
		permissions[r.Project] = append(
			permissions[r.Project],
			r.Permission,
		)
	}

	return permissions, nil
}

// Get all project user permission.
func (s *ProjectService) ProjectUserPermissionsAll(project lib.ProjectId) ([]ProjectUserPermissionRx, error) {
	query :=
		`SELECT _project, _user, _permission FROM project_user_permission_
		WHERE _project=$1`
	rows, _ := s.db.Conn.Query(s.ctx, query, project)
	rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[ProjectUserPermissionRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"project", project,
		).Error("could not get project user permissions")
		return nil, err
	}
	return rxs, nil
}

// Removes all project user permissions for the given users on the given project.
// If a user does not have any permissions, no action is taken.
func (s *ProjectService) projectUserPermissionsRemove(
	db dbtx,
	project lib.ProjectId,
	users []lib.UserId,
) error {
	query :=
		`DELETE FROM project_user_permission_ WHERE
		_project=$1 AND _user=ANY($2)`
	_, err := db.Exec(s.ctx, query, project, users)
	return err
}

// Update project user permissions for the given users on the given project.
// remove is a list of user ids for which all permissions should be removed from the project.
// set is a map of user ids to the permissions that should exist for them.
// This works to either create new user permissions or modify existing permissions.
// Remove occurs first, then set.
// Update is all or nothing.
func (s *ProjectService) ProjectUserPermissionsUpdate(
	project lib.ProjectId,
	remove []lib.UserId,
	set map[lib.UserId][]ProjectPermission,
) error {
	tx, err := s.db.Conn.Begin(s.ctx)
	if err != nil {
		s.logger.Error("could not begin transaction")
		return err
	}
	defer tx.Rollback(s.ctx)

	for user := range set {
		remove = append(remove, user)
	}
	if len(remove) == 0 {
		return nil
	}
	err = s.projectUserPermissionsRemove(tx, project, remove)
	if err != nil {
		return err
	}

	if len(set) > 0 {
		var query strings.Builder
		query.WriteString(
			"INSERT INTO project_user_permission_ (_project, _user, _permission) VALUES ",
		)

		num_args := 1
		for _, permissions := range set {
			num_args += len(permissions) + 1
		}
		args := make([]any, num_args)
		args[0] = project
		idx_arg := 1
		for user, permissions := range set {
			idx_user := idx_arg
			idx_arg += 1
			args[idx_user] = user
			for pdx, permission := range permissions {
				if idx_arg+pdx > 2 {
					query.WriteString(", ")
				}

				fmt.Fprintf(&query, "($1, $%d, $%d)",
					idx_user+1,
					idx_arg+1,
				)
				args[idx_arg] = permission
				idx_arg += 1
			}
		}

		_, err = tx.Exec(s.ctx, query.String(), args...)
		if err != nil {
			s.logger.With(
				"error", err,
				"query", query.String(),
			).Error("could not update project user permissions")
			return err
		}
	}

	err = tx.Commit(s.ctx)
	if err != nil {
		s.logger.Error("could not commit transaction")
		return err
	}

	return nil
}

// Returns whether a user has the given permission.
// Assumes owners have all permissions.
func (s *ProjectService) UserHasProjectPermission(
	needle ProjectPermission,
	user lib.UserId,
	project lib.ProjectId,
) (bool, error) {
	permissions, err := s.ProjectUserPermissions(project, user)
	if err != nil {
		return false, err
	}

	sufficient := slices.Contains(permissions, ProjectPermissionOwner) ||
		slices.Contains(permissions, needle)

	return sufficient, nil
}

type PropertyType string

const (
	PropertyTypeString    PropertyType = "string"
	PropertyTypeBool      PropertyType = "boolean"
	PropertyTypeUint      PropertyType = "uint"
	PropertyTypeInt       PropertyType = "int"
	PropertyTypeFloat     PropertyType = "float"
	PropertyTypeQuantity  PropertyType = "quantity"
	PropertyTypeTimestamp PropertyType = "timestamp"
)

type PropertyRx struct {
	Data  lib.DataId   `db:"_data"`
	Key   string       `db:"_key"`
	Type  PropertyType `db:"_type"`
	Value any          `db:"value"` // TODO: Match value with type
}

type Property struct {
	Key   string       `db:"_key"`
	Type  PropertyType `db:"_type"`
	Value any          `db:"value"` // TODO: Match value with type
}

type ProjectData struct {
	Id                lib.DataId
	Type              lib.DataTypeId
	Creator           DataCreator
	MembershipCreator lib.UserId
	Timestamp         time.Time
	Label             *string
	Tags              []string
	Properties        []Property
	NoteCount         uint
}

// remove
// type DerivedData struct {
// 	Parent     lib.DataId
// 	Transform  lib.DataTypeTransformId
// 	SampleData uuid.UUID
// 	Schema     uuid.UUID
// }

// type ProjectDataGroup struct {
// 	Id          uuid.UUID
// 	Creator     uuid.UUID
// 	Label       string
// 	Description string
// 	Properties  []Property
// 	Samples     uuid.UUIDs
// }

type DataGroupRelation struct {
	Parent lib.DataId
	Child  lib.DataId
}

type ProjectResources struct {
	Project       Project
	Tags          []string
	Permissions   map[lib.UserId][]ProjectPermission
	Data          []ProjectData
	DataTypes     []DataType
	DataSchemas   []DataSchema
	DataOrigins   []DataOriginRx
	DataRelations map[lib.DataId][]lib.DataId
	// DataGroups          []ProjectDataGroup // remove
	DataGroupRelations  []DataGroupRelation
	UserDataPermissions map[lib.DataId][]DataPermission
	ProjectNoteCount    uint
	Users               []User
	Transforms          []DataTypeTransformRx
	TransformCmds       []DataTypeTransformCmdRx
}

func (s *ProjectService) ProjectResources(
	user_id lib.UserId,
	project_id lib.ProjectId,
) (ProjectResources, error) {
	var project_resources ProjectResources
	query_project :=
		`SELECT _id, _creator, label, description, visibility 
		FROM project_ WHERE _id=$1`
	err := s.db.Conn.QueryRow(
		s.ctx,
		query_project,
		project_id,
	).Scan(
		&project_resources.Project.Id,
		&project_resources.Project.Creator,
		&project_resources.Project.Label,
		&project_resources.Project.Description,
		&project_resources.Project.Visibility,
	)
	if err != nil {
		s.logger.With(
			"error", err,
			"user", user_id,
			"project", project_id,
		).Error("could not get project")
		return ProjectResources{}, err
	}

	permissions, err := s.ProjectUserPermissionsAll(project_id)
	if err != nil {
		s.logger.With(
			"error", err,
			"user", user_id,
			"project", project_id,
		).Error("could not get project user permission")
		return ProjectResources{}, err
	}

	project_resources.Permissions = make(map[lib.UserId][]ProjectPermission)
	for _, permission := range permissions {
		if permission.Project != project_id {
			panic("invalid project permission")
		}

		user_perms, ok := project_resources.Permissions[permission.User]
		if ok {
			project_resources.Permissions[permission.User] = append(user_perms, permission.Permission)
		} else {
			project_resources.Permissions[permission.User] = []ProjectPermission{permission.Permission}
		}
	}

	query_project_tags := "SELECT _tag FROM project_tag_ WHERE _project=$1"
	rows, _ := s.db.Conn.Query(s.ctx, query_project_tags, project_id)
	project_resources.Tags, err = pgx.CollectRows(
		rows,
		pgx.RowTo[string],
	)
	if err != nil {
		s.logger.With(
			"error", err,
			"query", query_project_tags,
			"project", project_id,
		).Error("could not get project tags")
	}

	query_project_note_count := "SELECT COUNT(*) FROM project_note_ WHERE _project=$1"
	err = s.db.Conn.QueryRow(
		s.ctx,
		query_project_note_count,
		project_id,
	).Scan(&project_resources.ProjectNoteCount)
	if err != nil {
		s.logger.With(
			"error", err,
			"query", query_project_note_count,
			"project", project_id,
		).Error("could not get project note count")
	}

	query_project_data_membership :=
		`SELECT _project, _data, _creator, label
		FROM project_data_membership_ 
		WHERE _project=$1
		ORDER BY _data DESC`
	rows, _ = s.db.Conn.Query(
		s.ctx,
		query_project_data_membership,
		project_id,
	)
	project_data, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[ProjectDataMembershipRx],
	)
	if err != nil {
		s.logger.With(
			"error", err,
			"project", project_id,
		).Error("could not get project data memberships")
	}

	data_ids := make([]lib.DataId, len(project_data))
	for idx, data := range project_data {
		data_ids[idx] = data.Data
	}
	data_info, err := s.getProjectResourcesDataInfo(user_id, project_id, data_ids)
	if err != nil {
		return ProjectResources{}, err
	}
	data_type_ids := make([]lib.DataTypeId, 0, len(data_info))
	project_resources.Data = make([]ProjectData, len(data_info))
	for idx, info := range data_info {
		pdidx := slices.IndexFunc(project_data, func(data ProjectDataMembershipRx) bool {
			return data.Data == info.Id
		})
		if pdidx < 0 {
			s.logger.With("data", info.Id).Error("could not find project data")
			panic("could not find project data")
		}

		project_resources.Data[idx].Id = info.Id
		project_resources.Data[idx].Type = info.Type
		project_resources.Data[idx].Creator = info.Creator
		project_resources.Data[idx].MembershipCreator = project_data[pdidx].Creator
		project_resources.Data[idx].Timestamp = info.Timestamp
		project_resources.Data[idx].Label = project_data[pdidx].Label
		project_resources.Data[idx].Tags = info.Tags
		project_resources.Data[idx].Properties = info.Properties
		project_resources.Data[idx].NoteCount = info.NoteCount

		data_type_ids = append(data_type_ids, info.Type)
	}

	project_resources.DataTypes, err = s.data_service.DataTypesById(data_type_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"data types", data_type_ids,
		).Error("could not get data types")
		return ProjectResources{}, err
	}

	query_data_type_schema_ids :=
		`SELECT _schema FROM data_type_schema_
		WHERE _data_type=ANY($1)`
	rows, _ = s.db.Conn.Query(s.ctx, query_data_type_schema_ids, data_type_ids)
	data_schema_ids, err := pgx.CollectRows(rows, pgx.RowTo[lib.DataSchemaId])
	if err != nil {
		s.logger.With(
			"error", err,
			"data types", data_type_ids,
		).Error("could not get data type schemas")
		return ProjectResources{}, err
	}
	project_resources.DataSchemas, err = s.data_service.DataSchemasById(data_schema_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"schemas", data_schema_ids,
		).Error("could not get data schemas")
		return ProjectResources{}, err
	}

	creator_transform_ids := make([]DataCreatorTransform, 0)
	creator_user_ids := []lib.UserId{}
	data_origin_ids := []lib.DataOriginId{}
	for _, info := range data_info {
		switch info.Creator.Type() {
		case DataCreatorTypeUser:
			creator, ok := info.Creator.(DataCreatorUser)
			if !ok {
				panic("invalid data creator user")
			}

			creator_user_ids = append(creator_user_ids, creator.Id)
			data_origin_ids = append(data_origin_ids, creator.Origin)
		case DataCreatorTypeTransform:
			creator, ok := info.Creator.(DataCreatorTransform)
			if !ok {
				panic("invalid data creator transform")
			}

			creator_transform_ids = append(creator_transform_ids, creator)
		}
	}

	origins, err := s.data_service.DataOriginRxsById(data_origin_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"data origins", data_origin_ids,
		).Error("could not get data origins")
		return ProjectResources{}, err
	}
	project_resources.DataOrigins = origins

	user_ids := creator_user_ids
	for user := range project_resources.Permissions {
		user_ids = append(user_ids, user)
	}
	users, err := s.user_service.UsersById(user_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"users", users,
		).Error("could not get users")
		return ProjectResources{}, err
	}
	project_resources.Users = users

	transform_ids := make([]lib.DataTypeTransformId, 0)
	cmd_ids := make([]DataTypeTransformCmdId, 0)
	for _, id := range creator_transform_ids {
		if !slices.Contains(transform_ids, id.Id) {
			transform_ids = append(transform_ids, id.Id)
		}

		idx_cmd := slices.IndexFunc(cmd_ids, func(cid DataTypeTransformCmdId) bool {
			return id.Id == cid.Id && id.Revision == cid.Revision
		})
		if idx_cmd < 0 {
			cmd_ids = append(cmd_ids, DataTypeTransformCmdId{Id: id.Id, Revision: id.Revision})
		}
	}
	project_resources.Transforms, err = s.transform_service.DataTypeTransformRxs(transform_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"tranforms", transform_ids,
		).Error("could not get data type transforms")
		return ProjectResources{}, err
	}

	project_resources.TransformCmds, err = s.transform_service.DataTypeTransformCmdRxs(cmd_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"tranforms", transform_ids,
		).Error("could not get data type transform commands")
		return ProjectResources{}, err
	}

	// TODO: Need to get ancestors not in project
	// Get full tree of each data.
	project_resources.DataRelations, err = s.data_service.DataDescendantsTreeManyRoots(data_ids)
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data_ids,
		).Error("could not get data tree")
		return ProjectResources{}, err
	}
	data_ids_all := make([]lib.DataId, len(data_ids))
	copy(data_ids_all, data_ids)
	for _, children := range project_resources.DataRelations {
		for _, child := range children {
			if !slices.Contains(data_ids_all, child) {
				data_ids_all = append(data_ids_all, child)
			}
		}
	}

	project_resources.UserDataPermissions, err = s.data_service.DataUserPermissionMany(user_id, data_ids_all)
	if err != nil {
		s.logger.With(
			"error", err,
			"user", user_id,
			"data", data_ids,
		).Error("could not get data permissions")
		return ProjectResources{}, err
	}

	return project_resources, nil
}

type ProjectDataInfo struct {
	Id         lib.DataId
	Revision   int
	Visibility Visibility
	Type       lib.DataTypeId
	Creator    DataCreator
	Timestamp  time.Time
	Tags       []string
	Properties []Property
	NoteCount  uint
}

func (s *ProjectService) getProjectResourcesDataInfo(
	user_id lib.UserId,
	project_id lib.ProjectId,
	data_ids []lib.DataId,
) ([]ProjectDataInfo, error) {
	origin_web_client, valid, err := s.data_service.DataOriginByLabel(DATA_ORIGIN_WEB_CLIENT_LABEL)
	if err != nil || !valid {
		// NB: web client data origin should always exist
		// if not, something has gone wrong with the database state
		s.logger.With(
			"error", err,
		).Error("could not get web client data origin")
		return nil, err
	}

	info := make([]ProjectDataInfo, len(data_ids))
	for idx, data_id := range data_ids {
		info[idx].Id = data_id
	}
	query_info :=
		`SELECT DISTINCT ON (_id) 
		_id, _revision, _type, _creator_type, timestamp, visibility 
		FROM data_ 
		WHERE _id=ANY($1) 
		ORDER BY _id, _revision DESC`
	rows, err := s.db.Conn.Query(s.ctx, query_info, data_ids)
	if err != nil {
		s.logger.With("error", err).Error("could not query data")
		return nil, err
	}
	creator_user_ids := make([]lib.DataId, 0, len(data_ids))
	creator_transform_ids := make([]lib.DataId, 0, len(data_ids))
	for rows.Next() {
		var data_id lib.DataId
		var data_revision int
		var data_type lib.DataTypeId
		var creator_type DataCreatorType
		var timestamp time.Time
		var visibility Visibility
		err := rows.Scan(&data_id, &data_revision, &data_type, &creator_type, &timestamp, &visibility)
		if err != nil {
			s.logger.With("error", err).Error("could not get data info")
			return nil, err
		}

		data_info_idx := slices.IndexFunc(info, func(data_info ProjectDataInfo) bool {
			return data_info.Id == data_id
		})
		if data_info_idx < 0 {
			s.logger.With("data", data_id).Error("could not find data")
			panic("could not find data")
		}

		info[data_info_idx].Type = data_type
		info[data_info_idx].Timestamp = timestamp

		switch creator_type {
		case DataCreatorTypeTransform:
			creator_transform_ids = append(creator_transform_ids, data_id)
		case DataCreatorTypeUser:
			creator_user_ids = append(creator_user_ids, data_id)
		}
	}

	// origin_web_client_data := make([]int, 0)
	query_creator_user :=
		`SELECT c._data, c._creator, c._origin, w._origin
		FROM data_creator_user_ c 
		LEFT JOIN data_origin_web_client_ w ON c._data=w._data
		WHERE c._data=ANY($1)`
	rows, _ = s.db.Conn.Query(s.ctx, query_creator_user, creator_user_ids)
	for rows.Next() {
		var data_id lib.DataId
		var creator_id lib.UserId
		var origin_id lib.DataOriginId
		var origin_wc lib.DataOriginId
		err := rows.Scan(&data_id, &creator_id, &origin_id, &origin_wc)
		if err != nil {
			s.logger.With(
				"error", err,
				"data", creator_user_ids,
			).Error("could not get data creator")
			return nil, err
		}

		data_info_idx := slices.IndexFunc(info, func(data_info ProjectDataInfo) bool {
			return data_info.Id == data_id
		})
		if data_info_idx < 0 {
			s.logger.With("data", data_id).Error("could not find data")
			panic("could not find data")
		}

		if origin_id == origin_web_client.Id {
			if origin_wc.IsNil() {
				s.logger.With(
					"data", data_id,
				).Info("data created via web client does not have addition origin set")
				info[data_info_idx].Creator = DataCreatorUser{
					Id:         creator_id,
					OriginType: UserOriginWebClient,
					Origin:     origin_id,
				}
			} else {
				info[data_info_idx].Creator = DataCreatorUser{
					Id:         creator_id,
					OriginType: UserOriginWebClient,
					Origin:     origin_wc,
				}
			}
		} else {
			info[data_info_idx].Creator = DataCreatorUser{
				Id:         creator_id,
				OriginType: UserOriginDirect,
				Origin:     origin_id,
			}
		}
	}

	query_creator_transform :=
		`SELECT _data, _creator, _revision FROM data_creator_transform_ 
		WHERE _data=ANY($1)`
	rows, _ = s.db.Conn.Query(s.ctx, query_creator_transform, creator_transform_ids)
	for rows.Next() {
		var data_id lib.DataId
		var creator_id lib.DataTypeTransformId
		var revision lib.RevisionId
		err := rows.Scan(&data_id, &creator_id, &revision)
		if err != nil {
			s.logger.With(
				"error", err,
			).Error("could not get data creator")
			return nil, err
		}

		data_info_idx := slices.IndexFunc(info, func(data_info ProjectDataInfo) bool {
			return data_info.Id == data_id
		})
		if data_info_idx < 0 {
			s.logger.With("data", data_id).Error("could not find data")
			panic("could not find data")
		}

		info[data_info_idx].Creator = DataCreatorTransform{
			Id:       creator_id,
			Revision: revision,
		}
	}

	query_tags :=
		`SELECT _data, _tag FROM project_data_tag_
		WHERE _project=$1 AND _data=ANY($2)
		GROUP BY _data`
	rows, _ = s.db.Conn.Query(s.ctx, query_tags, project_id, data_ids)
	for rows.Next() {
		var data_id lib.DataId
		var tags []string
		err := rows.Scan(&data_id, &tags)
		if err != nil {
			s.logger.With("error", err).Error("could not get data tags")
			return nil, err
		}

		data_info_idx := slices.IndexFunc(info, func(data_info ProjectDataInfo) bool {
			return data_info.Id == data_id
		})
		if data_info_idx < 0 {
			s.logger.With("data", data_id).Error("could not find data")
			panic("could not find data")
		}

		info[data_info_idx].Tags = tags
	}

	data_properties := make(map[lib.DataId][]Property)
	query_data_properties :=
		`SELECT _data, _key, _type, value FROM data_property_
		WHERE _data=ANY($1)`
	rows, _ = s.db.Conn.Query(s.ctx, query_data_properties, data_ids)
	data_property_rxs, err := pgx.CollectRows(rows, pgx.RowToStructByName[PropertyRx])
	for _, rx := range data_property_rxs {
		prop := Property{
			Key:   rx.Key,
			Type:  rx.Type,
			Value: rx.Value,
		}
		data_props, ok := data_properties[rx.Data]
		if ok {
			data_properties[rx.Data] = append(data_props, prop)
		} else {
			data_properties[rx.Data] = []Property{prop}
		}
	}
	for data, props := range data_properties {
		data_info_idx := slices.IndexFunc(info, func(data_info ProjectDataInfo) bool {
			return data_info.Id == data
		})
		if data_info_idx < 0 {
			s.logger.With("data", data).Error("could not find data")
			panic("could not find data")
		}

		info[data_info_idx].Properties = props
	}

	query_project_properties :=
		`SELECT _data, _key, _type, value FROM project_data_property_
		WHERE _project=$1 AND _data=ANY($2)`
	rows, _ = s.db.Conn.Query(s.ctx, query_project_properties, project_id, data_ids)
	// TODO

	note_count_query :=
		`SELECT _data, COUNT(*) FROM project_data_note_ 
		WHERE _project=$1, _data=ANY($2) AND (_creator=$3 OR visibility='public')
		GROUP BY _data`
	rows, _ = s.db.Conn.Query(s.ctx, note_count_query, project_id, data_ids, user_id)
	for rows.Next() {
		var data_id lib.DataId
		var count uint
		err := rows.Scan(&data_id, &count)
		if err != nil {
			s.logger.With(
				"error", err,
				"query", note_count_query,
				"data", data_ids,
				"user", user_id,
			).Error("could not get data note count")
			return nil, err
		}

		data_info_idx := slices.IndexFunc(info, func(data_info ProjectDataInfo) bool {
			return data_info.Id == data_id
		})
		if data_info_idx < 0 {
			s.logger.With("data", data_id).Error("could not find data")
			panic("could not find data")
		}

		info[data_info_idx].NoteCount = count
	}

	return info, nil
}

type ProjectWithUserPermission struct {
	Project     Project
	Permissions []ProjectPermission
}

// Get project resources with permissions.
// First return value are the project resources, if valid.
// Second return value is whether the resources are valid. i.e. If the resources were found.
// Third return value is any error.
func (s *ProjectService) GetProjectWithUserPermission(
	user_id lib.UserId,
	project_id lib.ProjectId,
) (ProjectWithUserPermission, bool, error) {
	project_query :=
		"SELECT _id, _creator, label, description, visibility FROM project_ WHERE _id=$1"
	rows, _ := s.db.Conn.Query(
		s.ctx,
		project_query,
		project_id,
	)
	project, err := pgx.CollectExactlyOneRow(
		rows,
		pgx.RowToStructByNameLax[Project],
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ProjectWithUserPermission{}, true, nil
		} else {
			s.logger.With(
				"error", err,
				"user", user_id,
				"project", project_id,
			).Error("could not get project")
			return ProjectWithUserPermission{}, false, err
		}
	}

	permissions, err := s.ProjectUserPermissions(project_id, user_id)
	if err != nil {
		return ProjectWithUserPermission{}, false, err
	}

	resource := ProjectWithUserPermission{
		Project:     project,
		Permissions: permissions,
	}

	return resource, true, nil
}

type FileInfo struct {
	Name string
	Size int64
	File *os.File
}

func (s *ProjectService) DataMembershipsCreate(memberships []ProjectDataMembershipRx) error {
	const numFields = 4
	args := make([]any, len(memberships)*numFields)
	var query strings.Builder
	query.WriteString(
		"INSERT INTO project_data_membership_ (_project, _data, _creator, label) VALUES ",
	)
	for idx, membership := range memberships {
		project_idx := idx * numFields
		data_idx := project_idx + 1
		creator_idx := data_idx + 1
		label_idx := creator_idx + 1

		args[project_idx] = membership.Project
		args[data_idx] = membership.Data
		args[creator_idx] = membership.Creator
		args[label_idx] = membership.Label

		if idx > 0 {
			query.WriteString(", ")
		}
		fmt.Fprintf(
			&query,
			"($%d, $%d, $%d, $%d)",
			project_idx+1,
			data_idx+1,
			creator_idx+1,
			label_idx+1,
		)
	}

	_, err := s.db.Conn.Exec(s.ctx, query.String(), args...)
	if err != nil {
		s.logger.With(
			"error", err,
			"memberships", memberships,
		).Error("could not create project data memberships")
		return err
	}

	return nil
}

type ProjectDataMembershipRx struct {
	Project lib.ProjectId `db:"_project"`
	Data    lib.DataId    `db:"_data"`
	Creator lib.UserId    `db:"_creator"`
	Label   *string       `db:"label"`
}

func (s *ProjectService) DataMembershipCreate(
	project lib.ProjectId,
	data lib.DataId,
	creator lib.UserId,
	label *string,
) error {
	query :=
		`INSERT INTO project_data_membership_ (_project, _data, _creator, label) 
		VALUES ($1, $2, $3, $4)`

	_, err := s.db.Conn.Exec(s.ctx, query, project, data, creator, label)
	if err != nil {
		s.logger.With(
			"error", err,
			"project", project,
			"data", data,
			"creator", creator,
			"label", label,
		).Error("could not create project data membership")
		return err
	}

	return nil
}

// Get project membership data for a data.
// First return value is the project data membership, if valid.
// Second return value is whether the membership is valid. i.e. If it was found.
// Third return value is any error.
func (s *ProjectService) DataMembership(project lib.ProjectId, data lib.DataId) (ProjectDataMembershipRx, bool, error) {
	query :=
		`SELECT _project, _data, _creator, label FROM project_data_membership_
		WHERE _project=$1 AND _data=$2`
	rows, _ := s.db.Conn.Query(s.ctx, query, project, data)
	membership, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[ProjectDataMembershipRx])
	if errors.Is(err, pgx.ErrNoRows) {
		return ProjectDataMembershipRx{}, false, nil
	}
	if err != nil {
		s.logger.With(
			"error", err,
			"project", project,
			"data", data,
		).Error("could not get project data membership")
		return ProjectDataMembershipRx{}, false, err
	}

	return membership, true, nil
}

func (s *ProjectService) ProjectDataMemberships(
	project lib.ProjectId,
	data []lib.DataId,
) ([]ProjectDataMembershipRx, error) {
	query :=
		`SELECT _project, _data, _creator, label FROM project_data_membership_
		WHERE _project=$1 AND _data=ANY($2)`
	rows, _ := s.db.Conn.Query(s.ctx, query, project, data)
	memberships, err := pgx.CollectRows(rows, pgx.RowToStructByName[ProjectDataMembershipRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"project", project,
			"data", data,
		).Error("could not get project data memberships")
		return nil, err
	}

	return memberships, nil
}

// Get all project memberships for the data.
func (s *ProjectService) DataMemberships(data []lib.DataId) ([]ProjectDataMembershipRx, error) {
	query :=
		`SELECT _project, _data, _creator, label FROM project_data_membership_
		WHERE _data=ANY($1)`
	rows, _ := s.db.Conn.Query(s.ctx, query, data)
	memberships, err := pgx.CollectRows(rows, pgx.RowToStructByName[ProjectDataMembershipRx])
	if err != nil {
		s.logger.With(
			"error", err,
			"data", data,
		).Error("could not get project data memberships")
		return nil, err
	}

	return memberships, nil
}
