const m = require('../../lib/mall')

Component({
  options: {
    styleIsolation: 'apply-shared'
  },
  properties: {
    review: {
      type: Object,
      value: {},
      observer: 'syncReview'
    },
    showProduct: {
      type: Boolean,
      value: false
    },
    canAppend: {
      type: Boolean,
      value: false
    }
  },
  data: {
    authorName: '果友',
    authorInitial: '果',
    avatarUrl: '',
    productThumb: '',
    createdDate: '',
    replyDate: '',
    photos: [],
    appendPhotos: [],
    subScores: ''
  },
  lifetimes: {
    attached() {
      this.syncReview(this.data.review)
    }
  },
  methods: {
    syncReview(rev) {
      const r = rev || {}
      const authorName = r.authorName || '果友'
      const authorInitial = String(authorName).slice(0, 1) || '果'
      const avatarUrl = r.authorAvatar ? m.picture(r.authorAvatar) : ''
      const productThumb = r.productImage ? m.picture(r.productImage) : m.picture('gift')
      const photos = Array.isArray(r.images) ? r.images.filter(Boolean).map(img => m.picture(img)) : []
      const appendPhotos = r.append && Array.isArray(r.append.images)
        ? r.append.images.filter(Boolean).map(img => m.picture(img))
        : []
      const parts = []
      if (r.freshness > 0) parts.push(`新鲜 ${r.freshness}★`)
      if (r.taste > 0) parts.push(`口感 ${r.taste}★`)
      if (r.packaging > 0) parts.push(`包装 ${r.packaging}★`)
      this.setData({
        authorName,
        authorInitial,
        avatarUrl,
        productThumb,
        createdDate: m.date(r.createdAt),
        replyDate: r.reply ? m.date(r.reply.repliedAt) : '',
        photos,
        appendPhotos,
        subScores: parts.join(' · ')
      })
    },
    onPreviewPhoto(e) {
      const idx = Number(e.currentTarget.dataset.idx || 0)
      const kind = e.currentTarget.dataset.kind || 'main'
      const urls = kind === 'append' ? this.data.appendPhotos : this.data.photos
      if (!urls || !urls.length) return
      wx.previewImage({
        current: urls[idx] || urls[0],
        urls
      })
    },
    onTapHelpful() {
      const r = this.data.review || {}
      if (!r.id) return
      this.triggerEvent('helpful', { id: r.id, review: r })
    },
    onTapAppend() {
      const r = this.data.review || {}
      if (!r.id) return
      this.triggerEvent('append', { id: r.id, review: r })
    },
    onTapProduct() {
      const r = this.data.review || {}
      if (!r.productId) return
      this.triggerEvent('product', { productId: r.productId, review: r })
    }
  }
})
