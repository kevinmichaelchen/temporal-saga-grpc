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
	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"

	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/org/models"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/api"
)

var _ orgConnect.OrgServiceHandler = (*Service)(nil)

// Service - A controller for our business logic.
type Service struct {
	db *sql.DB
}

// NewService - Returns a new Service.
func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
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

	org := models.Org{
		ID:   req.GetId(),
		Name: null.StringFrom(req.GetName()),
	}

	err := org.Upsert(ctx, s.db, true, []string{models.OrgColumns.ID}, boil.Infer(), boil.Infer())
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, "unable to insert record").WithCause(err)
	}

	slog.Info("Successfully created Org.",
		"id", req.GetId(),
		"name", req.GetName(),
	)

	res := &orgPB.CreateOrgResponse{
		Org: &orgPB.Org{
			Id:   org.ID,
			Name: org.Name.String,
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

	record, err := models.FindOrg(ctx, s.db, req.GetId())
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
	var mods []qm.QueryMod
	// TODO account for parent and page_token fields
	mods = append(mods, qm.Limit(max(1, int(req.GetPageSize()))))

	items, err := models.Orgs(mods...).All(ctx, s.db)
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
