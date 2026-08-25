import { api } from "./api.ts";
import { DashboardView } from "./DashboardView.ts";
import { TargetsPage } from "./TargetsPage.ts";
import { CalibrationWorkspace } from "./CalibrationWorkspace.ts";
import { WindowsTimeline } from "./WindowsTimeline.ts";
import { PlansWorkspace } from "./PlansWorkspace.ts";
import { ReviewPage } from "./ReviewPage.ts";
import { ObservationPage } from "./ObservationPage.ts";

const root = document.querySelector<HTMLDivElement>("#app")!;
let state: Record<string, any> = { loading: true, targets: [], windows: [], plans: [] };
function render(message = "") {
  root.innerHTML = `<div class="shell"><header class="hero"><div><div class="eyebrow">MISSION CONTROL / ORBITAL PLANNING</div><h1 class="title">卫星姿态与观测窗口规划台</h1><p class="muted">把目标坐标、姿态标定、避让角与资源预算编排成可发布任务。</p></div><button class="primary" id="refresh">刷新链路</button></header><section class="grid"><div class="card"><span class="muted">目标</span><div class="metric">${state.targets.length}</div></div><div class="card"><span class="muted">窗口</span><div class="metric">${state.windows.length}</div></div><div class="card"><span class="muted">计划</span><div class="metric">${state.plans.length}</div></div><div class="card"><span class="muted">发布</span><div class="metric">${state.dashboard?.published_plans || 0}</div></div></section><div class="columns"><section class="panel" id="workspace"></section><section class="panel" id="timeline"></section></div>${message ? `<div class="toast">${message}</div>` : ""}</div>`;
  document.querySelector("#refresh")?.addEventListener("click", () => load());
  const workspace = document.querySelector("#workspace")!;
  DashboardView.mount(workspace, state.dashboard || {});
  TargetsPage.mount(workspace, { targets: state.targets, create: createTarget });
  CalibrationWorkspace.mount(workspace, state.calibration || {});
  PlansWorkspace.mount(workspace, { plans: state.plans, publish: publishPlan });
  ReviewPage.mount(workspace, { events: state.events || [] });
  ObservationPage.mount(workspace, { windows: state.windows });
  WindowsTimeline.mount(document.querySelector("#timeline")!, { windows: state.windows });
}
async function load() {
  state = { ...state, loading: true };
  render("正在读取 Go API...");
  try {
    const [targets, windows, plans, dashboard, calibration] = await Promise.all([api.listTargets(), api.listWindows(), api.listPlans(), api.dashboard(), api.getCalibration()]);
    state = { ...state, loading: false, targets, windows, plans, dashboard, calibration };
    render();
  } catch (error) { render(error instanceof Error ? error.message : "加载失败"); }
}
async function createTarget() {
  await api.createTarget({ name: "新增深场目标", right_ascension: 122.4, declination: 18.2, priority: 4, payload: "wide-field-camera" });
  await api.generateWindows({ minutes: 10 });
  await load();
}
async function publishPlan(id: string) { await api.publishPlan(id); await load(); }
render("准备建立端到端链路...");
load();
