package service

import (
	"context"
	"fmt"
	"log/slog"
	"syredb/database"
	"syredb/query"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type QueryService struct {
	ctx          context.Context
	logger       *slog.Logger
	db           *database.DBConnection
	data_service *DataService
}

func NewQueryService(
	ctx context.Context,
	logger *slog.Logger,
	db *database.DBConnection,
	data_service *DataService,
) *QueryService {
	return &QueryService{
		ctx:          ctx,
		logger:       logger,
		db:           db,
		data_service: data_service,
	}
}

// Get ids of data matching the query expressions.
func (s *QueryService) QueryData(user uuid.UUID, exprs []query.Expr) (uuid.UUIDs, error) {
	q := query.BuildQuery(user, exprs)
	rows, _ := s.db.Conn.Query(s.ctx, q.Sql.String(), q.Args...)
	data, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		s.logger.With("error", err).Error("could not query data")
		return nil, err
	}
	return data, nil
}

// Get ids of data matching the query expressions.
func (s *QueryService) QueryDataScan(user uuid.UUID, exprs []query.Expr, limit int, offset int, orderby []OrderClause) (uuid.UUIDs, error) {
	q := query.BuildQuery(user, exprs)
	fmt.Fprintf(
		&q.Sql,
		" LIMIT $%d OFFSET $%d",
		len(q.Args)+1,
		len(q.Args)+2,
	)
	q.Args = append(q.Args, limit)
	q.Args = append(q.Args, offset)

	if len(orderby) > 0 {
		fmt.Fprintf(
			&q.Sql,
			" ORDER BY ",
		)
		for idx, clause := range orderby {
			if idx > 0 {
				q.Sql.WriteString(", ")
			}

			fmt.Fprintf(
				&q.Sql,
				"$%d $%d",
				len(q.Args)+1,
				len(q.Args)+2,
			)
			q.Args = append(q.Args, clause.Column)
			q.Args = append(q.Args, clause.Direction)
		}
	}

	rows, _ := s.db.Conn.Query(s.ctx, q.Sql.String(), q.Args...)
	data, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		s.logger.With("error", err).Error("could not query data")
		return nil, err
	}
	return data, nil
}

// Get ids of data n the project matching the query expressions.
func (s *QueryService) QueryProjectData(user uuid.UUID, project uuid.UUID, exprs []query.Expr) (uuid.UUIDs, error) {
	q := query.BuildProjectQuery(user, project, exprs)
	rows, _ := s.db.Conn.Query(s.ctx, q.Sql.String(), q.Args...)
	data, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		s.logger.With("error", err).Error("could not query project data")
		return nil, err
	}
	return data, nil
}
