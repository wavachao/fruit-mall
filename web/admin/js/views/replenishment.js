// Smart Replenishment View (图 2) - implemented in feat/admin-analytics
export async function loadReplenishment() {}
export function renderReplenishment() {
  const root = document.getElementById('replenishmentRoot');
  if (root) root.innerHTML = '<div class="card"><div class="empty-state">正在加载补货清单…</div></div>';
}
export function handleReplenishmentAction() { return false; }
