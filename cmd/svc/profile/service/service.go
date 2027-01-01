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
	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"

	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/profile/models"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/api"
)

var _ profileConnect.ProfileServiceHandler = (*Service)(nil)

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

	profile := models.Profile{
		ID:       req.GetId(),
		FullName: null.StringFrom(req.GetFullName()),
		OrgID:    req.GetOrgId(),
	}

	err := profile.Upsert(ctx, s.db, true, []string{models.ProfileColumns.ID}, boil.Infer(), boil.Infer())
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
			Id:       profile.ID,
			FullName: profile.FullName.String,
			OrgId:    profile.OrgID,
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
	record, err := models.FindProfile(ctx, s.db, req.GetId())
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
	var mods []qm.QueryMod
	// TODO account for parent and page_token fields
	mods = append(mods, qm.Limit(max(1, int(req.GetPageSize()))))

	items, err := models.Profiles(mods...).All(ctx, s.db)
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
