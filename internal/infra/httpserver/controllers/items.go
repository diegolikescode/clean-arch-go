package controllers

import (
	"fmt"
	"strconv"
	"strings"

	"project/internal/domain/items"

	"github.com/gofiber/fiber/v3"
)

type ItemsController struct {
	findItems *items.FindItems
}

func (ic *ItemsController) parseRequestedIDs(rawIDs string) []string {
	parts := strings.Split(rawIDs, ",")
	mp := make(map[string]struct{})
	ids := []string{}

	for _, id := range parts {
		id = strings.TrimSpace(id)
		if id == "" {
			continue // NOTE: we just ignore bad values, so the user gets the good ones
		}

		n, err := strconv.Atoi(id)
		if err != nil && n >= 0 {
			fmt.Errorf("invalid ID: %s", id)
		}

		if _, exists := mp[id]; exists {
			continue // NOTE: jump duplicates
		}
		mp[id] = struct{}{}
		ids = append(ids, id)
	}

	return ids
}

func (ic *ItemsController) handleDefaultListing(c fiber.Ctx) error {
	result, err := ic.findItems.Find(0)

	c.JSON(result)
	c.Status(fiber.StatusOK)
	return err
}

func (ic *ItemsController) handleListingIDs(c fiber.Ctx, ids []string) error {
	result, err := ic.findItems.FindWithIDs(ids)

	c.JSON(result)
	c.Status(fiber.StatusOK)
	return err
}

func (ic *ItemsController) Find(c fiber.Ctx) error {
	ids := c.Query("ids")
	if ids == "" {
		err := ic.handleDefaultListing(c)
		return err
	}

	err := ic.handleListingIDs(c)
	return err
}

func NewItemsController(findItems *items.FindItems) *ItemsController {
	return &ItemsController{findItems: findItems}
}
