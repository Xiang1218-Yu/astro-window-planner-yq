export const CalibrationWorkspace = {
  title: "姿态标定工作台",
  mount(target: HTMLElement, state: Record<string, unknown>) {
    const section = document.createElement("section");
    section.className = "card";
    section.innerHTML = `<h3>姿态标定工作台</h3><p class="muted">窗口、姿态、预算与审计状态来自 Go 服务。</p><pre>${JSON.stringify(state, null, 2)}</pre>`;
    target.appendChild(section);
  },
};
