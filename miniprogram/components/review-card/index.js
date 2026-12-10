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
    },
    dimensions: {
      type: Array,
      value: [],
      observer: 'refreshMeta'
    },
    memberTerm: {
      type: String,
      value: '',
      observer: 'refreshMeta'
    },
    defaultGoodsDesc: {
      type: String,
      value: '',
      observer: 'refreshMeta'
    }
  },
  data: {
    authorName: '会员',
    authorInitial: '会',
    fallbackProductName: '精选商品',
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
    refreshMeta() {
      this.syncReview(this.data.review)
    },
    getStoreTerminology() {
      try {
        const app = getApp()
        const sf = app && typeof app.getStorefront === 'function' ? app.getStorefront() : null
        return (sf && sf.terminology) || {}
      } catch {
        return {}
      }
    },
    syncReview(rev) {
      const r = rev || {}
      const term = this.getStoreTerminology()
      const memberTerm = this.data.memberTerm || term.memberTerm || '会员'
      const fallbackProductName = this.data.defaultGoodsDesc || term.defaultGoodsDesc || '精选商品'
      const dims = (Array.isArray(this.data.dimensions) && this.data.dimensions.length >= 3)
        ? this.data.dimensions
        : (Array.isArray(term.reviewDimensions) && term.reviewDimensions.length >= 3
          ? term.reviewDimensions
          : ['商品品质', '使用体验', '包装物流'])
      const authorName = r.authorName || memberTerm
      const authorInitial = Array.from(String(authorName || memberTerm))[0] || '会'
      const avatarUrl = r.authorAvatar ? m.picture(r.authorAvatar) : ''
      const productThumb = r.productImage ? m.picture(r.productImage) : m.picture('gift')
      const photos = Array.isArray(r.images) ? r.images.filter(Boolean).map(img => m.picture(img)) : []
      const appendPhotos = r.append && Array.isArray(r.append.images)
        ? r.append.images.filter(Boolean).map(img => m.picture(img))
        : []
      const parts = []
      if (r.freshness > 0) parts.push(`${dims[0]} ${r.freshness}★`)
      if (r.taste > 0) parts.push(`${dims[1]} ${r.taste}★`)
      if (r.packaging > 0) parts.push(`${dims[2]} ${r.packaging}★`)
      this.setData({
        authorName,
        authorInitial,
        fallbackProductName,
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
