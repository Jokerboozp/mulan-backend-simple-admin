-- ============================================================================
-- 木兰低空平台 V4（GoWind Admin 版）PostgreSQL 16 + PostGIS 3.4 建表脚本
-- 对齐 GoWind 底座约定：tenant_id / org_unit_id / created_by / created_at / updated_by / updated_at / deleted_at
-- ============================================================================

CREATE EXTENSION IF NOT EXISTS postgis;

-- ----------------------------------------------------------------------------
-- 1. 低空资源台账域（mulan/asset）
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS mulan_docks (
    id                BIGSERIAL               PRIMARY KEY,
    tenant_id         BIGINT                  NOT NULL DEFAULT 0,
    org_unit_id       BIGINT                  NOT NULL DEFAULT 0,
    dock_sn           VARCHAR(64)             NOT NULL,
    dock_name         VARCHAR(100)            NOT NULL,
    dock_type         VARCHAR(16)             NOT NULL DEFAULT 'FIXED',
    model_code        VARCHAR(64),
    fh_workspace_id   VARCHAR(64),
    location          geometry(Point, 4326),
    altitude_asl_m    DOUBLE PRECISION,
    coverage_radius_m DOUBLE PRECISION        NOT NULL DEFAULT 5000,
    online_status     SMALLINT                NOT NULL DEFAULT 0,
    status            SMALLINT                NOT NULL DEFAULT 1,
    ext_json          JSONB                   NOT NULL DEFAULT '{}'::jsonb,
    description       VARCHAR(500),
    created_by        BIGINT                  NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ             NOT NULL DEFAULT NOW(),
    updated_by        BIGINT                  NOT NULL DEFAULT 0,
    updated_at        TIMESTAMPTZ             NOT NULL DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_docks_sn ON mulan_docks (tenant_id, dock_sn) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_docks_org      ON mulan_docks (org_unit_id);
CREATE INDEX IF NOT EXISTS idx_mulan_docks_location ON mulan_docks USING GIST (location);
COMMENT ON TABLE mulan_docks IS '机巢台账表（PostGIS 点位与服务半径）';

CREATE TABLE IF NOT EXISTS mulan_drones (
    id              BIGSERIAL    PRIMARY KEY,
    tenant_id       BIGINT       NOT NULL DEFAULT 0,
    org_unit_id     BIGINT       NOT NULL DEFAULT 0,
    drone_sn        VARCHAR(64)  NOT NULL,
    drone_code      VARCHAR(64)  NOT NULL,
    drone_name      VARCHAR(100) NOT NULL,
    model_code      VARCHAR(64),
    dock_id         BIGINT,
    pilot_id        BIGINT,
    control_id      VARCHAR(64),
    fh_workspace_id VARCHAR(64),
    online_status   SMALLINT     NOT NULL DEFAULT 0,
    status          SMALLINT     NOT NULL DEFAULT 1,
    ext_json        JSONB        NOT NULL DEFAULT '{}'::jsonb,
    description     VARCHAR(500),
    created_by      BIGINT       NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_by      BIGINT       NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_drones_sn   ON mulan_drones (tenant_id, drone_sn) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_drones_code ON mulan_drones (tenant_id, drone_code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_drones_org        ON mulan_drones (org_unit_id);
CREATE INDEX IF NOT EXISTS idx_mulan_drones_dock       ON mulan_drones (dock_id);
CREATE INDEX IF NOT EXISTS idx_mulan_drones_control    ON mulan_drones (control_id);
COMMENT ON TABLE mulan_drones IS '无人机台账表';

CREATE TABLE IF NOT EXISTS mulan_payloads (
    id           BIGSERIAL    PRIMARY KEY,
    tenant_id    BIGINT       NOT NULL DEFAULT 0,
    org_unit_id  BIGINT       NOT NULL DEFAULT 0,
    payload_sn   VARCHAR(64)  NOT NULL,
    payload_name VARCHAR(100) NOT NULL,
    payload_type VARCHAR(32)  NOT NULL,
    drone_id     BIGINT,
    status       SMALLINT     NOT NULL DEFAULT 1,
    spec_json    JSONB        NOT NULL DEFAULT '{}'::jsonb,
    description  VARCHAR(500),
    created_by   BIGINT       NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_by   BIGINT       NOT NULL DEFAULT 0,
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_payloads_sn ON mulan_payloads (tenant_id, payload_sn) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_payloads_drone    ON mulan_payloads (drone_id);
COMMENT ON TABLE mulan_payloads IS '挂载载荷台账表';

CREATE TABLE IF NOT EXISTS mulan_pilots (
    id                  BIGSERIAL    PRIMARY KEY,
    tenant_id           BIGINT       NOT NULL DEFAULT 0,
    org_unit_id         BIGINT       NOT NULL DEFAULT 0,
    user_id             BIGINT,
    pilot_name          VARCHAR(64)  NOT NULL,
    license_no          VARCHAR(64),
    license_level       VARCHAR(32),
    license_expire_date DATE,
    phone               VARCHAR(32),
    status              SMALLINT     NOT NULL DEFAULT 1,
    description         VARCHAR(500),
    created_by          BIGINT       NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_by          BIGINT       NOT NULL DEFAULT 0,
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_mulan_pilots_org  ON mulan_pilots (org_unit_id);
CREATE INDEX IF NOT EXISTS idx_mulan_pilots_user ON mulan_pilots (user_id);
COMMENT ON TABLE mulan_pilots IS '飞手台账表';

CREATE TABLE IF NOT EXISTS mulan_routes (
    id                     BIGSERIAL                    PRIMARY KEY,
    tenant_id              BIGINT                       NOT NULL DEFAULT 0,
    org_unit_id            BIGINT                       NOT NULL DEFAULT 0,
    route_code             VARCHAR(64)                  NOT NULL,
    route_name             VARCHAR(128)                 NOT NULL,
    route_source           VARCHAR(24)                  NOT NULL DEFAULT 'DJI_CLOUD',
    fh_workspace_id        VARCHAR(64),
    fh_wayline_id          VARCHAR(64),
    kmz_object_key         VARCHAR(500),
    geom                   geometry(LineStringZ, 4326),
    waypoint_count         INTEGER                      NOT NULL DEFAULT 0,
    length_m               DOUBLE PRECISION             NOT NULL DEFAULT 0,
    estimated_duration_sec INTEGER                      NOT NULL DEFAULT 0,
    status                 SMALLINT                     NOT NULL DEFAULT 1,
    ext_json               JSONB                        NOT NULL DEFAULT '{}'::jsonb,
    description            VARCHAR(500),
    created_by             BIGINT                       NOT NULL DEFAULT 0,
    created_at             TIMESTAMPTZ                  NOT NULL DEFAULT NOW(),
    updated_by             BIGINT                       NOT NULL DEFAULT 0,
    updated_at             TIMESTAMPTZ                  NOT NULL DEFAULT NOW(),
    deleted_at             TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_routes_code    ON mulan_routes (tenant_id, route_code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_routes_wayline ON mulan_routes (fh_workspace_id, fh_wayline_id) WHERE fh_wayline_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_routes_geom          ON mulan_routes USING GIST (geom);
COMMENT ON TABLE mulan_routes IS '航线台账表（PostGIS 3D LineStringZ + 大疆 KMZ 映射）';

CREATE TABLE IF NOT EXISTS mulan_landmarks (
    id              BIGSERIAL                PRIMARY KEY,
    tenant_id       BIGINT                   NOT NULL DEFAULT 0,
    org_unit_id     BIGINT                   NOT NULL DEFAULT 0,
    landmark_code   VARCHAR(64)              NOT NULL,
    landmark_name   VARCHAR(128)             NOT NULL,
    category        VARCHAR(32)              NOT NULL,
    geom            geometry(Geometry, 4326) NOT NULL,
    properties_json JSONB                    NOT NULL DEFAULT '{}'::jsonb,
    status          SMALLINT                 NOT NULL DEFAULT 1,
    description     VARCHAR(500),
    created_by      BIGINT                   NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ              NOT NULL DEFAULT NOW(),
    updated_by      BIGINT                   NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ              NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_landmarks_code ON mulan_landmarks (tenant_id, landmark_code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_landmarks_geom       ON mulan_landmarks USING GIST (geom);
COMMENT ON TABLE mulan_landmarks IS '空间地标与行业要素表（河道、林区、起降点等）';

-- ----------------------------------------------------------------------------
-- 2. 空域与围栏监管域（mulan/airspace）
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS mulan_airspace_zones (
    id              BIGSERIAL                PRIMARY KEY,
    tenant_id       BIGINT                   NOT NULL DEFAULT 0,
    org_unit_id     BIGINT                   NOT NULL DEFAULT 0,
    zone_code       VARCHAR(64)              NOT NULL,
    zone_name       VARCHAR(128)             NOT NULL,
    zone_type       VARCHAR(32)              NOT NULL,
    source_type     VARCHAR(24)              NOT NULL DEFAULT 'CUSTOM',
    geom            geometry(Geometry, 4326) NOT NULL,
    lower_alt_m     DOUBLE PRECISION         NOT NULL DEFAULT 0,
    upper_alt_m     DOUBLE PRECISION         NOT NULL DEFAULT 120,
    alt_mode        VARCHAR(16)              NOT NULL DEFAULT 'AGL',
    enter_alert     BOOLEAN                  NOT NULL DEFAULT TRUE,
    leave_alert     BOOLEAN                  NOT NULL DEFAULT FALSE,
    fh_area_id      VARCHAR(64),
    fh_sync_status  SMALLINT                 NOT NULL DEFAULT 0,
    fh_sync_time    TIMESTAMPTZ,
    effective_start TIMESTAMPTZ,
    effective_end   TIMESTAMPTZ,
    status          SMALLINT                 NOT NULL DEFAULT 1,
    description     VARCHAR(500),
    created_by      BIGINT                   NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ              NOT NULL DEFAULT NOW(),
    updated_by      BIGINT                   NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ              NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_zones_code ON mulan_airspace_zones (tenant_id, zone_code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_zones_fh_area    ON mulan_airspace_zones (fh_area_id);
CREATE INDEX IF NOT EXISTS idx_mulan_zones_geom       ON mulan_airspace_zones USING GIST (geom);
COMMENT ON TABLE mulan_airspace_zones IS '空域与电子围栏表（PostGIS 空间索引 + 大疆硬件飞行区同步）';

CREATE TABLE IF NOT EXISTS mulan_airspace_approvals (
    id              BIGSERIAL                PRIMARY KEY,
    tenant_id       BIGINT                   NOT NULL DEFAULT 0,
    org_unit_id     BIGINT                   NOT NULL DEFAULT 0,
    approval_code   VARCHAR(64)              NOT NULL,
    task_id         BIGINT,
    applicant_id    BIGINT                   NOT NULL,
    drone_id        BIGINT,
    pilot_id        BIGINT,
    apply_geom      geometry(Geometry, 4326) NOT NULL,
    lower_alt_m     DOUBLE PRECISION         NOT NULL DEFAULT 0,
    upper_alt_m     DOUBLE PRECISION         NOT NULL DEFAULT 120,
    plan_start_time TIMESTAMPTZ              NOT NULL,
    plan_end_time   TIMESTAMPTZ              NOT NULL,
    approval_status VARCHAR(24)              NOT NULL DEFAULT 'PENDING',
    reviewer_id     BIGINT,
    review_comment  VARCHAR(500),
    reviewed_at     TIMESTAMPTZ,
    created_by      BIGINT                   NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ              NOT NULL DEFAULT NOW(),
    updated_by      BIGINT                   NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ              NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_approvals_code ON mulan_airspace_approvals (tenant_id, approval_code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_approvals_task       ON mulan_airspace_approvals (task_id);
CREATE INDEX IF NOT EXISTS idx_mulan_approvals_geom       ON mulan_airspace_approvals USING GIST (apply_geom);
COMMENT ON TABLE mulan_airspace_approvals IS '空域飞行计划审批表';

CREATE TABLE IF NOT EXISTS mulan_airspace_alarms (
    id              BIGSERIAL              PRIMARY KEY,
    tenant_id       BIGINT                 NOT NULL DEFAULT 0,
    org_unit_id     BIGINT                 NOT NULL DEFAULT 0,
    alarm_code      VARCHAR(64)            NOT NULL,
    alarm_type      VARCHAR(32)            NOT NULL,
    zone_id         BIGINT,
    drone_code      VARCHAR(64)            NOT NULL,
    peer_drone_code VARCHAR(64),
    sortie_id       BIGINT,
    location        geometry(PointZ, 4326),
    distance_3d_m   DOUBLE PRECISION,
    severity        SMALLINT               NOT NULL DEFAULT 2,
    alarm_message   VARCHAR(500)           NOT NULL,
    handled         BOOLEAN                NOT NULL DEFAULT FALSE,
    handled_by      BIGINT,
    handled_at      TIMESTAMPTZ,
    created_by      BIGINT                 NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
    updated_by      BIGINT                 NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_mulan_air_alarms_org_time ON mulan_airspace_alarms (org_unit_id, created_at);
CREATE INDEX IF NOT EXISTS idx_mulan_air_alarms_drone    ON mulan_airspace_alarms (drone_code, created_at);
CREATE INDEX IF NOT EXISTS idx_mulan_air_alarms_location ON mulan_airspace_alarms USING GIST (location);
COMMENT ON TABLE mulan_airspace_alarms IS '空域安全告警表（禁飞闯入、电子围栏、双机防碰撞）';

-- 高频遥测轨迹表：原生 RANGE 分区（按 sample_time_ms），杜绝单表膨胀
CREATE TABLE IF NOT EXISTS mulan_flight_telemetry (
    id                 BIGSERIAL              NOT NULL,
    tenant_id          BIGINT                 NOT NULL DEFAULT 0,
    org_unit_id        BIGINT                 NOT NULL DEFAULT 0,
    drone_id           BIGINT,
    drone_code         VARCHAR(64)            NOT NULL,
    order_id           BIGINT,
    sortie_id          BIGINT,
    data_source        VARCHAR(24)            NOT NULL DEFAULT 'DJI_CLOUD_V2',
    is_primary         BOOLEAN                NOT NULL DEFAULT TRUE,
    source_session_id  BIGINT                 NOT NULL,
    seq_no             INTEGER                NOT NULL,
    sample_time_ms     BIGINT                 NOT NULL,
    geom               geometry(PointZ, 4326) NOT NULL,
    altitude_asl_m     DOUBLE PRECISION,
    altitude_ellip_m   DOUBLE PRECISION,
    altitude_rel_m     DOUBLE PRECISION,
    speed_horizontal_m DOUBLE PRECISION,
    speed_vertical_m   DOUBLE PRECISION,
    azimuth_deg        DOUBLE PRECISION,
    pitch_deg          DOUBLE PRECISION,
    roll_deg           DOUBLE PRECISION,
    battery_pct        DOUBLE PRECISION,
    is_flying          BOOLEAN                NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id, sample_time_ms)
) PARTITION BY RANGE (sample_time_ms);

CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_telemetry_session_seq
    ON mulan_flight_telemetry (data_source, source_session_id, seq_no, sample_time_ms);
CREATE INDEX IF NOT EXISTS idx_mulan_telemetry_sortie_time
    ON mulan_flight_telemetry (sortie_id, is_primary, sample_time_ms);
CREATE INDEX IF NOT EXISTS idx_mulan_telemetry_drone_time
    ON mulan_flight_telemetry (drone_code, sample_time_ms);
CREATE INDEX IF NOT EXISTS idx_mulan_telemetry_geom
    ON mulan_flight_telemetry USING GIST (geom);
COMMENT ON TABLE mulan_flight_telemetry IS '高频飞控遥测轨迹表（按 sample_time_ms 原生范围分区 + PostGIS PointZ）';

CREATE TABLE IF NOT EXISTS mulan_flight_telemetry_2026_12
    PARTITION OF mulan_flight_telemetry
    FOR VALUES FROM (1796083200000) TO (1798761600000);
CREATE TABLE IF NOT EXISTS mulan_flight_telemetry_2027_01
    PARTITION OF mulan_flight_telemetry
    FOR VALUES FROM (1798761600000) TO (1801440000000);
CREATE TABLE IF NOT EXISTS mulan_flight_telemetry_default
    PARTITION OF mulan_flight_telemetry DEFAULT;

-- ----------------------------------------------------------------------------
-- 3. 任务工单与架次域（mulan/task）
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS mulan_tasks (
    id                   BIGSERIAL                PRIMARY KEY,
    tenant_id            BIGINT                   NOT NULL DEFAULT 0,
    org_unit_id          BIGINT                   NOT NULL DEFAULT 0,
    task_code            VARCHAR(64)              NOT NULL,
    task_name            VARCHAR(128)             NOT NULL,
    scene_type           VARCHAR(32)              NOT NULL,
    task_type            VARCHAR(32)              NOT NULL,
    status               VARCHAR(24)              NOT NULL DEFAULT 'DRAFT',
    need_airspace        BOOLEAN                  NOT NULL DEFAULT FALSE,
    airspace_approval_id BIGINT,
    demand_org_ids       JSONB                    NOT NULL DEFAULT '[]'::jsonb,
    plan_start_time      TIMESTAMPTZ,
    plan_end_time        TIMESTAMPTZ,
    actual_start_time    TIMESTAMPTZ,
    actual_end_time      TIMESTAMPTZ,
    schedule_rule_json   JSONB                    NOT NULL DEFAULT '{}'::jsonb,
    region_geom          geometry(Geometry, 4326),
    scene_ext            JSONB                    NOT NULL DEFAULT '{}'::jsonb,
    description          VARCHAR(500),
    created_by           BIGINT                   NOT NULL DEFAULT 0,
    created_at           TIMESTAMPTZ              NOT NULL DEFAULT NOW(),
    updated_by           BIGINT                   NOT NULL DEFAULT 0,
    updated_at           TIMESTAMPTZ              NOT NULL DEFAULT NOW(),
    deleted_at           TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_tasks_code   ON mulan_tasks (tenant_id, task_code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_tasks_org_scene    ON mulan_tasks (org_unit_id, scene_type, status);
CREATE INDEX IF NOT EXISTS idx_mulan_tasks_region       ON mulan_tasks USING GIST (region_geom);
CREATE INDEX IF NOT EXISTS idx_mulan_tasks_scene_ext    ON mulan_tasks USING GIN (scene_ext);
COMMENT ON TABLE mulan_tasks IS '多场景巡检任务主表（JSONB scene_ext 统一承载水利/林草/通用场景扩展）';

CREATE TABLE IF NOT EXISTS mulan_orders (
    id                    BIGSERIAL                   PRIMARY KEY,
    tenant_id             BIGINT                      NOT NULL DEFAULT 0,
    org_unit_id           BIGINT                      NOT NULL DEFAULT 0,
    task_id               BIGINT                      NOT NULL,
    order_code            VARCHAR(64)                 NOT NULL,
    order_name            VARCHAR(128)                NOT NULL,
    order_category        VARCHAR(24)                 NOT NULL DEFAULT 'STANDARD',
    is_template           BOOLEAN                     NOT NULL DEFAULT FALSE,
    inspect_type          VARCHAR(24)                 NOT NULL,
    dock_id               BIGINT,
    drone_id              BIGINT,
    pilot_id              BIGINT,
    route_id              BIGINT,
    payload_ids           JSONB                       NOT NULL DEFAULT '[]'::jsonb,
    custom_route_geom     geometry(LineStringZ, 4326),
    target_anomalies_json JSONB                       NOT NULL DEFAULT '[]'::jsonb,
    status                VARCHAR(24)                 NOT NULL DEFAULT 'UNEXECUTED',
    actual_start_time     TIMESTAMPTZ,
    actual_end_time       TIMESTAMPTZ,
    description           VARCHAR(500),
    created_by            BIGINT                      NOT NULL DEFAULT 0,
    created_at            TIMESTAMPTZ                 NOT NULL DEFAULT NOW(),
    updated_by            BIGINT                      NOT NULL DEFAULT 0,
    updated_at            TIMESTAMPTZ                 NOT NULL DEFAULT NOW(),
    deleted_at            TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_orders_code ON mulan_orders (tenant_id, order_code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_orders_task       ON mulan_orders (task_id, is_template);
CREATE INDEX IF NOT EXISTS idx_mulan_orders_status     ON mulan_orders (org_unit_id, status);
COMMENT ON TABLE mulan_orders IS '巡检工单表（区分日常模板工单与实体执行工单）';

CREATE TABLE IF NOT EXISTS mulan_order_sorties (
    id                     BIGSERIAL      PRIMARY KEY,
    tenant_id              BIGINT         NOT NULL DEFAULT 0,
    org_unit_id            BIGINT         NOT NULL DEFAULT 0,
    task_id                BIGINT         NOT NULL,
    order_id               BIGINT         NOT NULL,
    sortie_no              INTEGER        NOT NULL DEFAULT 1,
    drone_id               BIGINT         NOT NULL,
    drone_code             VARCHAR(64)    NOT NULL,
    dock_id                BIGINT,
    rc_sn                  VARCHAR(64),
    fh_flight_task_id      VARCHAR(64),
    fh_live_sync_uuid      VARCHAR(64),
    stream_token           VARCHAR(64),
    stream_id              VARCHAR(128),
    primary_source         VARCHAR(24)    NOT NULL DEFAULT 'DJI_CLOUD_V2',
    status                 VARCHAR(24)    NOT NULL DEFAULT 'PREPARING',
    prepare_time           TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    takeoff_time           TIMESTAMPTZ,
    land_time              TIMESTAMPTZ,
    publish_start_time     TIMESTAMPTZ,
    publish_end_time       TIMESTAMPTZ,
    flight_duration_sec    INTEGER        NOT NULL DEFAULT 0,
    flight_distance_m      NUMERIC(12, 2) NOT NULL DEFAULT 0,
    max_rel_alt_m          NUMERIC(8, 2),
    start_battery_pct      NUMERIC(5, 2),
    end_battery_pct        NUMERIC(5, 2),
    reconcile_summary_json JSONB,
    description            VARCHAR(500),
    created_by             BIGINT         NOT NULL DEFAULT 0,
    created_at             TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_by             BIGINT         NOT NULL DEFAULT 0,
    updated_at             TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    deleted_at             TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_sorties_order_no     ON mulan_order_sorties (order_id, sortie_no) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_sorties_stream_token ON mulan_order_sorties (stream_token) WHERE stream_token IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_sorties_drone_status       ON mulan_order_sorties (drone_id, status);
CREATE INDEX IF NOT EXISTS idx_mulan_sorties_fh_task            ON mulan_order_sorties (fh_flight_task_id);
COMMENT ON TABLE mulan_order_sorties IS '飞行架次台账表（权威三维里程、滞空时长与上云/推流绑定）';

CREATE TABLE IF NOT EXISTS mulan_inspection_alarms (
    id                  BIGSERIAL              PRIMARY KEY,
    tenant_id           BIGINT                 NOT NULL DEFAULT 0,
    org_unit_id         BIGINT                 NOT NULL DEFAULT 0,
    alarm_code          VARCHAR(64)            NOT NULL,
    task_id             BIGINT,
    order_id            BIGINT,
    sortie_id           BIGINT,
    source_type         VARCHAR(24)            NOT NULL,
    alarm_category      VARCHAR(64),
    severity            SMALLINT               NOT NULL DEFAULT 2,
    content             VARCHAR(1000)          NOT NULL,
    location            geometry(PointZ, 4326),
    snapshot_object_key VARCHAR(500),
    handled             BOOLEAN                NOT NULL DEFAULT FALSE,
    handled_by          BIGINT,
    handled_at          TIMESTAMPTZ,
    handle_note         VARCHAR(500),
    created_by          BIGINT                 NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
    updated_by          BIGINT                 NOT NULL DEFAULT 0,
    updated_at          TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_mulan_insp_alarms_order    ON mulan_inspection_alarms (order_id, created_at);
CREATE INDEX IF NOT EXISTS idx_mulan_insp_alarms_location ON mulan_inspection_alarms USING GIST (location);
COMMENT ON TABLE mulan_inspection_alarms IS '巡检业务与 AI/HMS 告警表';

CREATE TABLE IF NOT EXISTS mulan_media_assets (
    id              BIGSERIAL              PRIMARY KEY,
    tenant_id       BIGINT                 NOT NULL DEFAULT 0,
    org_unit_id     BIGINT                 NOT NULL DEFAULT 0,
    order_id        BIGINT,
    sortie_id       BIGINT,
    media_source    VARCHAR(32)            NOT NULL,
    media_type      VARCHAR(24)            NOT NULL DEFAULT 'VIDEO',
    file_unique_key VARCHAR(255)           NOT NULL,
    object_key      VARCHAR(500),
    fh_file_id      VARCHAR(128),
    duration_sec    DOUBLE PRECISION,
    shoot_location  geometry(PointZ, 4326),
    captured_at     TIMESTAMPTZ,
    created_by      BIGINT                 NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
    updated_by      BIGINT                 NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_media_assets_key ON mulan_media_assets (tenant_id, file_unique_key) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_media_assets_sortie    ON mulan_media_assets (sortie_id, captured_at);
COMMENT ON TABLE mulan_media_assets IS '统一媒体成果台账表（录像、航拍原片、全景、正射建图）';

CREATE TABLE IF NOT EXISTS mulan_task_reports (
    id              BIGSERIAL    PRIMARY KEY,
    tenant_id       BIGINT       NOT NULL DEFAULT 0,
    org_unit_id     BIGINT       NOT NULL DEFAULT 0,
    report_type     VARCHAR(24)  NOT NULL,
    scene_type      VARCHAR(32),
    task_id         BIGINT,
    order_ids       JSONB        NOT NULL DEFAULT '[]'::jsonb,
    report_title    VARCHAR(200) NOT NULL,
    file_object_key VARCHAR(500) NOT NULL,
    period_start    TIMESTAMPTZ,
    period_end      TIMESTAMPTZ,
    created_by      BIGINT       NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_by      BIGINT       NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_mulan_reports_org_type ON mulan_task_reports (org_unit_id, report_type, created_at);
COMMENT ON TABLE mulan_task_reports IS '巡检报告台账表';

-- ----------------------------------------------------------------------------
-- 4. 物联接入与流媒体域（mulan/iot）
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS mulan_rc_credentials (
    id                 BIGSERIAL    PRIMARY KEY,
    tenant_id          BIGINT       NOT NULL DEFAULT 0,
    org_unit_id        BIGINT       NOT NULL DEFAULT 0,
    rc_sn              VARCHAR(64)  NOT NULL,
    drone_id           BIGINT,
    device_secret_hash VARCHAR(128) NOT NULL,
    app_version        VARCHAR(32),
    last_active_at     TIMESTAMPTZ,
    status             SMALLINT     NOT NULL DEFAULT 1,
    description        VARCHAR(500),
    created_by         BIGINT       NOT NULL DEFAULT 0,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_by         BIGINT       NOT NULL DEFAULT 0,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at         TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_mulan_rc_sn ON mulan_rc_credentials (tenant_id, rc_sn) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mulan_rc_org      ON mulan_rc_credentials (org_unit_id);
COMMENT ON TABLE mulan_rc_credentials IS '遥控器设备动态鉴权凭证表（密文摘要存储）';

CREATE TABLE IF NOT EXISTS mulan_device_command_logs (
    id               BIGSERIAL   PRIMARY KEY,
    tenant_id        BIGINT      NOT NULL DEFAULT 0,
    org_unit_id      BIGINT      NOT NULL DEFAULT 0,
    device_sn        VARCHAR(64) NOT NULL,
    command_type     VARCHAR(64) NOT NULL,
    channel          VARCHAR(24) NOT NULL,
    request_payload  JSONB       NOT NULL DEFAULT '{}'::jsonb,
    response_payload JSONB,
    exec_status      VARCHAR(24) NOT NULL DEFAULT 'SENT',
    error_message    VARCHAR(500),
    duration_ms      INTEGER,
    created_by       BIGINT      NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_mulan_cmd_logs_device_time ON mulan_device_command_logs (device_sn, created_at);
COMMENT ON TABLE mulan_device_command_logs IS '无人机与机巢控制指令审计日志表';
