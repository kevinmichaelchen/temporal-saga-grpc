// Package service implements this service's API handlers.
package service

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	licenseConnect "buf.build/gen/go/kevinmichaelchen/licenseapis/connectrpc/go/v2/license/v1beta1/licensev1beta1connect"
	licensev1beta1 "buf.build/gen/go/kevinmichaelchen/licenseapis/protocolbuffers/go/license/v1beta1"
	"connectrpc.com/connect/v2"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/license/db"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/api"
)

var _ licenseConnect.LicenseServiceHandler = (*Service)(nil)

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

// CreateLicense - Creates a new license.
func (s *Service) CreateLicense(
	ctx context.Context,
	req *licensev1beta1.CreateLicenseRequest,
) (*licensev1beta1.CreateLicenseResponse, error) {
	slog.Info("Creating License...",
		"id", req.GetId(),
		"user_id", req.GetUserId(),
		"start", req.GetStart(),
		"end", req.GetEnd(),
	)

	recordID, err := s.queries.UpsertLicense(ctx, db.UpsertLicenseParams{
		ID:        req.GetId(),
		StartTime: req.GetStart().AsTime(),
		EndTime:   req.GetEnd().AsTime(),
		UserID:    req.GetUserId(),
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeUnknown, "unable to insert record").WithCause(err)
	}

	slog.Info("Successfully created License.",
		"id", req.GetId(),
		"user_id", req.GetUserId(),
		"start", req.GetStart(),
		"end", req.GetEnd(),
	)

	res := &licensev1beta1.CreateLicenseResponse{
		License: &licensev1beta1.License{
			Id:     recordID,
			Start:  timestamppb.New(req.GetStart().AsTime()),
			End:    timestamppb.New(req.GetEnd().AsTime()),
			UserId: req.GetUserId(),
		},
	}

	api.SetVersionHeader(ctx)

	return res, nil
}

// GetLicense - Gets a License.
func (s *Service) GetLicense(
	ctx context.Context,
	req *licensev1beta1.GetLicenseRequest,
) (*licensev1beta1.GetLicenseResponse, error) {
	record, err := s.queries.GetLicense(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, connect.NewError(connect.CodeNotFound, "unable to retrieve item").WithCause(err)
		}

		return nil, connect.NewError(connect.CodeUnknown, "unable to retrieve item").WithCause(err)
	}

	return &licensev1beta1.GetLicenseResponse{
		License: &licensev1beta1.License{
			Id:     record.ID,
			Start:  timestamppb.New(record.StartTime),
			End:    timestamppb.New(record.EndTime),
			UserId: record.UserID,
		},
	}, nil
}

// ListLicenses - Lists licenses.
func (s *Service) ListLicenses(
	ctx context.Context,
	req *licensev1beta1.ListLicensesRequest,
) (*licensev1beta1.ListLicensesResponse, error) {
	// TODO account for parent and page_token fields
	items, err := s.queries.ListLicenses(ctx, max(1, req.GetPageSize()))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, connect.NewError(connect.CodeNotFound, "unable to retrieve items").WithCause(err)
		}

		return nil, connect.NewError(connect.CodeUnknown, "unable to retrieve items").WithCause(err)
	}

	var licenses []*licensev1beta1.License
	for _, item := range items {
		licenses = append(licenses, &licensev1beta1.License{
			Id:     item.ID,
			Start:  timestamppb.New(item.StartTime),
			End:    timestamppb.New(item.EndTime),
			UserId: item.UserID,
		})
	}

	return &licensev1beta1.ListLicensesResponse{
		Licenses: licenses,
	}, nil
}
