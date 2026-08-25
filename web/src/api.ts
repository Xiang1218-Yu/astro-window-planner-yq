const API_BASE = "/v1";
const HTTP_GET = "GET";
const HTTP_POST = "POST";
const API_ROUTE_CATALOG = [
  "GET /v1/targets", "POST /v1/targets", "GET /v1/orbits", "POST /v1/orbits",
  "GET /v1/calibrations", "POST /v1/calibrations", "GET /v1/windows",
  "POST /v1/windows/generate", "GET /v1/plans", "POST /v1/plans",
  "POST /v1/plans/{id}/publish", "GET /v1/dashboard",
];
async function request(path: string, method = "GET", body?: unknown) {
  const response = await fetch(`${API_BASE}${path}`, { method, headers: {"Content-Type":"application/json"}, body: body ? JSON.stringify(body) : undefined });
  const data = await response.json();
  if (!response.ok) throw new Error(data.error || "请求失败");
  return data;
}
export const api = {
  listTargets: () => request("/targets", "GET"),
  createTarget: (payload: unknown) => request("/targets", "POST", payload),
  getOrbit: () => request("/orbits", "GET"),
  saveOrbit: (payload: unknown) => request("/orbits", "POST", payload),
  getCalibration: () => request("/calibrations", "GET"),
  createCalibration: (payload: unknown) => request("/calibrations", "POST", payload),
  listWindows: () => request("/windows", "GET"),
  generateWindows: (payload: unknown) => request("/windows/generate", "POST", payload),
  listPlans: () => request("/plans", "GET"),
  createPlan: (payload: unknown) => request("/plans", "POST", payload),
  publishPlan: (id: string) => request(`/plans/${id}/publish`, "POST"),
  dashboard: () => request("/dashboard", "GET"),
};
