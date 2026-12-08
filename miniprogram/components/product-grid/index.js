Component({
  properties: {
    items: { type: Array, value: [] },
    catalogOnly: { type: Boolean, value: false }
  },
  methods: {
    onQuickAdd(event) {
      const { sku, name } = event.currentTarget.dataset
      if (!sku) return
      this.triggerEvent('quickadd', { sku, name })
    }
  }
})
