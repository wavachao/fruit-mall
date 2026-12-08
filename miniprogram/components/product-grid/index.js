Component({
  properties: {
    items: { type: Array, value: [] },
    catalogOnly: { type: Boolean, value: false },
    themeClass: { type: String, value: 'theme-light' },
    glassClass: { type: String, value: 'glass-on' }
  },
  methods: {
    onQuickAdd(event) {
      const { id, sku, name } = (event && event.currentTarget && event.currentTarget.dataset) || {}
      if (!sku) return
      const touch = (event.changedTouches && event.changedTouches[0]) || (event.touches && event.touches[0]) || null
      const x = (event.detail && typeof event.detail.x === 'number')
        ? event.detail.x
        : (touch && typeof touch.clientX === 'number' ? touch.clientX : null)
      const y = (event.detail && typeof event.detail.y === 'number')
        ? event.detail.y
        : (touch && typeof touch.clientY === 'number' ? touch.clientY : null)
      this.triggerEvent('quickadd', { id: id || '', sku, skuId: sku, name, x, y })
    }
  }
})
