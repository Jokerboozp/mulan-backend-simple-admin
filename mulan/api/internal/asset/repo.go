package asset

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/suyuan32/simple-admin-core/mulan/api/internal/kit"
)

// Repo 低空资源台账仓储接口（PostgreSQL + PostGIS）/ Asset ledger repository contract.
type Repo interface {
	ListDocks(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Dock, int64, error)
	GetDock(ctx context.Context, tenantID, id int64) (*Dock, error)
	CreateDock(ctx context.Context, op kit.Operator, req *DockUpsertReq) (int64, error)
	UpdateDock(ctx context.Context, op kit.Operator, id int64, req *DockUpsertReq) error
	DeleteDock(ctx context.Context, op kit.Operator, id int64) error
	ListCoveringDocks(ctx context.Context, tenantID int64, lng, lat float64, dockType string) ([]*DockCoverageItem, error)

	ListDrones(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Drone, int64, error)
	GetDrone(ctx context.Context, tenantID, id int64) (*Drone, error)
	CreateDrone(ctx context.Context, op kit.Operator, req *DroneUpsertReq) (int64, error)
	UpdateDrone(ctx context.Context, op kit.Operator, id int64, req *DroneUpsertReq) error
	DeleteDrone(ctx context.Context, op kit.Operator, id int64) error

	ListPayloads(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Payload, int64, error)
	CreatePayload(ctx context.Context, op kit.Operator, req *PayloadUpsertReq) (int64, error)
	DeletePayload(ctx context.Context, op kit.Operator, id int64) error

	ListPilots(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Pilot, int64, error)
	CreatePilot(ctx context.Context, op kit.Operator, req *PilotUpsertReq) (int64, error)
	DeletePilot(ctx context.Context, op kit.Operator, id int64) error

	ListRoutes(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Route, int64, error)
	GetRoute(ctx context.Context, tenantID, id int64) (*Route, error)
	CreateRoute(ctx context.Context, op kit.Operator, req *RouteUpsertReq) (int64, error)
	UpdateRoute(ctx context.Context, op kit.Operator, id int64, req *RouteUpsertReq) error
	DeleteRoute(ctx context.Context, op kit.Operator, id int64) error
	ListIntersectingRoutes(ctx context.Context, tenantID int64, regionGeoJSON string) ([]*Route, error)

	ListLandmarks(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Landmark, int64, error)
	GetLandmark(ctx context.Context, tenantID, id int64) (*Landmark, error)
	CreateLandmark(ctx context.Context, op kit.Operator, req *LandmarkUpsertReq) (int64, error)
	UpdateLandmark(ctx context.Context, op kit.Operator, id int64, req *LandmarkUpsertReq) error
	DeleteLandmark(ctx context.Context, op kit.Operator, id int64) error
	ClipLandmarkByDock(ctx context.Context, tenantID, landmarkID, dockID int64) (string, error)
}

type pgRepo struct {
	db *sql.DB
}

// NewPGRepo 创建基于共享 *sql.DB 的 PostgreSQL + PostGIS 资源台账仓储 / Create PostgreSQL/PostGIS repo.
func NewPGRepo(db *sql.DB) Repo {
	return &pgRepo{db: db}
}

func (r *pgRepo) ensureDB() error {
	if r.db == nil {
		return errors.New("postgres database handle is not initialized")
	}
	return nil
}

// ──────────────────────────── Dock ────────────────────────────

func (r *pgRepo) ListDocks(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Dock, int64, error) {
	if err := r.ensureDB(); err != nil {
		return nil, 0, err
	}
	where := "WHERE deleted_at IS NULL AND tenant_id = $1"
	args := []any{tenantID}
	idx := 2
	if q.Keyword != "" {
		where += fmt.Sprintf(" AND (dock_sn ILIKE $%d OR dock_name ILIKE $%d OR COALESCE(model_code,'') ILIKE $%d)", idx, idx, idx)
		args = append(args, "%"+q.Keyword+"%")
		idx++
	}
	if q.Status != nil {
		where += fmt.Sprintf(" AND status = $%d", idx)
		args = append(args, *q.Status)
		idx++
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM mulan_docks "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT id, tenant_id, org_unit_id, dock_sn, dock_name, dock_type,
		       COALESCE(model_code,''), COALESCE(fh_workspace_id,''),
		       COALESCE(ST_AsGeoJSON(location),''), altitude_asl_m, coverage_radius_m,
		       online_status, status, ext_json::text, COALESCE(description,''),
		       created_at, updated_at
		FROM mulan_docks %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, where, idx, idx+1)
	args = append(args, q.PageSize, q.Offset())

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]*Dock, 0)
	for rows.Next() {
		var d Dock
		if err = rows.Scan(
			&d.ID, &d.TenantID, &d.OrgUnitID, &d.DockSN, &d.DockName, &d.DockType,
			&d.ModelCode, &d.FHWorkspaceID, &d.LocationGeoJSON, &d.AltitudeAslM,
			&d.CoverageRadiusM, &d.OnlineStatus, &d.Status, &d.ExtJSON, &d.Description,
			&d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, &d)
	}
	return items, total, rows.Err()
}

func (r *pgRepo) GetDock(ctx context.Context, tenantID, id int64) (*Dock, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}
	var d Dock
	err := r.db.QueryRowContext(ctx, `
		SELECT id, tenant_id, org_unit_id, dock_sn, dock_name, dock_type,
		       COALESCE(model_code,''), COALESCE(fh_workspace_id,''),
		       COALESCE(ST_AsGeoJSON(location),''), altitude_asl_m, coverage_radius_m,
		       online_status, status, ext_json::text, COALESCE(description,''),
		       created_at, updated_at
		FROM mulan_docks
		WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL`, id, tenantID,
	).Scan(
		&d.ID, &d.TenantID, &d.OrgUnitID, &d.DockSN, &d.DockName, &d.DockType,
		&d.ModelCode, &d.FHWorkspaceID, &d.LocationGeoJSON, &d.AltitudeAslM,
		&d.CoverageRadiusM, &d.OnlineStatus, &d.Status, &d.ExtJSON, &d.Description,
		&d.CreatedAt, &d.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: dock %d", kit.ErrNotFound, id)
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *pgRepo) CreateDock(ctx context.Context, op kit.Operator, req *DockUpsertReq) (int64, error) {
	if err := r.ensureDB(); err != nil {
		return 0, err
	}
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO mulan_docks (
			tenant_id, org_unit_id, dock_sn, dock_name, dock_type, model_code, fh_workspace_id,
			location, altitude_asl_m, coverage_radius_m, status, ext_json, description,
			created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, NULLIF($6,''), NULLIF($7,''),
			CASE WHEN $8::double precision IS NOT NULL AND $9::double precision IS NOT NULL
			     THEN ST_SetSRID(ST_MakePoint($8::double precision, $9::double precision), 4326)
			     ELSE NULL END,
			$10, $11, $12, $13::jsonb, NULLIF($14,''),
			$15, $15
		) RETURNING id`,
		op.TenantID, pickOrg(req.OrgUnitID, op.DeptID), req.DockSN, req.DockName, req.DockType,
		req.ModelCode, req.FHWorkspaceID, req.Longitude, req.Latitude,
		req.AltitudeAslM, *req.CoverageRadiusM, *req.Status, defaultJSON(req.ExtJSON), req.Description,
		op.UserID,
	).Scan(&id)
	return id, mapPGError(err)
}

func (r *pgRepo) UpdateDock(ctx context.Context, op kit.Operator, id int64, req *DockUpsertReq) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE mulan_docks
		SET org_unit_id = $1, dock_sn = $2, dock_name = $3, dock_type = $4,
		    model_code = NULLIF($5,''), fh_workspace_id = NULLIF($6,''),
		    location = CASE WHEN $7::double precision IS NOT NULL AND $8::double precision IS NOT NULL
		                    THEN ST_SetSRID(ST_MakePoint($7::double precision, $8::double precision), 4326)
		                    ELSE location END,
		    altitude_asl_m = $9, coverage_radius_m = $10, status = $11,
		    ext_json = $12::jsonb, description = NULLIF($13,''),
		    updated_by = $14, updated_at = NOW()
		WHERE id = $15 AND tenant_id = $16 AND deleted_at IS NULL`,
		pickOrg(req.OrgUnitID, op.DeptID), req.DockSN, req.DockName, req.DockType,
		req.ModelCode, req.FHWorkspaceID, req.Longitude, req.Latitude,
		req.AltitudeAslM, *req.CoverageRadiusM, *req.Status, defaultJSON(req.ExtJSON),
		req.Description, op.UserID, id, op.TenantID,
	)
	if err != nil {
		return mapPGError(err)
	}
	return ensureAffected(res, id)
}

func (r *pgRepo) DeleteDock(ctx context.Context, op kit.Operator, id int64) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE mulan_docks SET deleted_at = NOW(), updated_by = $1 WHERE id = $2 AND tenant_id = $3 AND deleted_at IS NULL`,
		op.UserID, id, op.TenantID)
	if err != nil {
		return err
	}
	return ensureAffected(res, id)
}

func (r *pgRepo) ListCoveringDocks(ctx context.Context, tenantID int64, lng, lat float64, dockType string) ([]*DockCoverageItem, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, org_unit_id, dock_sn, dock_name, dock_type, coverage_radius_m, online_status,
		       ST_X(location) AS longitude, ST_Y(location) AS latitude,
		       ROUND(CAST(ST_Distance(
		           location::geography,
		           ST_SetSRID(ST_MakePoint($2, $3), 4326)::geography
		       ) AS numeric), 2) AS distance_m
		FROM mulan_docks
		WHERE deleted_at IS NULL AND status = 1 AND tenant_id = $1 AND location IS NOT NULL
		  AND ($4 = '' OR dock_type = $4)
		  AND ST_DWithin(
		      location::geography,
		      ST_SetSRID(ST_MakePoint($2, $3), 4326)::geography,
		      coverage_radius_m
		  )
		ORDER BY distance_m ASC`, tenantID, lng, lat, strings.TrimSpace(dockType))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]*DockCoverageItem, 0)
	for rows.Next() {
		var item DockCoverageItem
		if err = rows.Scan(
			&item.ID, &item.OrgUnitID, &item.DockSN, &item.DockName, &item.DockType,
			&item.CoverageRadiusM, &item.OnlineStatus, &item.Longitude, &item.Latitude, &item.DistanceM,
		); err != nil {
			return nil, err
		}
		items = append(items, &item)
	}
	return items, rows.Err()
}

// ──────────────────────────── Drone ────────────────────────────

func (r *pgRepo) ListDrones(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Drone, int64, error) {
	if err := r.ensureDB(); err != nil {
		return nil, 0, err
	}
	where := "WHERE deleted_at IS NULL AND tenant_id = $1"
	args := []any{tenantID}
	idx := 2
	if q.Keyword != "" {
		where += fmt.Sprintf(" AND (drone_sn ILIKE $%d OR drone_code ILIKE $%d OR drone_name ILIKE $%d)", idx, idx, idx)
		args = append(args, "%"+q.Keyword+"%")
		idx++
	}
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM mulan_drones "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := fmt.Sprintf(`
		SELECT id, tenant_id, org_unit_id, drone_sn, drone_code, drone_name,
		       COALESCE(model_code,''), dock_id, pilot_id, COALESCE(control_id,''),
		       COALESCE(fh_workspace_id,''), online_status, status, ext_json::text,
		       COALESCE(description,''), created_at, updated_at
		FROM mulan_drones %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, where, idx, idx+1)
	args = append(args, q.PageSize, q.Offset())
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]*Drone, 0)
	for rows.Next() {
		var d Drone
		if err = rows.Scan(
			&d.ID, &d.TenantID, &d.OrgUnitID, &d.DroneSN, &d.DroneCode, &d.DroneName,
			&d.ModelCode, &d.DockID, &d.PilotID, &d.ControlID, &d.FHWorkspaceID,
			&d.OnlineStatus, &d.Status, &d.ExtJSON, &d.Description, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, &d)
	}
	return items, total, rows.Err()
}

func (r *pgRepo) GetDrone(ctx context.Context, tenantID, id int64) (*Drone, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}
	var d Drone
	err := r.db.QueryRowContext(ctx, `
		SELECT id, tenant_id, org_unit_id, drone_sn, drone_code, drone_name,
		       COALESCE(model_code,''), dock_id, pilot_id, COALESCE(control_id,''),
		       COALESCE(fh_workspace_id,''), online_status, status, ext_json::text,
		       COALESCE(description,''), created_at, updated_at
		FROM mulan_drones WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL`, id, tenantID,
	).Scan(
		&d.ID, &d.TenantID, &d.OrgUnitID, &d.DroneSN, &d.DroneCode, &d.DroneName,
		&d.ModelCode, &d.DockID, &d.PilotID, &d.ControlID, &d.FHWorkspaceID,
		&d.OnlineStatus, &d.Status, &d.ExtJSON, &d.Description, &d.CreatedAt, &d.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: drone %d", kit.ErrNotFound, id)
	}
	return &d, err
}

func (r *pgRepo) CreateDrone(ctx context.Context, op kit.Operator, req *DroneUpsertReq) (int64, error) {
	if err := r.ensureDB(); err != nil {
		return 0, err
	}
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO mulan_drones (
			tenant_id, org_unit_id, drone_sn, drone_code, drone_name, model_code,
			dock_id, pilot_id, control_id, fh_workspace_id, status, ext_json, description,
			created_by, updated_by
		) VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),$7,$8,NULLIF($9,''),NULLIF($10,''),$11,$12::jsonb,NULLIF($13,''),$14,$14)
		RETURNING id`,
		op.TenantID, pickOrg(req.OrgUnitID, op.DeptID), req.DroneSN, req.DroneCode, req.DroneName,
		req.ModelCode, req.DockID, req.PilotID, req.ControlID, req.FHWorkspaceID,
		*req.Status, defaultJSON(req.ExtJSON), req.Description, op.UserID,
	).Scan(&id)
	return id, mapPGError(err)
}

func (r *pgRepo) UpdateDrone(ctx context.Context, op kit.Operator, id int64, req *DroneUpsertReq) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE mulan_drones
		SET org_unit_id=$1, drone_sn=$2, drone_code=$3, drone_name=$4, model_code=NULLIF($5,''),
		    dock_id=$6, pilot_id=$7, control_id=NULLIF($8,''), fh_workspace_id=NULLIF($9,''),
		    status=$10, ext_json=$11::jsonb, description=NULLIF($12,''), updated_by=$13, updated_at=NOW()
		WHERE id=$14 AND tenant_id=$15 AND deleted_at IS NULL`,
		pickOrg(req.OrgUnitID, op.DeptID), req.DroneSN, req.DroneCode, req.DroneName, req.ModelCode,
		req.DockID, req.PilotID, req.ControlID, req.FHWorkspaceID,
		*req.Status, defaultJSON(req.ExtJSON), req.Description, op.UserID, id, op.TenantID,
	)
	if err != nil {
		return mapPGError(err)
	}
	return ensureAffected(res, id)
}

func (r *pgRepo) DeleteDrone(ctx context.Context, op kit.Operator, id int64) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE mulan_drones SET deleted_at = NOW(), updated_by = $1 WHERE id = $2 AND tenant_id = $3 AND deleted_at IS NULL`,
		op.UserID, id, op.TenantID)
	if err != nil {
		return err
	}
	return ensureAffected(res, id)
}

// ──────────────────────────── Payload & Pilot ────────────────────────────

func (r *pgRepo) ListPayloads(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Payload, int64, error) {
	if err := r.ensureDB(); err != nil {
		return nil, 0, err
	}
	var total int64
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM mulan_payloads WHERE deleted_at IS NULL AND tenant_id = $1`, tenantID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, org_unit_id, payload_sn, payload_name, payload_type,
		       drone_id, status, spec_json::text, COALESCE(description,''), created_at, updated_at
		FROM mulan_payloads WHERE deleted_at IS NULL AND tenant_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tenantID, q.PageSize, q.Offset())
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]*Payload, 0)
	for rows.Next() {
		var p Payload
		if err = rows.Scan(&p.ID, &p.TenantID, &p.OrgUnitID, &p.PayloadSN, &p.PayloadName, &p.PayloadType,
			&p.DroneID, &p.Status, &p.SpecJSON, &p.Description, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, &p)
	}
	return items, total, rows.Err()
}

func (r *pgRepo) CreatePayload(ctx context.Context, op kit.Operator, req *PayloadUpsertReq) (int64, error) {
	if err := r.ensureDB(); err != nil {
		return 0, err
	}
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO mulan_payloads (tenant_id, org_unit_id, payload_sn, payload_name, payload_type, drone_id, status, spec_json, description, created_by, updated_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,NULLIF($9,''),$10,$10) RETURNING id`,
		op.TenantID, pickOrg(req.OrgUnitID, op.DeptID), req.PayloadSN, req.PayloadName, req.PayloadType,
		req.DroneID, *req.Status, defaultJSON(req.SpecJSON), req.Description, op.UserID,
	).Scan(&id)
	return id, mapPGError(err)
}

func (r *pgRepo) DeletePayload(ctx context.Context, op kit.Operator, id int64) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE mulan_payloads SET deleted_at = NOW(), updated_by = $1 WHERE id = $2 AND tenant_id = $3 AND deleted_at IS NULL`,
		op.UserID, id, op.TenantID)
	if err != nil {
		return err
	}
	return ensureAffected(res, id)
}

func (r *pgRepo) ListPilots(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Pilot, int64, error) {
	if err := r.ensureDB(); err != nil {
		return nil, 0, err
	}
	var total int64
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM mulan_pilots WHERE deleted_at IS NULL AND tenant_id = $1`, tenantID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, org_unit_id, user_id, pilot_name, COALESCE(license_no,''),
		       COALESCE(license_level,''), COALESCE(license_expire_date::text,''), COALESCE(phone,''),
		       status, COALESCE(description,''), created_at, updated_at
		FROM mulan_pilots WHERE deleted_at IS NULL AND tenant_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tenantID, q.PageSize, q.Offset())
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]*Pilot, 0)
	for rows.Next() {
		var p Pilot
		if err = rows.Scan(&p.ID, &p.TenantID, &p.OrgUnitID, &p.UserID, &p.PilotName, &p.LicenseNo,
			&p.LicenseLevel, &p.LicenseExpireDate, &p.Phone, &p.Status, &p.Description, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, &p)
	}
	return items, total, rows.Err()
}

func (r *pgRepo) CreatePilot(ctx context.Context, op kit.Operator, req *PilotUpsertReq) (int64, error) {
	if err := r.ensureDB(); err != nil {
		return 0, err
	}
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO mulan_pilots (tenant_id, org_unit_id, user_id, pilot_name, license_no, license_level, license_expire_date, phone, status, description, created_by, updated_by)
		VALUES ($1,$2,$3,$4,NULLIF($5,''),NULLIF($6,''),NULLIF($7,'')::date,NULLIF($8,''),$9,NULLIF($10,''),$11,$11) RETURNING id`,
		op.TenantID, pickOrg(req.OrgUnitID, op.DeptID), req.UserID, req.PilotName, req.LicenseNo,
		req.LicenseLevel, req.LicenseExpireDate, req.Phone, *req.Status, req.Description, op.UserID,
	).Scan(&id)
	return id, mapPGError(err)
}

func (r *pgRepo) DeletePilot(ctx context.Context, op kit.Operator, id int64) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE mulan_pilots SET deleted_at = NOW(), updated_by = $1 WHERE id = $2 AND tenant_id = $3 AND deleted_at IS NULL`,
		op.UserID, id, op.TenantID)
	if err != nil {
		return err
	}
	return ensureAffected(res, id)
}

// ──────────────────────────── Route (PostGIS 3D LineStringZ) ────────────────────────────

func (r *pgRepo) ListRoutes(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Route, int64, error) {
	if err := r.ensureDB(); err != nil {
		return nil, 0, err
	}
	var total int64
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM mulan_routes WHERE deleted_at IS NULL AND tenant_id = $1`, tenantID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, org_unit_id, route_code, route_name, route_source,
		       COALESCE(fh_workspace_id,''), COALESCE(fh_wayline_id,''), COALESCE(kmz_object_key,''),
		       COALESCE(ST_AsGeoJSON(geom),''), waypoint_count, length_m, estimated_duration_sec,
		       status, ext_json::text, COALESCE(description,''), created_at, updated_at
		FROM mulan_routes WHERE deleted_at IS NULL AND tenant_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tenantID, q.PageSize, q.Offset())
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]*Route, 0)
	for rows.Next() {
		var rt Route
		if err = rows.Scan(
			&rt.ID, &rt.TenantID, &rt.OrgUnitID, &rt.RouteCode, &rt.RouteName, &rt.RouteSource,
			&rt.FHWorkspaceID, &rt.FHWaylineID, &rt.KmzObjectKey, &rt.GeomGeoJSON,
			&rt.WaypointCount, &rt.LengthM, &rt.EstimatedDurationSec, &rt.Status,
			&rt.ExtJSON, &rt.Description, &rt.CreatedAt, &rt.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, &rt)
	}
	return items, total, rows.Err()
}

func (r *pgRepo) GetRoute(ctx context.Context, tenantID, id int64) (*Route, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}
	var rt Route
	err := r.db.QueryRowContext(ctx, `
		SELECT id, tenant_id, org_unit_id, route_code, route_name, route_source,
		       COALESCE(fh_workspace_id,''), COALESCE(fh_wayline_id,''), COALESCE(kmz_object_key,''),
		       COALESCE(ST_AsGeoJSON(geom),''), waypoint_count, length_m, estimated_duration_sec,
		       status, ext_json::text, COALESCE(description,''), created_at, updated_at
		FROM mulan_routes WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL`, id, tenantID,
	).Scan(
		&rt.ID, &rt.TenantID, &rt.OrgUnitID, &rt.RouteCode, &rt.RouteName, &rt.RouteSource,
		&rt.FHWorkspaceID, &rt.FHWaylineID, &rt.KmzObjectKey, &rt.GeomGeoJSON,
		&rt.WaypointCount, &rt.LengthM, &rt.EstimatedDurationSec, &rt.Status,
		&rt.ExtJSON, &rt.Description, &rt.CreatedAt, &rt.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: route %d", kit.ErrNotFound, id)
	}
	return &rt, err
}

func (r *pgRepo) CreateRoute(ctx context.Context, op kit.Operator, req *RouteUpsertReq) (int64, error) {
	if err := r.ensureDB(); err != nil {
		return 0, err
	}
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO mulan_routes (
			tenant_id, org_unit_id, route_code, route_name, route_source,
			fh_workspace_id, fh_wayline_id, kmz_object_key,
			geom, waypoint_count, length_m, estimated_duration_sec,
			status, ext_json, description, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, NULLIF($6,''), NULLIF($7,''), NULLIF($8,''),
			CASE WHEN $9 <> '' THEN ST_Force3DZ(ST_SetSRID(ST_GeomFromGeoJSON($9), 4326)) ELSE NULL END,
			CASE WHEN $9 <> '' THEN ST_NPoints(ST_GeomFromGeoJSON($9)) ELSE 0 END,
			CASE WHEN $9 <> '' THEN ROUND(CAST(ST_Length(ST_SetSRID(ST_GeomFromGeoJSON($9), 4326)::geography) AS numeric), 2) ELSE 0 END,
			$10, $11, $12::jsonb, NULLIF($13,''), $14, $14
		) RETURNING id`,
		op.TenantID, pickOrg(req.OrgUnitID, op.DeptID), req.RouteCode, req.RouteName, req.RouteSource,
		req.FHWorkspaceID, req.FHWaylineID, req.KmzObjectKey, strings.TrimSpace(req.GeomGeoJSON),
		req.EstimatedDurationSec, *req.Status, defaultJSON(req.ExtJSON), req.Description, op.UserID,
	).Scan(&id)
	return id, mapPGError(err)
}

func (r *pgRepo) UpdateRoute(ctx context.Context, op kit.Operator, id int64, req *RouteUpsertReq) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE mulan_routes
		SET org_unit_id=$1, route_code=$2, route_name=$3, route_source=$4,
		    fh_workspace_id=NULLIF($5,''), fh_wayline_id=NULLIF($6,''), kmz_object_key=NULLIF($7,''),
		    geom=CASE WHEN $8 <> '' THEN ST_Force3DZ(ST_SetSRID(ST_GeomFromGeoJSON($8), 4326)) ELSE geom END,
		    waypoint_count=CASE WHEN $8 <> '' THEN ST_NPoints(ST_GeomFromGeoJSON($8)) ELSE waypoint_count END,
		    length_m=CASE WHEN $8 <> '' THEN ROUND(CAST(ST_Length(ST_SetSRID(ST_GeomFromGeoJSON($8), 4326)::geography) AS numeric), 2) ELSE length_m END,
		    estimated_duration_sec=$9, status=$10, ext_json=$11::jsonb, description=NULLIF($12,''),
		    updated_by=$13, updated_at=NOW()
		WHERE id=$14 AND tenant_id=$15 AND deleted_at IS NULL`,
		pickOrg(req.OrgUnitID, op.DeptID), req.RouteCode, req.RouteName, req.RouteSource,
		req.FHWorkspaceID, req.FHWaylineID, req.KmzObjectKey, strings.TrimSpace(req.GeomGeoJSON),
		req.EstimatedDurationSec, *req.Status, defaultJSON(req.ExtJSON), req.Description,
		op.UserID, id, op.TenantID,
	)
	if err != nil {
		return mapPGError(err)
	}
	return ensureAffected(res, id)
}

func (r *pgRepo) DeleteRoute(ctx context.Context, op kit.Operator, id int64) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE mulan_routes SET deleted_at = NOW(), updated_by = $1 WHERE id = $2 AND tenant_id = $3 AND deleted_at IS NULL`,
		op.UserID, id, op.TenantID)
	if err != nil {
		return err
	}
	return ensureAffected(res, id)
}

func (r *pgRepo) ListIntersectingRoutes(ctx context.Context, tenantID int64, regionGeoJSON string) ([]*Route, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, org_unit_id, route_code, route_name, route_source,
		       COALESCE(fh_workspace_id,''), COALESCE(fh_wayline_id,''), COALESCE(kmz_object_key,''),
		       COALESCE(ST_AsGeoJSON(geom),''), waypoint_count, length_m, estimated_duration_sec,
		       status, ext_json::text, COALESCE(description,''), created_at, updated_at
		FROM mulan_routes
		WHERE deleted_at IS NULL AND status = 1 AND tenant_id = $1 AND geom IS NOT NULL
		  AND ST_Intersects(geom, ST_SetSRID(ST_GeomFromGeoJSON($2), 4326))
		ORDER BY created_at DESC`, tenantID, regionGeoJSON)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]*Route, 0)
	for rows.Next() {
		var rt Route
		if err = rows.Scan(
			&rt.ID, &rt.TenantID, &rt.OrgUnitID, &rt.RouteCode, &rt.RouteName, &rt.RouteSource,
			&rt.FHWorkspaceID, &rt.FHWaylineID, &rt.KmzObjectKey, &rt.GeomGeoJSON,
			&rt.WaypointCount, &rt.LengthM, &rt.EstimatedDurationSec, &rt.Status,
			&rt.ExtJSON, &rt.Description, &rt.CreatedAt, &rt.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, &rt)
	}
	return items, rows.Err()
}

// ──────────────────────────── Landmark (PostGIS Geometry + Clip) ────────────────────────────

func (r *pgRepo) ListLandmarks(ctx context.Context, tenantID int64, q kit.PageQuery) ([]*Landmark, int64, error) {
	if err := r.ensureDB(); err != nil {
		return nil, 0, err
	}
	var total int64
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM mulan_landmarks WHERE deleted_at IS NULL AND tenant_id = $1`, tenantID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, org_unit_id, landmark_code, landmark_name, category,
		       COALESCE(ST_AsGeoJSON(geom),''), properties_json::text, status,
		       COALESCE(description,''), created_at, updated_at
		FROM mulan_landmarks WHERE deleted_at IS NULL AND tenant_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tenantID, q.PageSize, q.Offset())
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]*Landmark, 0)
	for rows.Next() {
		var lm Landmark
		if err = rows.Scan(&lm.ID, &lm.TenantID, &lm.OrgUnitID, &lm.LandmarkCode, &lm.LandmarkName,
			&lm.Category, &lm.GeomGeoJSON, &lm.PropertiesJSON, &lm.Status, &lm.Description,
			&lm.CreatedAt, &lm.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, &lm)
	}
	return items, total, rows.Err()
}

func (r *pgRepo) GetLandmark(ctx context.Context, tenantID, id int64) (*Landmark, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}
	var lm Landmark
	err := r.db.QueryRowContext(ctx, `
		SELECT id, tenant_id, org_unit_id, landmark_code, landmark_name, category,
		       COALESCE(ST_AsGeoJSON(geom),''), properties_json::text, status,
		       COALESCE(description,''), created_at, updated_at
		FROM mulan_landmarks WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL`, id, tenantID,
	).Scan(&lm.ID, &lm.TenantID, &lm.OrgUnitID, &lm.LandmarkCode, &lm.LandmarkName,
		&lm.Category, &lm.GeomGeoJSON, &lm.PropertiesJSON, &lm.Status, &lm.Description,
		&lm.CreatedAt, &lm.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: landmark %d", kit.ErrNotFound, id)
	}
	return &lm, err
}

func (r *pgRepo) CreateLandmark(ctx context.Context, op kit.Operator, req *LandmarkUpsertReq) (int64, error) {
	if err := r.ensureDB(); err != nil {
		return 0, err
	}
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO mulan_landmarks (
			tenant_id, org_unit_id, landmark_code, landmark_name, category,
			geom, properties_json, status, description, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5,
			ST_SetSRID(ST_GeomFromGeoJSON($6), 4326),
			$7::jsonb, $8, NULLIF($9,''), $10, $10
		) RETURNING id`,
		op.TenantID, pickOrg(req.OrgUnitID, op.DeptID), req.LandmarkCode, req.LandmarkName, req.Category,
		req.GeomGeoJSON, defaultJSON(req.PropertiesJSON), *req.Status, req.Description, op.UserID,
	).Scan(&id)
	return id, mapPGError(err)
}

func (r *pgRepo) UpdateLandmark(ctx context.Context, op kit.Operator, id int64, req *LandmarkUpsertReq) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE mulan_landmarks
		SET org_unit_id=$1, landmark_code=$2, landmark_name=$3, category=$4,
		    geom=CASE WHEN $5 <> '' THEN ST_SetSRID(ST_GeomFromGeoJSON($5), 4326) ELSE geom END,
		    properties_json=$6::jsonb, status=$7, description=NULLIF($8,''),
		    updated_by=$9, updated_at=NOW()
		WHERE id=$10 AND tenant_id=$11 AND deleted_at IS NULL`,
		pickOrg(req.OrgUnitID, op.DeptID), req.LandmarkCode, req.LandmarkName, req.Category,
		strings.TrimSpace(req.GeomGeoJSON), defaultJSON(req.PropertiesJSON), *req.Status,
		req.Description, op.UserID, id, op.TenantID,
	)
	if err != nil {
		return mapPGError(err)
	}
	return ensureAffected(res, id)
}

func (r *pgRepo) DeleteLandmark(ctx context.Context, op kit.Operator, id int64) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE mulan_landmarks SET deleted_at = NOW(), updated_by = $1 WHERE id = $2 AND tenant_id = $3 AND deleted_at IS NULL`,
		op.UserID, id, op.TenantID)
	if err != nil {
		return err
	}
	return ensureAffected(res, id)
}

func (r *pgRepo) ClipLandmarkByDock(ctx context.Context, tenantID, landmarkID, dockID int64) (string, error) {
	if err := r.ensureDB(); err != nil {
		return "", err
	}
	var clipped sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT ST_AsGeoJSON(
			ST_Intersection(
				l.geom,
				ST_Buffer(d.location::geography, d.coverage_radius_m)::geometry
			)
		)
		FROM mulan_landmarks l
		INNER JOIN mulan_docks d ON d.id = $3 AND d.tenant_id = $1 AND d.deleted_at IS NULL
		WHERE l.id = $2 AND l.tenant_id = $1 AND l.deleted_at IS NULL
		  AND l.geom IS NOT NULL AND d.location IS NOT NULL
		  AND ST_Intersects(l.geom, ST_Buffer(d.location::geography, d.coverage_radius_m)::geometry)`,
		tenantID, landmarkID, dockID,
	).Scan(&clipped)
	if errors.Is(err, sql.ErrNoRows) || !clipped.Valid {
		return "", nil
	}
	return clipped.String, err
}

func pickOrg(reqOrg, opOrg int64) int64 {
	if reqOrg > 0 {
		return reqOrg
	}
	return opOrg
}

func defaultJSON(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return "{}"
	}
	return raw
}

func ensureAffected(res sql.Result, id int64) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: id=%d", kit.ErrNotFound, id)
	}
	return nil
}

func mapPGError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "23505") || strings.Contains(msg, "duplicate key") {
		return fmt.Errorf("%w: duplicate unique key", kit.ErrConflict)
	}
	return err
}
