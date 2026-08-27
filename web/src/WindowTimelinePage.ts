export type WindowRow = {
  id?: string;
  target_id?: string;
  start?: string;
  end?: string;
  quality?: number;
  state?: string;
  truncated?: boolean;
  truncation_reason?: string;
};

function readableTime(value: string | undefined): string {
  if (!value) return "待计算";
  const parsed = new Date(value);
  if (Number.isNaN(parsed.valueOf())) return value;
  return parsed.toLocaleTimeString("zh-CN", { hour: "2-digit", minute: "2-digit" });
}

function qualityClass(value: number): string {
  if (value >= 0.8) return "quality-high";
  if (value >= 0.5) return "quality-medium";
  return "quality-low";
}

function windowLabel(row: WindowRow): string {
  const state = row.truncated ? "已截断" : row.state === "observed" ? "已观测" : "候选";
  const reason = row.truncation_reason ? ` · ${row.truncation_reason}` : "";
  return `${state}${reason}`;
}

function renderRow(row: WindowRow): string {
  const quality = Math.max(0, Math.min(1, Number(row.quality || 0)));
  return `<div class="window ${qualityClass(quality)}">
    <strong>${readableTime(row.start)} - ${readableTime(row.end)}</strong>
    <span>${row.target_id || "未绑定目标"} · ${windowLabel(row)}</span>
    <span>${Math.round(quality * 100)}%</span>
    <div class="bar"><i style="width:${Math.round(quality * 100)}%"></i></div>
  </div>`;
}

export const WindowTimelinePage = {
  title: "观测窗口时间轴",
  mount(target: HTMLElement, value: unknown) {
    const rows = Array.isArray(value) ? (value as WindowRow[]) : [];
    const node = document.createElement("section");
    node.className = "card";
    node.innerHTML = `<h3>${this.title}</h3>
      <p class="muted">窗口由轨道采样、避让角和地平线约束共同决定。</p>
      <div class="timeline">${rows.length ? rows.map(renderRow).join("") : "<p class='muted'>暂无窗口，请先创建目标并生成窗口。</p>"}</div>`;
    target.appendChild(node);
  },
};
