package promocode_http

import (
	"net/http"
	"promocode/internal/core/domain"
	"promocode/pkg/req"
	"promocode/pkg/res"
	"promocode/pkg/utils"
	"strconv"
)

type HandlerDeps struct {
	Service PromocodeService
}

type Handler struct {
	service PromocodeService
}

func NewHandler(router *http.ServeMux, deps *HandlerDeps) {
	handler := &Handler{service: deps.Service}

	router.HandleFunc("POST /api/promocodes", handler.Create)
	router.HandleFunc("GET /api/promocodes", handler.GetAll)
	router.HandleFunc("GET /api/promocodes/{id}", handler.GetById)
	router.HandleFunc("POST /api/promocodes/activate", handler.Activate)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	body, err := req.HandleBody[createDTO](w, r)
	if err != nil {
		return
	}

	input := &domain.CreateInput{
		Code:            body.Code,
		DiscountPercent: body.DiscountPercent,
		ActivationLimit: body.ActivationLimit,
		ExpiresAt:       body.ExpiresAt,
	}

	result, err := h.service.Create(r.Context(), input)
	if utils.CheckErr(w, err) {
		return
	}

	res.Json(w, result, http.StatusOK)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.GetAll(r.Context())
	if utils.CheckErr(w, err) {
		return
	}

	res.Json(w, list, http.StatusOK)
}

func (h *Handler) GetById(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if utils.CheckErr(w, err) {
		return
	}

	item, err := h.service.GetById(r.Context(), id)
	if utils.CheckErr(w, err) {
		return
	}

	res.Json(w, item, http.StatusOK)
}

func (h *Handler) Activate(w http.ResponseWriter, r *http.Request) {
	body, err := req.HandleBody[activateDTO](w, r)
	if err != nil {
		return
	}

	input := &domain.ActivateInput{
		Code:  body.Code,
		Email: body.Email,
	}

	err = h.service.Activate(r.Context(), input)
	if utils.CheckErr(w, err) {
		return
	}

	res.Json(w, map[string]string{
		"status": "activated",
	}, http.StatusOK)
}
