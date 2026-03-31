package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rlarjs/nuribom-backend/internal/db"
)

type NoticeHandler struct {
	queries *db.Queries
}

func NewNoticeHandler(queries *db.Queries) *NoticeHandler {
	return &NoticeHandler{queries: queries}
}

// ListNotices godoc
// @Summary     공지사항 목록 조회
// @Tags        notices
// @Produce     json
// @Success     200
// @Router      /notices [get]
func (h *NoticeHandler) ListNotices(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// GetNotice godoc
// @Summary     공지사항 단건 조회
// @Tags        notices
// @Produce     json
// @Param       id  path  string  true  "공지사항 UUID"
// @Success     200
// @Router      /notices/{id} [get]
func (h *NoticeHandler) GetNotice(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// CreateNotice godoc
// @Summary     공지사항 생성
// @Tags        notices
// @Accept      json
// @Produce     json
// @Success     201
// @Router      /notices [post]
func (h *NoticeHandler) CreateNotice(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// UpdateNotice godoc
// @Summary     공지사항 수정
// @Tags        notices
// @Accept      json
// @Produce     json
// @Param       id  path  string  true  "공지사항 UUID"
// @Success     200
// @Router      /notices/{id} [put]
func (h *NoticeHandler) UpdateNotice(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// DeleteNotice godoc
// @Summary     공지사항 삭제
// @Tags        notices
// @Param       id  path  string  true  "공지사항 UUID"
// @Success     204
// @Router      /notices/{id} [delete]
func (h *NoticeHandler) DeleteNotice(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}
