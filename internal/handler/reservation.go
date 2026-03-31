package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rlarjs/nuribom-backend/internal/db"
)

type ReservationHandler struct {
	queries *db.Queries
}

func NewReservationHandler(queries *db.Queries) *ReservationHandler {
	return &ReservationHandler{queries: queries}
}

// ListReservations godoc
// @Summary     예약 목록 조회
// @Tags        reservations
// @Produce     json
// @Success     200
// @Router      /reservations [get]
func (h *ReservationHandler) ListReservations(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// GetReservation godoc
// @Summary     예약 단건 조회
// @Tags        reservations
// @Produce     json
// @Param       id  path  string  true  "예약 UUID"
// @Success     200
// @Router      /reservations/{id} [get]
func (h *ReservationHandler) GetReservation(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// CreateReservation godoc
// @Summary     예약 생성
// @Tags        reservations
// @Accept      json
// @Produce     json
// @Success     201
// @Router      /reservations [post]
func (h *ReservationHandler) CreateReservation(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// UpdateReservation godoc
// @Summary     예약 수정
// @Tags        reservations
// @Accept      json
// @Produce     json
// @Param       id  path  string  true  "예약 UUID"
// @Success     200
// @Router      /reservations/{id} [put]
func (h *ReservationHandler) UpdateReservation(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// DeleteReservation godoc
// @Summary     예약 삭제
// @Tags        reservations
// @Param       id  path  string  true  "예약 UUID"
// @Success     204
// @Router      /reservations/{id} [delete]
func (h *ReservationHandler) DeleteReservation(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}
