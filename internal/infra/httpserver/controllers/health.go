package controllers

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
)

type HealthController struct{}

var healthTimestamp int64

// NOTE: very simple healthcheck with a little timestamp on it
func (hc *HealthController) Health(c fiber.Ctx) error {
	c.Status(fiber.StatusOK)
	c.JSON(map[string]string{"status": "ok", "lastCheck": strconv.FormatInt(healthTimestamp, 10)})

	healthTimestamp = time.Now().Unix()

	return nil
}

func NewHealthController() *HealthController {
	return &HealthController{}
}
