package handler

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"

	"github.com/suyuan32/simple-admin-core/mulan/api/internal/asset"
	"github.com/suyuan32/simple-admin-core/mulan/api/internal/kit"
	"github.com/suyuan32/simple-admin-core/mulan/api/internal/svc"
)

// RegisterHandlers 注册木兰低空业务微服务全部 HTTP 路由（受 JWT + Casbin 鉴权保护）/
// Register all Mulan HTTP routes with Simple Admin JWT + Casbin authority middleware.
func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	// 1. 健康检查与无登录态 Webhook（EMQX 默认 fail-closed）
	server.AddRoutes([]rest.Route{
		{
			Method: http.MethodGet,
			Path:   "/mulan/health",
			Handler: func(w http.ResponseWriter, r *http.Request) {
				kit.WriteOK(w, map[string]any{"status": "ok", "service": "mulan.api"})
			},
		},
		{
			Method: http.MethodPost,
			Path:   "/mulan/iot/emqx/authn",
			Handler: func(w http.ResponseWriter, r *http.Request) {
				httpx.WriteJson(w, http.StatusOK, map[string]any{"result": "deny"})
			},
		},
		{
			Method: http.MethodPost,
			Path:   "/mulan/iot/emqx/authz",
			Handler: func(w http.ResponseWriter, r *http.Request) {
				httpx.WriteJson(w, http.StatusOK, map[string]any{"result": "deny"})
			},
		},
	})

	// 2. 低空资源台账（完整受 JWT + Casbin Authority 中间件保护）
	a := serverCtx.AssetSvc
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{serverCtx.Authority},
			// 机巢台账 + PostGIS 覆盖查询
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/docks/covering", Handler: listCoveringDocksHandler(a)},
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/docks", Handler: listDocksHandler(a)},
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/docks/:id", Handler: getDockHandler(a)},
			rest.Route{Method: http.MethodPost, Path: "/mulan/asset/docks", Handler: createDockHandler(a)},
			rest.Route{Method: http.MethodPut, Path: "/mulan/asset/docks/:id", Handler: updateDockHandler(a)},
			rest.Route{Method: http.MethodDelete, Path: "/mulan/asset/docks/:id", Handler: deleteDockHandler(a)},

			// 无人机台账
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/drones", Handler: listDronesHandler(a)},
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/drones/:id", Handler: getDroneHandler(a)},
			rest.Route{Method: http.MethodPost, Path: "/mulan/asset/drones", Handler: createDroneHandler(a)},
			rest.Route{Method: http.MethodPut, Path: "/mulan/asset/drones/:id", Handler: updateDroneHandler(a)},
			rest.Route{Method: http.MethodDelete, Path: "/mulan/asset/drones/:id", Handler: deleteDroneHandler(a)},

			// 载荷与飞手台账
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/payloads", Handler: listPayloadsHandler(a)},
			rest.Route{Method: http.MethodPost, Path: "/mulan/asset/payloads", Handler: createPayloadHandler(a)},
			rest.Route{Method: http.MethodDelete, Path: "/mulan/asset/payloads/:id", Handler: deletePayloadHandler(a)},
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/pilots", Handler: listPilotsHandler(a)},
			rest.Route{Method: http.MethodPost, Path: "/mulan/asset/pilots", Handler: createPilotHandler(a)},
			rest.Route{Method: http.MethodDelete, Path: "/mulan/asset/pilots/:id", Handler: deletePilotHandler(a)},

			// 航线台账 + PostGIS 区域相交查询
			rest.Route{Method: http.MethodPost, Path: "/mulan/asset/routes/intersecting", Handler: listIntersectingRoutesHandler(a)},
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/routes", Handler: listRoutesHandler(a)},
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/routes/:id", Handler: getRouteHandler(a)},
			rest.Route{Method: http.MethodPost, Path: "/mulan/asset/routes", Handler: createRouteHandler(a)},
			rest.Route{Method: http.MethodPut, Path: "/mulan/asset/routes/:id", Handler: updateRouteHandler(a)},
			rest.Route{Method: http.MethodDelete, Path: "/mulan/asset/routes/:id", Handler: deleteRouteHandler(a)},

			// 空间地标 + PostGIS 覆盖裁剪
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/landmarks/:id/clip-by-dock/:dockId", Handler: clipLandmarkByDockHandler(a)},
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/landmarks", Handler: listLandmarksHandler(a)},
			rest.Route{Method: http.MethodGet, Path: "/mulan/asset/landmarks/:id", Handler: getLandmarkHandler(a)},
			rest.Route{Method: http.MethodPost, Path: "/mulan/asset/landmarks", Handler: createLandmarkHandler(a)},
			rest.Route{Method: http.MethodPut, Path: "/mulan/asset/landmarks/:id", Handler: updateLandmarkHandler(a)},
			rest.Route{Method: http.MethodDelete, Path: "/mulan/asset/landmarks/:id", Handler: deleteLandmarkHandler(a)},
		),
		rest.WithJwt(serverCtx.Config.Auth.AccessSecret),
	)
}

func listCoveringDocksHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		q := r.URL.Query()
		lng, err := strconv.ParseFloat(strings.TrimSpace(q.Get("longitude")), 64)
		if err != nil {
			kit.WriteError(w, fmt.Errorf("%w: invalid longitude", kit.ErrBadRequest))
			return
		}
		lat, err := strconv.ParseFloat(strings.TrimSpace(q.Get("latitude")), 64)
		if err != nil {
			kit.WriteError(w, fmt.Errorf("%w: invalid latitude", kit.ErrBadRequest))
			return
		}
		items, err := a.ListCoveringDocks(r.Context(), op.TenantID, lng, lat, q.Get("dockType"))
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"data": items, "total": len(items)})
	}
}

func listDocksHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		pq := kit.ParsePageQuery(r)
		items, total, err := a.Repo().ListDocks(r.Context(), op.TenantID, pq)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, kit.PageResult[*asset.Dock]{Total: total, Data: items, Page: pq.Page, Size: pq.PageSize})
	}
}

func getDockHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		item, err := a.Repo().GetDock(r.Context(), op.TenantID, id)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, item)
	}
}

func createDockHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		var req asset.DockUpsertReq
		if err := kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		id, err := a.CreateDock(r.Context(), op, &req)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"id": id})
	}
}

func updateDockHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		var req asset.DockUpsertReq
		if err = kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		if err = a.UpdateDock(r.Context(), op, id, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"ok": true})
	}
}

func deleteDockHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		if err = a.Repo().DeleteDock(r.Context(), op, id); err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"ok": true})
	}
}

func listDronesHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		pq := kit.ParsePageQuery(r)
		items, total, err := a.Repo().ListDrones(r.Context(), op.TenantID, pq)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, kit.PageResult[*asset.Drone]{Total: total, Data: items, Page: pq.Page, Size: pq.PageSize})
	}
}

func getDroneHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		item, err := a.Repo().GetDrone(r.Context(), op.TenantID, id)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, item)
	}
}

func createDroneHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		var req asset.DroneUpsertReq
		if err := kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		id, err := a.CreateDrone(r.Context(), op, &req)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"id": id})
	}
}

func updateDroneHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		var req asset.DroneUpsertReq
		if err = kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		if err = a.UpdateDrone(r.Context(), op, id, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"ok": true})
	}
}

func deleteDroneHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		if err = a.Repo().DeleteDrone(r.Context(), op, id); err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"ok": true})
	}
}

func listPayloadsHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		pq := kit.ParsePageQuery(r)
		items, total, err := a.Repo().ListPayloads(r.Context(), op.TenantID, pq)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, kit.PageResult[*asset.Payload]{Total: total, Data: items, Page: pq.Page, Size: pq.PageSize})
	}
}

func createPayloadHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		var req asset.PayloadUpsertReq
		if err := kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		id, err := a.CreatePayload(r.Context(), op, &req)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"id": id})
	}
}

func deletePayloadHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		if err = a.Repo().DeletePayload(r.Context(), op, id); err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"ok": true})
	}
}

func listPilotsHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		pq := kit.ParsePageQuery(r)
		items, total, err := a.Repo().ListPilots(r.Context(), op.TenantID, pq)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, kit.PageResult[*asset.Pilot]{Total: total, Data: items, Page: pq.Page, Size: pq.PageSize})
	}
}

func createPilotHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		var req asset.PilotUpsertReq
		if err := kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		id, err := a.CreatePilot(r.Context(), op, &req)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"id": id})
	}
}

func deletePilotHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		if err = a.Repo().DeletePilot(r.Context(), op, id); err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"ok": true})
	}
}

func listIntersectingRoutesHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			kit.WriteError(w, fmt.Errorf("%w: failed reading GeoJSON body", kit.ErrBadRequest))
			return
		}
		items, err := a.ListIntersectingRoutes(r.Context(), op.TenantID, string(raw))
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"data": items, "total": len(items)})
	}
}

func listRoutesHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		pq := kit.ParsePageQuery(r)
		items, total, err := a.Repo().ListRoutes(r.Context(), op.TenantID, pq)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, kit.PageResult[*asset.Route]{Total: total, Data: items, Page: pq.Page, Size: pq.PageSize})
	}
}

func getRouteHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		item, err := a.Repo().GetRoute(r.Context(), op.TenantID, id)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, item)
	}
}

func createRouteHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		var req asset.RouteUpsertReq
		if err := kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		id, err := a.CreateRoute(r.Context(), op, &req)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"id": id})
	}
}

func updateRouteHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		var req asset.RouteUpsertReq
		if err = kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		if err = a.UpdateRoute(r.Context(), op, id, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"ok": true})
	}
}

func deleteRouteHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		if err = a.Repo().DeleteRoute(r.Context(), op, id); err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"ok": true})
	}
}

func clipLandmarkByDockHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		landmarkID, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		dockID, err := kit.ParseIDParam(r, "dockId")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		res, err := a.ClipLandmarkByDock(r.Context(), op.TenantID, landmarkID, dockID)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, res)
	}
}

func listLandmarksHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		pq := kit.ParsePageQuery(r)
		items, total, err := a.Repo().ListLandmarks(r.Context(), op.TenantID, pq)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, kit.PageResult[*asset.Landmark]{Total: total, Data: items, Page: pq.Page, Size: pq.PageSize})
	}
}

func getLandmarkHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		item, err := a.Repo().GetLandmark(r.Context(), op.TenantID, id)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, item)
	}
}

func createLandmarkHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		var req asset.LandmarkUpsertReq
		if err := kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		id, err := a.CreateLandmark(r.Context(), op, &req)
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"id": id})
	}
}

func updateLandmarkHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		var req asset.LandmarkUpsertReq
		if err = kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		if err = a.UpdateLandmark(r.Context(), op, id, &req); err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"ok": true})
	}
}

func deleteLandmarkHandler(a *asset.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op := kit.ExtractOperator(r.Context())
		id, err := kit.ParseIDParam(r, "id")
		if err != nil {
			kit.WriteError(w, err)
			return
		}
		if err = a.Repo().DeleteLandmark(r.Context(), op, id); err != nil {
			kit.WriteError(w, err)
			return
		}
		kit.WriteOK(w, map[string]any{"ok": true})
	}
}
