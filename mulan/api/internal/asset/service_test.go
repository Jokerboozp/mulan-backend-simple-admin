package asset

import (
	"context"
	"errors"
	"testing"

	"github.com/suyuan32/simple-admin-core/mulan/api/internal/kit"
)

type stubRepo struct {
	createdDockReq *DockUpsertReq
	coveringItems  []*DockCoverageItem
	clippedGeoJSON string
	intersecting   []*Route
}

func (s *stubRepo) ListDocks(context.Context, int64, kit.PageQuery) ([]*Dock, int64, error) {
	return nil, 0, nil
}
func (s *stubRepo) GetDock(context.Context, int64, int64) (*Dock, error) { return nil, nil }
func (s *stubRepo) CreateDock(_ context.Context, _ kit.Operator, req *DockUpsertReq) (int64, error) {
	s.createdDockReq = req
	return 101, nil
}
func (s *stubRepo) UpdateDock(context.Context, kit.Operator, int64, *DockUpsertReq) error { return nil }
func (s *stubRepo) DeleteDock(context.Context, kit.Operator, int64) error                 { return nil }
func (s *stubRepo) ListCoveringDocks(context.Context, int64, float64, float64, string) ([]*DockCoverageItem, error) {
	return s.coveringItems, nil
}

func (s *stubRepo) ListDrones(context.Context, int64, kit.PageQuery) ([]*Drone, int64, error) {
	return nil, 0, nil
}
func (s *stubRepo) GetDrone(context.Context, int64, int64) (*Drone, error) { return nil, nil }
func (s *stubRepo) CreateDrone(context.Context, kit.Operator, *DroneUpsertReq) (int64, error) {
	return 0, nil
}
func (s *stubRepo) UpdateDrone(context.Context, kit.Operator, int64, *DroneUpsertReq) error {
	return nil
}
func (s *stubRepo) DeleteDrone(context.Context, kit.Operator, int64) error { return nil }

func (s *stubRepo) ListPayloads(context.Context, int64, kit.PageQuery) ([]*Payload, int64, error) {
	return nil, 0, nil
}
func (s *stubRepo) CreatePayload(context.Context, kit.Operator, *PayloadUpsertReq) (int64, error) {
	return 0, nil
}
func (s *stubRepo) DeletePayload(context.Context, kit.Operator, int64) error { return nil }

func (s *stubRepo) ListPilots(context.Context, int64, kit.PageQuery) ([]*Pilot, int64, error) {
	return nil, 0, nil
}
func (s *stubRepo) CreatePilot(context.Context, kit.Operator, *PilotUpsertReq) (int64, error) {
	return 0, nil
}
func (s *stubRepo) DeletePilot(context.Context, kit.Operator, int64) error { return nil }

func (s *stubRepo) ListRoutes(context.Context, int64, kit.PageQuery) ([]*Route, int64, error) {
	return nil, 0, nil
}
func (s *stubRepo) GetRoute(context.Context, int64, int64) (*Route, error) { return nil, nil }
func (s *stubRepo) CreateRoute(context.Context, kit.Operator, *RouteUpsertReq) (int64, error) {
	return 0, nil
}
func (s *stubRepo) UpdateRoute(context.Context, kit.Operator, int64, *RouteUpsertReq) error {
	return nil
}
func (s *stubRepo) DeleteRoute(context.Context, kit.Operator, int64) error { return nil }
func (s *stubRepo) ListIntersectingRoutes(context.Context, int64, string) ([]*Route, error) {
	return s.intersecting, nil
}

func (s *stubRepo) ListLandmarks(context.Context, int64, kit.PageQuery) ([]*Landmark, int64, error) {
	return nil, 0, nil
}
func (s *stubRepo) GetLandmark(context.Context, int64, int64) (*Landmark, error) { return nil, nil }
func (s *stubRepo) CreateLandmark(context.Context, kit.Operator, *LandmarkUpsertReq) (int64, error) {
	return 0, nil
}
func (s *stubRepo) UpdateLandmark(context.Context, kit.Operator, int64, *LandmarkUpsertReq) error {
	return nil
}
func (s *stubRepo) DeleteLandmark(context.Context, kit.Operator, int64) error { return nil }
func (s *stubRepo) ClipLandmarkByDock(context.Context, int64, int64, int64) (string, error) {
	return s.clippedGeoJSON, nil
}

func TestCreateDockNormalizesDefaultsAndValidatesCoords(t *testing.T) {
	repo := &stubRepo{}
	svc := NewService(repo)
	lng := 114.3055
	lat := 30.5928

	id, err := svc.CreateDock(context.Background(), kit.Operator{UserID: 1}, &DockUpsertReq{
		DockSN:    "DOCK-001",
		DockName:  "武汉测试机巢",
		Longitude: &lng,
		Latitude:  &lat,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 101 {
		t.Fatalf("expected id 101, got %d", id)
	}
	if repo.createdDockReq.DockType != "FIXED" {
		t.Fatalf("expected default dockType FIXED, got %s", repo.createdDockReq.DockType)
	}
	if repo.createdDockReq.CoverageRadiusM == nil || *repo.createdDockReq.CoverageRadiusM != 5000.0 {
		t.Fatalf("expected default coverageRadiusM 5000, got %v", repo.createdDockReq.CoverageRadiusM)
	}

	_, err = svc.CreateDock(context.Background(), kit.Operator{}, &DockUpsertReq{
		DockSN:    "DOCK-002",
		DockName:  "半截坐标",
		Longitude: &lng,
	})
	if !errors.Is(err, kit.ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest for half coordinates, got %v", err)
	}
}

func TestListCoveringDocksValidationAndDelegation(t *testing.T) {
	repo := &stubRepo{
		coveringItems: []*DockCoverageItem{
			{ID: 1, DockSN: "DOCK-001", DistanceM: 1200.5, CoverageRadiusM: 5000},
		},
	}
	svc := NewService(repo)

	if _, err := svc.ListCoveringDocks(context.Background(), 0, 181, 30, ""); !errors.Is(err, kit.ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest for invalid lng, got %v", err)
	}
	if _, err := svc.ListCoveringDocks(context.Background(), 0, 114, -95, ""); !errors.Is(err, kit.ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest for invalid lat, got %v", err)
	}

	items, err := svc.ListCoveringDocks(context.Background(), 0, 114.3, 30.6, "FIXED")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 || items[0].DockSN != "DOCK-001" {
		t.Fatalf("unexpected items: %+v", items)
	}
}

func TestClipLandmarkByDock(t *testing.T) {
	repo := &stubRepo{clippedGeoJSON: `{"type":"LineString","coordinates":[[114.3,30.6],[114.31,30.61]]}`}
	svc := NewService(repo)

	if _, err := svc.ClipLandmarkByDock(context.Background(), 0, 0, 1); !errors.Is(err, kit.ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest for non-positive landmarkId, got %v", err)
	}

	res, err := svc.ClipLandmarkByDock(context.Background(), 0, 10, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Covered || res.ClippedGeoJSON == "" {
		t.Fatalf("expected covered=true, got %+v", res)
	}

	repo.clippedGeoJSON = ""
	res2, err := svc.ClipLandmarkByDock(context.Background(), 0, 10, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res2.Covered {
		t.Fatalf("expected covered=false when clipped geojson is empty")
	}
}

func TestListIntersectingRoutesRequiresGeoJSON(t *testing.T) {
	svc := NewService(&stubRepo{})
	if _, err := svc.ListIntersectingRoutes(context.Background(), 0, "   "); !errors.Is(err, kit.ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest for blank GeoJSON, got %v", err)
	}
}
