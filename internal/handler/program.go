package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rlarjs/nuribom-backend/internal/db"
)

type ProgramHandler struct {
	queries *db.Queries
}

func NewProgramHandler(queries *db.Queries) *ProgramHandler {
	return &ProgramHandler{queries: queries}
}

// ListPrograms godoc
// @Summary     프로그램 목록 조회
// @Tags        programs
// @Produce     json
// @Success     200
// @Router      /programs [get]
func (h *ProgramHandler) ListPrograms(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// GetProgram godoc
// @Summary     프로그램 단건 조회
// @Tags        programs
// @Produce     json
// @Param       id  path  string  true  "프로그램 UUID"
// @Success     200
// @Router      /programs/{id} [get]
func (h *ProgramHandler) GetProgram(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// CreateProgram godoc
// @Summary     프로그램 생성
// @Tags        programs
// @Accept      json
// @Produce     json
// @Success     201
// @Router      /programs [post]
func (h *ProgramHandler) CreateProgram(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// UpdateProgram godoc
// @Summary     프로그램 수정
// @Tags        programs
// @Accept      json
// @Produce     json
// @Param       id  path  string  true  "프로그램 UUID"
// @Success     200
// @Router      /programs/{id} [put]
func (h *ProgramHandler) UpdateProgram(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}

// DeleteProgram godoc
// @Summary     프로그램 삭제
// @Tags        programs
// @Param       id  path  string  true  "프로그램 UUID"
// @Success     204
// @Router      /programs/{id} [delete]
func (h *ProgramHandler) DeleteProgram(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotImplemented)
}
