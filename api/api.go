package api

import (
	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/gofiber/swagger"
	"github.com/rlarjs/nuribom-backend/internal/db"
	"github.com/rlarjs/nuribom-backend/internal/handler"
)

/*
1. URL 규칙
- 명사 사용
- 복수형 사용 (예: /api/v1/notices)
- param은 camelCase 사용 (예시: programId, noticeId)
- _ 대신 - 사용
- /api/v1 prefix 사용

2. Go 규칙
- 패키지명은 단수 사용
- 반환 값이 배열이면 List라는 이름 사용
- id는 UUID로 통일

3. 프로젝트 규칙
- 복잡한 로직이라면 func 안에 순서를 가진 로직 설명 주석 추가
- GET, POST, PUT, DELETE 순으로 등록, /all 등 특수 URL은 맨 뒤에 추가
*/

func RegisterRoutes(app *fiber.App, queries *db.Queries) {
	// Swagger UI
	app.Get("/swagger/*", fiberSwagger.HandlerDefault)

	v1 := app.Group("/api/v1")

	// 헬스 체크
	v1.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// 공지사항
	noticeHandler := handler.NewNoticeHandler(queries)
	notices := v1.Group("/notices")
	notices.Get("/", noticeHandler.ListNotices)
	notices.Get("/:id", noticeHandler.GetNotice)
	notices.Post("/", noticeHandler.CreateNotice)
	notices.Put("/:id", noticeHandler.UpdateNotice)
	notices.Delete("/:id", noticeHandler.DeleteNotice)

	// 프로그램
	programHandler := handler.NewProgramHandler(queries)
	programs := v1.Group("/programs")
	programs.Get("/", programHandler.ListPrograms)
	programs.Get("/:id", programHandler.GetProgram)
	programs.Post("/", programHandler.CreateProgram)
	programs.Put("/:id", programHandler.UpdateProgram)
	programs.Delete("/:id", programHandler.DeleteProgram)

	// 예약
	reservationHandler := handler.NewReservationHandler(queries)
	reservations := v1.Group("/reservations")
	reservations.Get("/", reservationHandler.ListReservations)
	reservations.Get("/:id", reservationHandler.GetReservation)
	reservations.Post("/", reservationHandler.CreateReservation)
	reservations.Put("/:id", reservationHandler.UpdateReservation)
	reservations.Delete("/:id", reservationHandler.DeleteReservation)
}
