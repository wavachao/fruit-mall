// Review Moderation View - implemented in feat/review-system
export async function loadReviews() {}
export function renderReviews() {
  const root = document.getElementById('reviewsRoot');
  if (root) root.innerHTML = '<div class="card"><div class="empty-state">正在加载商品评价…</div></div>';
}
export function handleReviewAction() { return false; }
