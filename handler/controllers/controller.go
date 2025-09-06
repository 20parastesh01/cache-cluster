package controllers

import (
	"bytes"
	"cache/internal/config"
	httpHelper "cache/internal/helper/http"
	helper "cache/internal/helper/node"
	"cache/internal/repositories"
	"cache/internal/repositories/models"
	"cache/internal/services"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

const (
	GET  = "GET"
	POST = "POST"
)

type Controller interface {
	Get(c *fiber.Ctx) error
	Post(c *fiber.Ctx) error
}

type controller struct {
	service    services.CacheService
	httpClient httpHelper.Client
}

func NewCacheController(service services.CacheService, httpClient httpHelper.Client) Controller {
	return &controller{
		service:    service,
		httpClient: httpClient,
	}
}

func (c *controller) Get(ctx *fiber.Ctx) error {
	key := ctx.Params("key")
	if key == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "key is required",
		})
	}

	// Node handling
	nodeIndex := helper.NodeIndex(key, config.NewApp.TotalNodes)
	nodePort := config.NodesMap[nodeIndex]
	if nodePort == 0 {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "such node does not exist",
		})
	}

	if nodePort != config.NewApp.Port {
		url := fmt.Sprintf("http://localhost:%d/%s", nodePort, key)
		log.Println("redirecting to", url)

		return c.handleRedirect(ctx, GET, url, nil)
	}

	cache, err := c.service.GetCache(key)
	if err != nil {
		if err == repositories.ErrKeyNotFound {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "key not found",
			})
		}

		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if cache.Value == nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "key not found",
		})
	}

	return c.sendResponse(ctx, cache)
}

func (c *controller) sendResponse(ctx *fiber.Ctx, cache models.Cache) error {
	if cache.ContentType != "" {
		ctx.Set("Content-Type", cache.ContentType)
	}

	switch v := cache.Value.(type) {
	case []byte:
		return ctx.Status(fiber.StatusOK).Send(v)
	case string:
		return ctx.Status(fiber.StatusOK).Send([]byte(v))
	case interface{}:
		if cache.ContentType == "application/json" {
			return ctx.Status(fiber.StatusOK).JSON(v)
		}
		if bytes, ok := v.([]byte); ok {
			return ctx.Status(fiber.StatusOK).Send(bytes)
		}
		return ctx.Status(fiber.StatusOK).JSON(v)
	default:
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "unsupported value type",
		})
	}
}

func (c *controller) Post(ctx *fiber.Ctx) error {
	key := ctx.Params("key")
	if key == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "key is required",
		})
	}

	// Node handling
	nodeIndex := helper.NodeIndex(key, config.NewApp.TotalNodes)
	nodePort := config.NodesMap[nodeIndex]
	if nodePort == 0 {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "such node does not exist",
		})
	}

	if nodePort != config.NewApp.Port {
		url := fmt.Sprintf("http://localhost:%d/%s", nodePort, key)
		log.Println("redirecting to", url)
		body := bytes.NewReader(ctx.Body())

		return c.handleRedirect(ctx, POST, url, body)
	}

	contentType := ctx.Get("Content-Type")
	value, err := c.processRequestBody(ctx, contentType)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if value == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "value is required",
		})
	}

	cache := models.Cache{
		Key:         key,
		Value:       value,
		ContentType: contentType,
		CreatedAt:   time.Now(),
	}

	err = c.service.SetCache(cache)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON("OK")
}

func (c *controller) processRequestBody(ctx *fiber.Ctx, contentType string) ([]byte, error) {
	switch {
	case strings.Contains(contentType, "multipart/form-data"):
		return c.processMultipartForm(ctx)
	case strings.Contains(contentType, "application/json"):
		return c.processJSON(ctx)
	case strings.Contains(contentType, "text/") || strings.Contains(contentType, "application/x-www-form-urlencoded"):
		return ctx.Body(), nil
	default:
		return ctx.Body(), nil
	}
}

func (c *controller) processMultipartForm(ctx *fiber.Ctx) ([]byte, error) {
	form, err := ctx.MultipartForm()
	if err != nil {
		return nil, fmt.Errorf("failed to parse multipart form: %w", err)
	}

	files := form.File["file"]
	if len(files) == 0 {
		return nil, fmt.Errorf("no file uploaded")
	}

	file := files[0]
	openedFile, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer openedFile.Close()

	fileContent, err := io.ReadAll(openedFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return fileContent, nil
}

func (c *controller) processJSON(ctx *fiber.Ctx) ([]byte, error) {
	var jsonData interface{}
	if err := json.Unmarshal(ctx.Body(), &jsonData); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	return ctx.Body(), nil
}

func (c *controller) handleRedirect(ctx *fiber.Ctx, method string, url string, body io.Reader) error {
	var response *httpHelper.Response

	switch method {
	case GET:
		response = c.httpClient.Get(url)
	case POST:
		response = c.httpClient.Post(url, ctx.Get("Content-Type"), body)
	default:
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request method",
		})
	}

	if response.Error != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to perform request",
		})
	}

	if response.StatusCode == fiber.StatusOK {
		if method == GET {
			return ctx.Status(response.StatusCode).Send(response.Body)
		}
		return ctx.Status(response.StatusCode).JSON("OK")
	}

	errorMsg, err := httpHelper.ParseErrorResponse(response.Body)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.Status(response.StatusCode).JSON(fiber.Map{
		"error": errorMsg,
	})
}
