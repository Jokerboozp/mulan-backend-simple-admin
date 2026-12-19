package asset

import "time"

// Dock 机巢台账领域模型（对应 PostGIS 表 mulan_docks）/ Dock domain model.
type Dock struct {
	ID              int64     `json:"id"`
	TenantID        int64     `json:"tenantId"`
	OrgUnitID       int64     `json:"orgUnitId"`
	DockSN          string    `json:"dockSn"`
	DockName        string    `json:"dockName"`
	DockType        string    `json:"dockType"`
	ModelCode       string    `json:"modelCode,omitempty"`
	FHWorkspaceID   string    `json:"fhWorkspaceId,omitempty"`
	LocationGeoJSON string    `json:"locationGeojson,omitempty"`
	AltitudeAslM    *float64  `json:"altitudeAslM,omitempty"`
	CoverageRadiusM float64   `json:"coverageRadiusM"`
	OnlineStatus    int16     `json:"onlineStatus"`
	Status          int16     `json:"status"`
	ExtJSON         string    `json:"extJson,omitempty"`
	Description     string    `json:"description,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// DockUpsertReq 机巢新增/修改请求 / Create or update dock request.
type DockUpsertReq struct {
	OrgUnitID       int64    `json:"orgUnitId"`
	DockSN          string   `json:"dockSn"`
	DockName        string   `json:"dockName"`
	DockType        string   `json:"dockType"`
	ModelCode       string   `json:"modelCode"`
	FHWorkspaceID   string   `json:"fhWorkspaceId"`
	Longitude       *float64 `json:"longitude"`
	Latitude        *float64 `json:"latitude"`
	AltitudeAslM    *float64 `json:"altitudeAslM"`
	CoverageRadiusM *float64 `json:"coverageRadiusM"`
	Status          *int16   `json:"status"`
	ExtJSON         string   `json:"extJson"`
	Description     string   `json:"description"`
}

// DockCoverageItem PostGIS ST_DWithin 机巢覆盖查询结果 / Covering dock match result.
type DockCoverageItem struct {
	ID              int64   `json:"id"`
	OrgUnitID       int64   `json:"orgUnitId"`
	DockSN          string  `json:"dockSn"`
	DockName        string  `json:"dockName"`
	DockType        string  `json:"dockType"`
	CoverageRadiusM float64 `json:"coverageRadiusM"`
	OnlineStatus    int16   `json:"onlineStatus"`
	Longitude       float64 `json:"longitude"`
	Latitude        float64 `json:"latitude"`
	DistanceM       float64 `json:"distanceM"`
}

// Drone 无人机台账领域模型（对应 mulan_drones）/ Drone domain model.
type Drone struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenantId"`
	OrgUnitID     int64     `json:"orgUnitId"`
	DroneSN       string    `json:"droneSn"`
	DroneCode     string    `json:"droneCode"`
	DroneName     string    `json:"droneName"`
	ModelCode     string    `json:"modelCode,omitempty"`
	DockID        *int64    `json:"dockId,omitempty"`
	PilotID       *int64    `json:"pilotId,omitempty"`
	ControlID     string    `json:"controlId,omitempty"`
	FHWorkspaceID string    `json:"fhWorkspaceId,omitempty"`
	OnlineStatus  int16     `json:"onlineStatus"`
	Status        int16     `json:"status"`
	ExtJSON       string    `json:"extJson,omitempty"`
	Description   string    `json:"description,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// DroneUpsertReq 无人机新增/修改请求 / Create or update drone request.
type DroneUpsertReq struct {
	OrgUnitID     int64  `json:"orgUnitId"`
	DroneSN       string `json:"droneSn"`
	DroneCode     string `json:"droneCode"`
	DroneName     string `json:"droneName"`
	ModelCode     string `json:"modelCode"`
	DockID        *int64 `json:"dockId"`
	PilotID       *int64 `json:"pilotId"`
	ControlID     string `json:"controlId"`
	FHWorkspaceID string `json:"fhWorkspaceId"`
	Status        *int16 `json:"status"`
	ExtJSON       string `json:"extJson"`
	Description   string `json:"description"`
}

// Payload 挂载载荷台账模型（对应 mulan_payloads）/ Payload domain model.
type Payload struct {
	ID          int64     `json:"id"`
	TenantID    int64     `json:"tenantId"`
	OrgUnitID   int64     `json:"orgUnitId"`
	PayloadSN   string    `json:"payloadSn"`
	PayloadName string    `json:"payloadName"`
	PayloadType string    `json:"payloadType"`
	DroneID     *int64    `json:"droneId,omitempty"`
	Status      int16     `json:"status"`
	SpecJSON    string    `json:"specJson,omitempty"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// PayloadUpsertReq 载荷新增/修改请求 / Create or update payload request.
type PayloadUpsertReq struct {
	OrgUnitID   int64  `json:"orgUnitId"`
	PayloadSN   string `json:"payloadSn"`
	PayloadName string `json:"payloadName"`
	PayloadType string `json:"payloadType"`
	DroneID     *int64 `json:"droneId"`
	Status      *int16 `json:"status"`
	SpecJSON    string `json:"specJson"`
	Description string `json:"description"`
}

// Pilot 飞手台账模型（对应 mulan_pilots）/ Pilot domain model.
type Pilot struct {
	ID                int64     `json:"id"`
	TenantID          int64     `json:"tenantId"`
	OrgUnitID         int64     `json:"orgUnitId"`
	UserID            *int64    `json:"userId,omitempty"`
	PilotName         string    `json:"pilotName"`
	LicenseNo         string    `json:"licenseNo,omitempty"`
	LicenseLevel      string    `json:"licenseLevel,omitempty"`
	LicenseExpireDate string    `json:"licenseExpireDate,omitempty"`
	Phone             string    `json:"phone,omitempty"`
	Status            int16     `json:"status"`
	Description       string    `json:"description,omitempty"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// PilotUpsertReq 飞手新增/修改请求 / Create or update pilot request.
type PilotUpsertReq struct {
	OrgUnitID         int64  `json:"orgUnitId"`
	UserID            *int64 `json:"userId"`
	PilotName         string `json:"pilotName"`
	LicenseNo         string `json:"licenseNo"`
	LicenseLevel      string `json:"licenseLevel"`
	LicenseExpireDate string `json:"licenseExpireDate"`
	Phone             string `json:"phone"`
	Status            *int16 `json:"status"`
	Description       string `json:"description"`
}

// Route 航线台账领域模型（对应 PostGIS 表 mulan_routes）/ Route domain model.
type Route struct {
	ID                   int64     `json:"id"`
	TenantID             int64     `json:"tenantId"`
	OrgUnitID            int64     `json:"orgUnitId"`
	RouteCode            string    `json:"routeCode"`
	RouteName            string    `json:"routeName"`
	RouteSource          string    `json:"routeSource"`
	FHWorkspaceID        string    `json:"fhWorkspaceId,omitempty"`
	FHWaylineID          string    `json:"fhWaylineId,omitempty"`
	KmzObjectKey         string    `json:"kmzObjectKey,omitempty"`
	GeomGeoJSON          string    `json:"geomGeojson,omitempty"`
	WaypointCount        int32     `json:"waypointCount"`
	LengthM              float64   `json:"lengthM"`
	EstimatedDurationSec int32     `json:"estimatedDurationSec"`
	Status               int16     `json:"status"`
	ExtJSON              string    `json:"extJson,omitempty"`
	Description          string    `json:"description,omitempty"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
}

// RouteUpsertReq 航线新增/修改请求 / Create or update route request.
type RouteUpsertReq struct {
	OrgUnitID            int64  `json:"orgUnitId"`
	RouteCode            string `json:"routeCode"`
	RouteName            string `json:"routeName"`
	RouteSource          string `json:"routeSource"`
	FHWorkspaceID        string `json:"fhWorkspaceId"`
	FHWaylineID          string `json:"fhWaylineId"`
	KmzObjectKey         string `json:"kmzObjectKey"`
	GeomGeoJSON          string `json:"geomGeojson"`
	EstimatedDurationSec int32  `json:"estimatedDurationSec"`
	Status               *int16 `json:"status"`
	ExtJSON              string `json:"extJson"`
	Description          string `json:"description"`
}

// Landmark 空间地标与行业要素模型（对应 PostGIS 表 mulan_landmarks）/ Spatial landmark model.
type Landmark struct {
	ID             int64     `json:"id"`
	TenantID       int64     `json:"tenantId"`
	OrgUnitID      int64     `json:"orgUnitId"`
	LandmarkCode   string    `json:"landmarkCode"`
	LandmarkName   string    `json:"landmarkName"`
	Category       string    `json:"category"`
	GeomGeoJSON    string    `json:"geomGeojson,omitempty"`
	PropertiesJSON string    `json:"propertiesJson,omitempty"`
	Status         int16     `json:"status"`
	Description    string    `json:"description,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// LandmarkUpsertReq 空间要素新增/修改请求 / Create or update landmark request.
type LandmarkUpsertReq struct {
	OrgUnitID      int64  `json:"orgUnitId"`
	LandmarkCode   string `json:"landmarkCode"`
	LandmarkName   string `json:"landmarkName"`
	Category       string `json:"category"`
	GeomGeoJSON    string `json:"geomGeojson"`
	PropertiesJSON string `json:"propertiesJson"`
	Status         *int16 `json:"status"`
	Description    string `json:"description"`
}

// LandmarkClipResult 机巢覆盖圆裁剪空间要素结果 / PostGIS ST_Intersection clip result.
type LandmarkClipResult struct {
	LandmarkID     int64  `json:"landmarkId"`
	DockID         int64  `json:"dockId"`
	Covered        bool   `json:"covered"`
	ClippedGeoJSON string `json:"clippedGeojson,omitempty"`
}
