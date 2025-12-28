package controllers

import (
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

	// NOTE: simply just bad values, the user still get the good ones
	for _, id := range parts {
		id = strings.TrimSpace(id)
		if id == "" {
			invalidIDs = append(invalidIDs, id)
			continue // NOTE: jumps bad values
		}

		n, err := strconv.Atoi(id)
		if err != nil || n < 0 {
			invalidIDs = append(invalidIDs, id)
			continue
		}

		if _, exists := mp[id]; exists {
			continue // NOTE: jumps duplicates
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
		apierr := apierror.NewAPIError(fiber.StatusInternalServerError, apierror.ErrInternalServer)
		c.JSON(apierr)
		c.Status(fiber.StatusInternalServerError)
		return err
	}

	ic.log.Info("random list handled successfully, total items", "list_size", len(result))
	c.JSON(result)
	c.Status(fiber.StatusOK)
	return err
}

func (ic *ItemsController) handleListingIDs(c fiber.Ctx, ids []string) error {
	ic.log.Info("start handling query with ids")
	result, err := ic.findItems.FindWithIDs(ids)
	if err != nil {
		ic.log.Error("error while handling query with ids", "err", err)
		apierr := apierror.NewAPIError(fiber.StatusInternalServerError, apierror.ErrInternalServer)
		c.JSON(apierr)
		c.Status(fiber.StatusInternalServerError)
		return err
	}

	ic.log.Info("random list handled successfully, total items", "list_size", len(result))
	c.JSON(result)
	c.Status(fiber.StatusOK)
	return err
}

func (ic *ItemsController) Find(c fiber.Ctx) error {
	ids := c.Query("ids")
	ic.log.Info("request started", "ids", ids)
	if ids == "" {
		err := ic.handleRandomList(c)
		return err
	}

	parsedIds, invalidIDs := ic.parseRequestedIDs(ids)
	if len(invalidIDs) > 0 {
		ic.log.Warn("invalid IDs informed", "ids", invalidIDs)
	}
	if len(parsedIds) == 0 {
		c.Status(fiber.StatusBadRequest)
		apierr := apierror.NewAPIError(fiber.StatusBadRequest, fiber.ErrBadRequest.Message)
		c.JSON(apierr)
		return nil
		// return errors.New("no valid ID was informed")
	}

	err := ic.handleListingIDs(c, parsedIds)
	return err
}

func NewItemsController(findItems *items.FindItems, log *pkg.Logger) *ItemsController {
	return &ItemsController{findItems: findItems, log: log}
}
