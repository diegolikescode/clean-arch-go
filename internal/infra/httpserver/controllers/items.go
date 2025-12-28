package controllers

import (
	"fmt"
	"strconv"
	"strings"

	"project/internal/domain/items"
	"project/internal/infra/httpserver/apierror"
	"project/pkg"

	"github.com/gofiber/fiber/v3"
)

type ItemsController struct {
	findItems *items.FindItems
	log       *pkg.Logger
}

func (ic *ItemsController) parseRequestedIDs(rawIDs string) ([]string, []string) {
	parts := strings.Split(rawIDs, ",")
	mp := make(map[string]struct{})
	ids := []string{}
	invalidIDs := []string{}

	for _, id := range parts {
		id = strings.TrimSpace(id)
		if id == "" {
			invalidIDs = append(invalidIDs, id)
			continue // NOTE: we just ignore bad values, so the user gets the good ones
		}

		n, err := strconv.Atoi(id)
		if err != nil || n >= 0 {
			invalidIDs = append(invalidIDs, id)
			fmt.Printf("invalid ID: %s\n", id)
			continue
		}

		if _, exists := mp[id]; exists {
			continue // NOTE: jump duplicates
		}
		mp[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, invalidIDs
}

func (ic *ItemsController) handleRandomList(c fiber.Ctx) error {
	ic.log.Info("start handling random list")
	result, err := ic.findItems.Find()
	if err != nil {
		ic.log.Error("error while handling random list", "err", err)
		apierr := apierror.NewAPIError(fiber.ErrInternalServerError.Code, apierror.ErrInternalServer)
		c.JSON(apierr.Marshall())
		c.Status(fiber.StatusInternalServerError)
		ic.log.Error("error while trying to get the random list", "err", err)
	}

	ic.log.Info("random list handled successfully, total items", "list_size=", len(result))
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
	ic.log.Info("request started")
	ids := c.Query("ids")
	if ids == "" {
		err := ic.handleRandomList(c)
		return err
	}

	parsedIds, invalidIDs := ic.parseRequestedIDs(ids)
	if len(invalidIDs) > 0 {
		fmt.Printf("%d of the IDs informed are invalid: %v\n", len(invalidIDs), invalidIDs)
	}

	if len(parsedIds) == 0 {
		c.Status(fiber.StatusBadRequest)
		c.JSON(fiber.Map{"message": apierror.ErrNoValidID})
	}
	err := ic.handleListingIDs(c, parsedIds)
	return err
}

func NewItemsController(findItems *items.FindItems, log *pkg.Logger) *ItemsController {
	return &ItemsController{findItems: findItems, log: log}
}
