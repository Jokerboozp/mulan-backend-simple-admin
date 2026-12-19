package asset

import (
	"context"
	"fmt"
	"strings"

	"github.com/suyuan32/simple-admin-core/mulan/api/internal/kit"
)

const defaultCoverageRadiusM = 5000.0

// Service 低空资源台账业务服务（含 PostGIS 覆盖匹配与几何裁剪）/ Asset domain service.
type Service struct {
	repo Repo
}

// NewService 创建资源台账业务服务 / Construct asset service.
func NewService(repo Repo) *Service {
	return &Service{repo: repo}
}

// Repo 暴露仓储供 CRUD 处理器调用 / Expose repository for standard CRUD handlers.
func (s *Service) Repo() Repo {
	return s.repo
}

// CreateDock 校验并新增机巢 / Validate and create a dock.
func (s *Service) CreateDock(ctx context.Context, op kit.Operator, req *DockUpsertReq) (int64, error) {
	if err := normalizeDockReq(req); err != nil {
		return 0, err
	}
	return s.repo.CreateDock(ctx, op, req)
}

// UpdateDock 校验并修改机巢 / Validate and update a dock.
func (s *Service) UpdateDock(ctx context.Context, op kit.Operator, id int64, req *DockUpsertReq) error {
	if err := normalizeDockReq(req); err != nil {
		return err
	}
	return s.repo.UpdateDock(ctx, op, id, req)
}

// ListCoveringDocks 校验 WGS84 坐标并执行 PostGIS ST_DWithin 覆盖机巢检索 /
// Validate WGS84 point and query docks whose coverage radius covers it.
func (s *Service) ListCoveringDocks(ctx context.Context, tenantID int64, lng, lat float64, dockType string) ([]*DockCoverageItem, error) {
	if lng < -180 || lng > 180 {
		return nil, fmt.Errorf("%w: longitude must be in [-180, 180]", kit.ErrBadRequest)
	}
	if lat < -90 || lat > 90 {
		return nil, fmt.Errorf("%w: latitude must be in [-90, 90]", kit.ErrBadRequest)
	}
	return s.repo.ListCoveringDocks(ctx, tenantID, lng, lat, dockType)
}

// CreateDrone 校验并新增无人机 / Validate and create a drone.
func (s *Service) CreateDrone(ctx context.Context, op kit.Operator, req *DroneUpsertReq) (int64, error) {
	if err := normalizeDroneReq(req); err != nil {
		return 0, err
	}
	return s.repo.CreateDrone(ctx, op, req)
}

// UpdateDrone 校验并修改无人机 / Validate and update a drone.
func (s *Service) UpdateDrone(ctx context.Context, op kit.Operator, id int64, req *DroneUpsertReq) error {
	if err := normalizeDroneReq(req); err != nil {
		return err
	}
	return s.repo.UpdateDrone(ctx, op, id, req)
}

// CreatePayload 校验并新增载荷 / Validate and create a payload.
func (s *Service) CreatePayload(ctx context.Context, op kit.Operator, req *PayloadUpsertReq) (int64, error) {
	if req == nil || strings.TrimSpace(req.PayloadSN) == "" || strings.TrimSpace(req.PayloadName) == "" || strings.TrimSpace(req.PayloadType) == "" {
		return 0, fmt.Errorf("%w: payloadSn, payloadName, payloadType are required", kit.ErrBadRequest)
	}
	req.Status = defaultStatus(req.Status)
	return s.repo.CreatePayload(ctx, op, req)
}

// CreatePilot 校验并新增飞手 / Validate and create a pilot.
func (s *Service) CreatePilot(ctx context.Context, op kit.Operator, req *PilotUpsertReq) (int64, error) {
	if req == nil || strings.TrimSpace(req.PilotName) == "" {
		return 0, fmt.Errorf("%w: pilotName is required", kit.ErrBadRequest)
	}
	req.Status = defaultStatus(req.Status)
	return s.repo.CreatePilot(ctx, op, req)
}

// CreateRoute 校验并新增航线 / Validate and create a route.
func (s *Service) CreateRoute(ctx context.Context, op kit.Operator, req *RouteUpsertReq) (int64, error) {
	if err := normalizeRouteReq(req); err != nil {
		return 0, err
	}
	return s.repo.CreateRoute(ctx, op, req)
}

// UpdateRoute 校验并修改航线 / Validate and update a route.
func (s *Service) UpdateRoute(ctx context.Context, op kit.Operator, id int64, req *RouteUpsertReq) error {
	if err := normalizeRouteReq(req); err != nil {
		return err
	}
	return s.repo.UpdateRoute(ctx, op, id, req)
}

// ListIntersectingRoutes 校验区域 GeoJSON 并查询相交启用航线 /
// Validate region GeoJSON and list intersecting routes.
func (s *Service) ListIntersectingRoutes(ctx context.Context, tenantID int64, regionGeoJSON string) ([]*Route, error) {
	if strings.TrimSpace(regionGeoJSON) == "" {
		return nil, fmt.Errorf("%w: region GeoJSON is required", kit.ErrBadRequest)
	}
	return s.repo.ListIntersectingRoutes(ctx, tenantID, strings.TrimSpace(regionGeoJSON))
}

// CreateLandmark 校验并新增空间地标 / Validate and create a landmark.
func (s *Service) CreateLandmark(ctx context.Context, op kit.Operator, req *LandmarkUpsertReq) (int64, error) {
	if req == nil || strings.TrimSpace(req.LandmarkCode) == "" || strings.TrimSpace(req.LandmarkName) == "" || strings.TrimSpace(req.Category) == "" || strings.TrimSpace(req.GeomGeoJSON) == "" {
		return 0, fmt.Errorf("%w: landmarkCode, landmarkName, category, geomGeojson are required", kit.ErrBadRequest)
	}
	req.Status = defaultStatus(req.Status)
	return s.repo.CreateLandmark(ctx, op, req)
}

// UpdateLandmark 校验并修改空间地标 / Validate and update a landmark.
func (s *Service) UpdateLandmark(ctx context.Context, op kit.Operator, id int64, req *LandmarkUpsertReq) error {
	if req == nil || strings.TrimSpace(req.LandmarkCode) == "" || strings.TrimSpace(req.LandmarkName) == "" || strings.TrimSpace(req.Category) == "" {
		return fmt.Errorf("%w: landmarkCode, landmarkName, category are required", kit.ErrBadRequest)
	}
	req.Status = defaultStatus(req.Status)
	return s.repo.UpdateLandmark(ctx, op, id, req)
}

// ClipLandmarkByDock 计算机巢服务圆对河道/林区要素的 PostGIS 裁剪结果 /
// Clip landmark geometry by dock spherical coverage buffer.
func (s *Service) ClipLandmarkByDock(ctx context.Context, tenantID, landmarkID, dockID int64) (*LandmarkClipResult, error) {
	if landmarkID <= 0 || dockID <= 0 {
		return nil, fmt.Errorf("%w: landmarkId and dockId must be positive", kit.ErrBadRequest)
	}
	clipped, err := s.repo.ClipLandmarkByDock(ctx, tenantID, landmarkID, dockID)
	if err != nil {
		return nil, err
	}
	return &LandmarkClipResult{
		LandmarkID:     landmarkID,
		DockID:         dockID,
		Covered:        strings.TrimSpace(clipped) != "",
		ClippedGeoJSON: clipped,
	}, nil
}

func normalizeDockReq(req *DockUpsertReq) error {
	if req == nil || strings.TrimSpace(req.DockSN) == "" || strings.TrimSpace(req.DockName) == "" {
		return fmt.Errorf("%w: dockSn and dockName are required", kit.ErrBadRequest)
	}
	if (req.Longitude == nil) != (req.Latitude == nil) {
		return fmt.Errorf("%w: longitude and latitude must be provided together", kit.ErrBadRequest)
	}
	if req.Longitude != nil && (*req.Longitude < -180 || *req.Longitude > 180) {
		return fmt.Errorf("%w: longitude out of range [-180, 180]", kit.ErrBadRequest)
	}
	if req.Latitude != nil && (*req.Latitude < -90 || *req.Latitude > 90) {
		return fmt.Errorf("%w: latitude out of range [-90, 90]", kit.ErrBadRequest)
	}
	if strings.TrimSpace(req.DockType) == "" {
		req.DockType = "FIXED"
	}
	if req.CoverageRadiusM == nil {
		r := defaultCoverageRadiusM
		req.CoverageRadiusM = &r
	} else if *req.CoverageRadiusM <= 0 {
		return fmt.Errorf("%w: coverageRadiusM must be positive", kit.ErrBadRequest)
	}
	req.Status = defaultStatus(req.Status)
	return nil
}

func normalizeDroneReq(req *DroneUpsertReq) error {
	if req == nil || strings.TrimSpace(req.DroneSN) == "" || strings.TrimSpace(req.DroneCode) == "" || strings.TrimSpace(req.DroneName) == "" {
		return fmt.Errorf("%w: droneSn, droneCode, droneName are required", kit.ErrBadRequest)
	}
	req.Status = defaultStatus(req.Status)
	return nil
}

func normalizeRouteReq(req *RouteUpsertReq) error {
	if req == nil || strings.TrimSpace(req.RouteCode) == "" || strings.TrimSpace(req.RouteName) == "" {
		return fmt.Errorf("%w: routeCode and routeName are required", kit.ErrBadRequest)
	}
	if strings.TrimSpace(req.RouteSource) == "" {
		req.RouteSource = "DJI_CLOUD"
	}
	req.Status = defaultStatus(req.Status)
	return nil
}

func defaultStatus(s *int16) *int16 {
	if s != nil {
		return s
	}
	v := int16(1)
	return &v
}
