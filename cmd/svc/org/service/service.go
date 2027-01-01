// Package service implements this service's API handlers.
package service

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	orgConnect "buf.build/gen/go/kevinmichaelchen/orgapis/connectrpc/go/v2/org/v1beta1/orgv1beta1connect"
	orgPB "buf.build/gen/go/kevinmichaelchen/orgapis/protocolbuffers/go/org/v1beta1"
	"connectrpc.com/connect/v2"

	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/org/db"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/api"
)

var _ orgConnect.OrgServiceHandler = (*Service)(nil)

// Service - A controller for our business logic.
type Service struct {
	queries *db.Queries
}

// NewService - Returns a new Service.
func NewService(conn *sql.DB) *Service {
	return &Service{
		queries: db.New(conn),
	}
}

// CreateOrg - Creates a new org.
func (s *Service) CreateOrg(
	ctx context.Context,
	req *orgPB.CreateOrgRequest,
) (*orgPB.CreateOrgResponse, error) {
	slog.Info("Creating Org...",
		"id", req.GetId(),
		"name", req.GetName(),
	)

	recordID, err := s.queries.UpsertOrg(ctx, db.UpsertOrgParams{
		ID:   req.GetId(),
		Name: sql.NullString{String: req.GetName(), Valid: true},
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, "unable to insert record").WithCause(err)
	}

	slog.Info("Successfully created Org.",
		"id", req.GetId(),
		"name", req.GetName(),
	)

	res := &orgPB.CreateOrgResponse{
		Org: &orgPB.Org{
			Id:   recordID,
			Name: req.GetName(),
		},
	}

	api.SetVersionHeader(ctx)

	return res, nil
}

// GetOrg - Gets an org.
func (s *Service) GetOrg(
	ctx context.Context,
	req *orgPB.GetOrgRequest,
) (*orgPB.GetOrgResponse, error) {
	slog.Info("Retrieving Org...",
		"id", req.GetId(),
	)

	record, err := s.queries.GetOrg(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, connect.NewError(connect.CodeNotFound, "unable to retrieve item").WithCause(err)
		}

		return nil, connect.NewError(connect.CodeInternal, "unable to retrieve item").WithCause(err)
	}

	slog.Info("Successfully retrieved Org...",
		"id", req.GetId(),
	)

	return &orgPB.GetOrgResponse{
		Org: &orgPB.Org{
			Id:   record.ID,
			Name: record.Name.String,
		},
	}, nil
}

// ListOrgs - Lists orgs.
func (s *Service) ListOrgs(
	ctx context.Context,
	req *orgPB.ListOrgsRequest,
) (*orgPB.ListOrgsResponse, error) {
	// TODO account for parent and page_token fields
	items, err := s.queries.ListOrgs(ctx, max(1, req.GetPageSize()))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, connect.NewError(connect.CodeNotFound, "unable to retrieve items").WithCause(err)
		}

		return nil, connect.NewError(connect.CodeUnknown, "unable to retrieve items").WithCause(err)
	}

	var orgs []*orgPB.Org
	for _, item := range items {
		orgs = append(orgs, &orgPB.Org{
			Id:   item.ID,
			Name: item.Name.String,
		})
	}

	return &orgPB.ListOrgsResponse{
		Orgs: orgs,
	}, nil
}
