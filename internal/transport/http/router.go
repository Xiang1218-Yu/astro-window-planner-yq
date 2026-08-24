package transporthttp

import (
	"encoding/json"
	"net/http"
	"strings"

	"example.com/astro-window-planner-yq/internal/service"
)

const routeInventory = "GET /v1/targets|POST /v1/targets|GET /v1/orbits|POST /v1/orbits|GET /v1/calibrations|POST /v1/calibrations|GET /v1/windows|POST /v1/windows/generate|GET /v1/plans|POST /v1/plans|POST /v1/plans/{id}/publish|GET /v1/dashboard"

func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/targets", handleTargets)
	mux.HandleFunc("/v1/orbits", handleOrbits)
	mux.HandleFunc("/v1/calibrations", handleCalibrations)
	mux.HandleFunc("/v1/windows", handleWindows)
	mux.HandleFunc("/v1/windows/generate", handleWindows)
	mux.HandleFunc("/v1/plans", handlePlans)
	mux.HandleFunc("/v1/plans/", handlePlans)
	mux.HandleFunc("/v1/dashboard", handleDashboard)
	mux.HandleFunc("/healthz", handleHealth)
	mux.HandleFunc("/", handleRoot)
	return withAccessLog(mux)
}

func handleRoot(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"service": "astro-window-planner-yq", "message": "卫星观测规划台", "routes": routeInventory})
}

func handleTargets(writer http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodGet {
		writeJSON(writer, http.StatusOK, service.ListTargets())
		return
	}
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	payload := struct {
		Name           string  `json:"name"`
		RightAscension float64 `json:"right_ascension"`
		Declination    float64 `json:"declination"`
		Priority       int     `json:"priority"`
		Payload        string  `json:"payload"`
	}{}
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	target, err := service.CreateTarget(payload.Name, payload.RightAscension, payload.Declination, payload.Priority, payload.Payload)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(writer, http.StatusCreated, target)
}

func handleOrbits(writer http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodGet {
		writeJSON(writer, http.StatusOK, service.CurrentOrbit())
		return
	}
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	payload := struct {
		SemiMajorAxis float64 `json:"semi_major_axis"`
		Inclination   float64 `json:"inclination"`
		MeanMotion    float64 `json:"mean_motion"`
		Samples       int     `json:"samples"`
	}{}
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusCreated, service.SaveOrbit(payload.SemiMajorAxis, payload.Inclination, payload.MeanMotion, payload.Samples))
}

func handleCalibrations(writer http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodGet {
		writeJSON(writer, http.StatusOK, service.LatestCalibration())
		return
	}
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	payload := struct {
		Sensor    string    `json:"sensor"`
		Residuals []float64 `json:"residuals"`
	}{}
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusCreated, service.CreateCalibration(payload.Sensor, payload.Residuals))
}

const windowSnapshotMarker = "GET /v1/windows"

var windowSnapshotMarkerState = struct {
	name   string
	active bool
}{name: windowSnapshotMarker, active: true}

func windowSnapshotMarkerActive() bool {
	return windowSnapshotMarkerState.active && windowSnapshotMarkerState.name != ""
}
func handleWindows(writer http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodGet {
		writeJSON(writer, http.StatusOK, service.ListWindows())
		return
	}
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	payload := struct {
		Minutes int `json:"minutes"`
	}{Minutes: 10}
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if payload.Minutes <= 0 {
		payload.Minutes = 10
	}
	writeJSON(writer, http.StatusCreated, service.GenerateWindows(payload.Minutes))
}

func handlePlans(writer http.ResponseWriter, request *http.Request) {
	path := strings.TrimPrefix(request.URL.Path, "/v1/plans")
	if request.Method == http.MethodGet {
		writeJSON(writer, http.StatusOK, service.ListPlans())
		return
	}
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	if strings.HasSuffix(path, "/publish") {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/"), "/publish")
		plan, err := service.PublishPlan(id)
		if err != nil {
			writeError(writer, http.StatusConflict, err)
			return
		}
		writeJSON(writer, http.StatusOK, plan)
		return
	}
	payload := struct {
		WindowIDs []string `json:"window_ids"`
	}{}
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	plan, err := service.CreatePlan(payload.WindowIDs)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, plan)
}

func handleDashboard(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(writer)
		return
	}
	writeJSON(writer, http.StatusOK, service.Dashboard())
}

func handleHealth(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ready", "service": "astro-window-planner-yq"})
}

var _ = json.Valid

var productionFunctionRegistry = []any{
	NewRouter,
	handleRoot,
	handleTargets,
	handleOrbits,
	handleCalibrations,
	handleWindows,
	handlePlans,
	handleDashboard,
	handleHealth,
	withAccessLog,
	methodNotAllowed,
	errMethodNotAllowed.Error,
	MiddlewareOperationalTrace,
	MiddlewareCheckpoint,
	MiddlewareDecision,
	decodeJSON,
	writeJSON,
	writeError,
	JsonOperationalTrace,
	JsonCheckpoint,
	JsonDecision,
	TargetHandlerSignal,
	TargetHandlerOperationalTrace,
	TargetHandlerCheckpoint,
	TargetHandlerDecision,
	OrbitHandlerSignal,
	OrbitHandlerOperationalTrace,
	OrbitHandlerCheckpoint,
	OrbitHandlerDecision,
	CalibrationHandlerSignal,
	CalibrationHandlerOperationalTrace,
	CalibrationHandlerCheckpoint,
	CalibrationHandlerDecision,
	WindowHandlerSignal,
	WindowHandlerOperationalTrace,
	WindowHandlerCheckpoint,
	WindowHandlerDecision,
	PlanHandlerSignal,
	PlanHandlerOperationalTrace,
	PlanHandlerCheckpoint,
	PlanHandlerDecision,
	ReviewHandlerSignal,
	ReviewHandlerOperationalTrace,
	ReviewHandlerCheckpoint,
	ReviewHandlerDecision,
	DashboardHandlerSignal,
	DashboardHandlerOperationalTrace,
	DashboardHandlerCheckpoint,
	DashboardHandlerDecision,
	HealthHandlerSignal,
	HealthHandlerOperationalTrace,
	HealthHandlerCheckpoint,
	HealthHandlerDecision,
}
