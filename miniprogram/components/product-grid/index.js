Component({
  properties: {
    items: { type: Array, value: [] },
    catalogOnly: { type: Boolean, value: false },
    themeClass: { type: String, value: 'theme-light' },
    glassClass: { type: String, value: 'glass-on' },
    originFallback: { type: String, value: '品质严选' }
  },
  methods: {
    noop() {},
    onQuickAdd(event) {
      const { id, sku, name, maxed } = (event && event.currentTarget && event.currentTarget.dataset) || {}
      if (!sku) return
      if (maxed === 1 || maxed === '1' || maxed === true) {
        wx.showToast({ title: '已达当前规格库存上限', icon: 'none' })
        return
      }
      const touch = (event.changedTouches && event.changedTouches[0]) || (event.touches && event.touches[0]) || null
      const x = (event.detail && typeof event.detail.x === 'number')
        ? event.detail.x
        : (touch && typeof touch.clientX === 'number' ? touch.clientX : null)
      const y = (event.detail && typeof event.detail.y === 'number')
        ? event.detail.y
        : (touch && typeof touch.clientY === 'number' ? touch.clientY : null)
      this.triggerEvent('quickadd', { id: id || '', sku, skuId: sku, name, x, y })
    },
    onQuickSub(event) {
      const { id, sku, multi, name } = (event && event.currentTarget && event.currentTarget.dataset) || {}
      if (!sku) return
      const multiSkuInCart = multi === 1 || multi === '1' || multi === true
      this.triggerEvent('quicksub', { id: id || '', sku, skuId: sku, multiSkuInCart, name })
    }
  }
})
