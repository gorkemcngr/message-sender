package http

import "github.com/labstack/echo/v4"

func RegisterRoutes(e *echo.Echo, sh *SchedulerHandler) {
	e.POST("/start", sh.Start)
	e.POST("/stop", sh.Stop)
	e.GET("/status", sh.Status)
	e.GET("/messages", sh.GetSentMessages)
}
