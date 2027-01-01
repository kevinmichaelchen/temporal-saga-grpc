// Package service implements this service's API handlers.
package service

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	profileConnect "buf.build/gen/go/kevinmichaelchen/profileapis/connectrpc/go/v2/profile/v1beta1/profilev1beta1connect"
	profilePB "buf.build/gen/go/kevinmichaelchen/profileapis/protocolbuffers/go/profile/v1beta1"
	"connectrpc.com/connect/v2"

	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/profile/db"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/api"
)

var _ profileConnect.ProfileServiceHandler = (*Service)(nil)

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

// CreateProfile - Creates a new user profile.
func (s *Service) CreateProfile(
	ctx context.Context,
	req *profilePB.CreateProfileRequest,
) (*profilePB.CreateProfileResponse, error) {
	slog.Info("Creating Profile...",
		"id", req.GetId(),
		"org_id", req.GetOrgId(),
		"full_name", req.GetFullName(),
	)

	recordID, err := s.queries.UpsertProfile(ctx, db.UpsertProfileParams{
		ID:       req.GetId(),
		FullName: sql.NullString{String: req.GetFullName(), Valid: true},
		OrgID:    req.GetOrgId(),
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeUnknown, "unable to insert record").WithCause(err)
	}

	slog.Info("Successfully created Profile.",
		"id", req.GetId(),
		"org_id", req.GetOrgId(),
		"full_name", req.GetFullName(),
	)

	res := &profilePB.CreateProfileResponse{
		Profile: &profilePB.Profile{
			Id:       recordID,
			FullName: req.GetFullName(),
			OrgId:    req.GetOrgId(),
		},
	}

	api.SetVersionHeader(ctx)

	return res, nil
}

// GetProfile - Gets a profile.
func (s *Service) GetProfile(
	ctx context.Context,
	req *profilePB.GetProfileRequest,
) (*profilePB.GetProfileResponse, error) {
	record, err := s.queries.GetProfile(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, connect.NewError(connect.CodeNotFound, "unable to retrieve item").WithCause(err)
		}

		return nil, connect.NewError(connect.CodeUnknown, "unable to retrieve item").WithCause(err)
	}

	return &profilePB.GetProfileResponse{
		Profile: &profilePB.Profile{
			Id:       record.ID,
			FullName: record.FullName.String,
			OrgId:    record.OrgID,
		},
	}, nil
}

// ListProfiles - Lists profiles.
func (s *Service) ListProfiles(
	ctx context.Context,
	req *profilePB.ListProfilesRequest,
) (*profilePB.ListProfilesResponse, error) {
	// TODO account for parent and page_token fields
	items, err := s.queries.ListProfiles(ctx, max(1, req.GetPageSize()))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, connect.NewError(connect.CodeNotFound, "unable to retrieve items").WithCause(err)
		}

		return nil, connect.NewError(connect.CodeUnknown, "unable to retrieve items").WithCause(err)
	}

	var profiles []*profilePB.Profile
	for _, item := range items {
		profiles = append(profiles, &profilePB.Profile{
			Id:       item.ID,
			FullName: item.FullName.String,
			OrgId:    item.OrgID,
		})
	}

	return &profilePB.ListProfilesResponse{
		Profiles: profiles,
	}, nil
}
