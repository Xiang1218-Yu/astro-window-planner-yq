export type PlannerTarget = {
  right_ascension?: number;
  declination?: number;
  priority?: number;
};

export type PlannerWindow = {
  quality?: number;
  start?: string;
  end?: string;
  truncated?: boolean;
  state?: string;
};

export type PlannerBudget = {
  energy?: number;
  storage?: number;
  slew_seconds?: number;
};

export function normalizeDegrees(value: number): number {
  const normalized = value % 360;
  return normalized < 0 ? normalized + 360 : normalized;
}

export function coordinateLabel(target: PlannerTarget): string {
  const ra = normalizeDegrees(Number(target.right_ascension || 0)).toFixed(2);
  const dec = Number(target.declination || 0).toFixed(2);
  return `赤经 ${ra}° / 赤纬 ${dec}°`;
}

export function coordinateValid(target: PlannerTarget): boolean {
  const ra = Number(target.right_ascension);
  const dec = Number(target.declination);
  return Number.isFinite(ra) && Number.isFinite(dec) && ra >= 0 && ra < 360 && dec >= -90 && dec <= 90;
}

export function priorityLabel(priority: number | undefined): string {
  const value = Number(priority || 0);
  if (value >= 5) return "关键观测";
  if (value >= 3) return "常规观测";
  return "低优先级";
}

export function windowDuration(window: PlannerWindow): number {
  if (!window.start || !window.end) return 0;
  const start = new Date(window.start).valueOf();
  const end = new Date(window.end).valueOf();
  if (!Number.isFinite(start) || !Number.isFinite(end)) return 0;
  return Math.max(0, Math.round((end - start) / 1000));
}

export function windowState(window: PlannerWindow): string {
  if (window.truncated) return "被避让角或地平线约束截断";
  if (window.state === "observed") return "已完成观测";
  if (window.state === "blocked") return "等待工程师复核";
  if (window.quality && window.quality >= 0.8) return "高质量候选";
  return "普通候选";
}

export function qualityTone(quality: number | undefined): string {
  const value = Number(quality || 0);
  if (value >= 0.8) return "quality-high";
  if (value >= 0.5) return "quality-medium";
  return "quality-low";
}

export function budgetRemaining(budget: PlannerBudget, limits: PlannerBudget): PlannerBudget {
  return {
    energy: Math.max(0, Number(limits.energy || 0) - Number(budget.energy || 0)),
    storage: Math.max(0, Number(limits.storage || 0) - Number(budget.storage || 0)),
    slew_seconds: Math.max(0, Number(limits.slew_seconds || 0) - Number(budget.slew_seconds || 0)),
  };
}

export function budgetStatus(budget: PlannerBudget, limits: PlannerBudget): string {
  const remaining = budgetRemaining(budget, limits);
  if (remaining.energy === 0 || remaining.storage === 0 || remaining.slew_seconds === 0) return "资源预算不足";
  if (remaining.energy < Number(limits.energy || 1) * 0.2) return "资源余量偏低";
  return "资源余量正常";
}

export function canPublish(
  windows: PlannerWindow[],
  budget: PlannerBudget,
  limits: PlannerBudget,
): boolean {
  if (windows.length === 0) return false;
  if (windows.some((window) => window.truncated || windowState(window) === "等待工程师复核")) return false;
  return budgetStatus(budget, limits) !== "资源预算不足";
}

export function planExplanation(
  target: PlannerTarget,
  windows: PlannerWindow[],
  budget: PlannerBudget,
): string[] {
  const notes: string[] = [];
  notes.push(coordinateLabel(target));
  notes.push(priorityLabel(target.priority));
  notes.push(`当前有 ${windows.length} 个候选窗口`);
  notes.push(`能源消耗 ${Number(budget.energy || 0).toFixed(1)} 单位`);
  notes.push(`存储占用 ${Number(budget.storage || 0).toFixed(1)} MB`);
  const seconds = windows.reduce((total, window) => total + windowDuration(window), 0);
  notes.push(`窗口总时长 ${seconds} 秒`);
  return notes;
}

export function sortByQuality(windows: PlannerWindow[]): PlannerWindow[] {
  return [...windows].sort((first, second) => Number(second.quality || 0) - Number(first.quality || 0));
}

export function groupWindowStates(windows: PlannerWindow[]): Record<string, number> {
  return windows.reduce<Record<string, number>>((groups, window) => {
    const label = windowState(window);
    groups[label] = (groups[label] || 0) + 1;
    return groups;
  }, {});
}
