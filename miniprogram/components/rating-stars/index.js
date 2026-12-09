const LABELS = ['', '很不满意', '不太满意', '一般', '满意', '非常满意']

Component({
  options: {
    styleIsolation: 'apply-shared'
  },
  properties: {
    value: {
      type: Number,
      value: 0,
      observer: 'syncDisplay'
    },
    size: {
      type: Number,
      value: 28
    },
    readonly: {
      type: Boolean,
      value: true
    },
    showText: {
      type: Boolean,
      value: false
    }
  },
  data: {
    stars: [1, 2, 3, 4, 5],
    filledCount: 0,
    labelText: ''
  },
  lifetimes: {
    attached() {
      this.syncDisplay()
    }
  },
  methods: {
    syncDisplay() {
      const raw = Number(this.data.value || 0)
      const clamped = Math.max(0, Math.min(5, raw))
      const filledCount = Math.round(clamped)
      let labelText = ''
      if (clamped > 0) {
        if (this.data.readonly && Math.abs(clamped - Math.round(clamped)) > 0.01) {
          labelText = clamped.toFixed(1) + '分'
        } else {
          labelText = LABELS[filledCount] || (clamped.toFixed(1) + '分')
        }
      }
      this.setData({ filledCount, labelText })
    },
    onTapStar(e) {
      if (this.data.readonly) return
      const star = Number(e.currentTarget.dataset.star || 0)
      if (star < 1 || star > 5) return
      try {
        if (typeof wx.vibrateShort === 'function') {
          wx.vibrateShort({ type: 'light', fail: () => {} })
        }
      } catch {}
      this.setData({ value: star })
      this.syncDisplay()
      this.triggerEvent('change', { value: star })
    }
  }
})
