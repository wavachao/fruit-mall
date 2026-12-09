package handler

import (
	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/pkg/security"
	"fruitmall/internal/repository"
	"fruitmall/internal/service"
	"fruitmall/internal/transport/http/middleware"
)

type AuthHandler struct {
	auth        *service.AuthService
	store       repository.Store
	catalogOnly bool
}

func NewAuthHandler(auth *service.AuthService, store repository.Store, catalogOnly bool) *AuthHandler {
	return &AuthHandler{auth: auth, store: store, catalogOnly: catalogOnly}
}

func (h *AuthHandler) SignInWeChat(c *gin.Context) {
	var req struct {
		Code string `json:"code"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.auth.SignInWeChat(c.Request.Context(), req.Code)
	Respond(c, res, err)
}

func (h *AuthHandler) CustomerRegister(c *gin.Context) {
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.auth.CustomerRegister(security.ClientKey(c.Request, "cust-reg"), req.Phone, req.Password, req.Name)
	Respond(c, res, err)
}

func (h *AuthHandler) CustomerLogin(c *gin.Context) {
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.auth.CustomerLogin(security.ClientKey(c.Request, "cust-login"), req.Phone, req.Password)
	Respond(c, res, err)
}

func (h *AuthHandler) CustomerLogout(c *gin.Context) {
	res, err := h.auth.CustomerLogout(middleware.Bearer(c.Request))
	Respond(c, res, err)
}

func (h *AuthHandler) BindPhone(c *gin.Context) {
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.auth.BindCustomerPhone(u, d, req.Phone, req.Password)
	})
}

func (h *AuthHandler) MerchantSSO(c *gin.Context) {
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.auth.MerchantSSO(u, d)
	})
}

func (h *AuthHandler) StaffKeyLogin(c *gin.Context) {
	var req struct {
		Key string `json:"key"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.auth.StaffKeyLogin(security.ClientKey(c.Request, "merchant"), req.Key)
	Respond(c, res, err)
}

func (h *AuthHandler) MerchantLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Key      string `json:"key"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.auth.MerchantAuthLogin(security.ClientKey(c.Request, "merchant"), req.Username, req.Password, req.Key)
	Respond(c, res, err)
}

func (h *AuthHandler) MerchantMe(c *gin.Context) {
	m, _ := middleware.MerchantFromContext(c)
	Respond(c, m.Public(), nil)
}

func (h *AuthHandler) MerchantLogout(c *gin.Context) {
	res, err := h.auth.MerchantAuthLogout(middleware.Bearer(c.Request))
	Respond(c, res, err)
}

func (h *AuthHandler) MerchantChangePassword(c *gin.Context) {
	m, _ := middleware.MerchantFromContext(c)
	var req struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.auth.MerchantChangePassword(m, security.ClientKey(c.Request, "merchant-pwd"), req.OldPassword, req.NewPassword)
	Respond(c, res, err)
}

func (h *AuthHandler) MerchantBindCustomer(c *gin.Context) {
	m, _ := middleware.MerchantFromContext(c)
	var req struct {
		CustomerToken string `json:"customerToken"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.auth.MerchantBindCustomer(m, req.CustomerToken)
	Respond(c, res, err)
}

func (h *AuthHandler) MerchantUnbindCustomer(c *gin.Context) {
	m, _ := middleware.MerchantFromContext(c)
	res, err := h.auth.MerchantUnbindCustomer(m)
	Respond(c, res, err)
}

func (h *AuthHandler) ListStaff(c *gin.Context) {
	res, err := h.auth.ListStaff()
	Respond(c, res, err)
}

func (h *AuthHandler) CreateStaff(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Name     string `json:"name"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.auth.CreateStaff(req.Username, req.Name, req.Password, req.Role)
	Respond(c, res, err)
}

func (h *AuthHandler) DeleteStaff(c *gin.Context) {
	m, _ := middleware.MerchantFromContext(c)
	res, err := h.auth.DeleteStaff(m.ID, c.Param("id"))
	Respond(c, res, err)
}
