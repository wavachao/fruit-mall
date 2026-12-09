export const state = {
  stats: {},
  analytics: null,
  analyticsMonth: '',
  replenishment: null,
  replenishFilter: 'all',
  replenishSort: 'days',
  replenishDays: 15,
  reviews: [],
  reviewFilter: 'all',
  reviewSearch: '',
  products: [],
  categories: [],
  orders: [],
  orderStatus: '',
  inquiryFilter: 'all',
  campaigns: [],
  coupons: [],
  store: {},
  deliveryCapabilities: null,
  inquiries: [],
  staff: [],
  staffError: '',
  currentMerchant: null,
  activeTab: 'overview'
};

// Shared coordinator callbacks registered by main.js to avoid circular imports.
export const appHooks = {
  refreshAll: async () => {},
  switchTab: () => {},
  renderAll: () => {},
  updateSidebarBadges: () => {}
};
