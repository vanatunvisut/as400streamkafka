package handlers

import (
	"encoding/json"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/datasync/internal/testutil"
)

func TestBadRequest(t *testing.T) {
	helper := testutil.NewHTTPTestHelper(t)

	helper.App.Get("/test", func(c *fiber.Ctx) error {
		return BadRequest(c, "Invalid input")
	})

	resp := helper.Get("/test", nil)

	assert.Equal(t, 400, resp.Code)

	var result ErrorResponse
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.False(t, result.Success)
	assert.Equal(t, "Invalid input", result.Error)
	assert.Equal(t, "BAD_REQUEST", result.Code)
}

func TestUnauthorized(t *testing.T) {
	helper := testutil.NewHTTPTestHelper(t)

	helper.App.Get("/test", func(c *fiber.Ctx) error {
		return Unauthorized(c, "Invalid token")
	})

	resp := helper.Get("/test", nil)

	assert.Equal(t, 401, resp.Code)

	var result ErrorResponse
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.False(t, result.Success)
	assert.Equal(t, "Invalid token", result.Error)
	assert.Equal(t, "UNAUTHORIZED", result.Code)
}

func TestUnauthorized_DefaultMessage(t *testing.T) {
	helper := testutil.NewHTTPTestHelper(t)

	helper.App.Get("/test", func(c *fiber.Ctx) error {
		return Unauthorized(c, "")
	})

	resp := helper.Get("/test", nil)

	assert.Equal(t, 401, resp.Code)

	var result ErrorResponse
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.False(t, result.Success)
	assert.Equal(t, "Unauthorized", result.Error)
	assert.Equal(t, "UNAUTHORIZED", result.Code)
}

func TestForbidden(t *testing.T) {
	helper := testutil.NewHTTPTestHelper(t)

	helper.App.Get("/test", func(c *fiber.Ctx) error {
		return Forbidden(c, "Access denied")
	})

	resp := helper.Get("/test", nil)

	assert.Equal(t, 403, resp.Code)

	var result ErrorResponse
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.False(t, result.Success)
	assert.Equal(t, "Access denied", result.Error)
	assert.Equal(t, "FORBIDDEN", result.Code)
}

func TestNotFound(t *testing.T) {
	helper := testutil.NewHTTPTestHelper(t)

	helper.App.Get("/test", func(c *fiber.Ctx) error {
		return NotFound(c, "User not found")
	})

	resp := helper.Get("/test", nil)

	assert.Equal(t, 404, resp.Code)

	var result ErrorResponse
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.False(t, result.Success)
	assert.Equal(t, "User not found", result.Error)
	assert.Equal(t, "NOT_FOUND", result.Code)
}

func TestNotFound_DefaultMessage(t *testing.T) {
	helper := testutil.NewHTTPTestHelper(t)

	helper.App.Get("/test", func(c *fiber.Ctx) error {
		return NotFound(c, "")
	})

	resp := helper.Get("/test", nil)

	assert.Equal(t, 404, resp.Code)

	var result ErrorResponse
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.False(t, result.Success)
	assert.Equal(t, "Resource not found", result.Error)
}

func TestInternalError(t *testing.T) {
	helper := testutil.NewHTTPTestHelper(t)

	helper.App.Get("/test", func(c *fiber.Ctx) error {
		return InternalError(c, "Database error")
	})

	resp := helper.Get("/test", nil)

	assert.Equal(t, 500, resp.Code)

	var result ErrorResponse
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.False(t, result.Success)
	assert.Equal(t, "Database error", result.Error)
	assert.Equal(t, "INTERNAL_ERROR", result.Code)
}

func TestInternalError_DefaultMessage(t *testing.T) {
	helper := testutil.NewHTTPTestHelper(t)

	helper.App.Get("/test", func(c *fiber.Ctx) error {
		return InternalError(c, "")
	})

	resp := helper.Get("/test", nil)

	assert.Equal(t, 500, resp.Code)

	var result ErrorResponse
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.False(t, result.Success)
	assert.Equal(t, "Internal server error", result.Error)
}

func TestErrorHandler_FiberError(t *testing.T) {
	// Create Fiber app with custom error handler
	app := fiber.New(fiber.Config{
		ErrorHandler: ErrorHandler,
	})

	app.Get("/test", func(c *fiber.Ctx) error {
		return fiber.NewError(fiber.StatusTeapot, "I'm a teapot")
	})

	helper := &testutil.HTTPTestHelper{App: app, T: t}
	resp := helper.Get("/test", nil)

	assert.Equal(t, 418, resp.Code)

	var result ErrorResponse
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.False(t, result.Success)
	assert.Equal(t, "I'm a teapot", result.Error)
}

func TestErrorHandler_StandardError(t *testing.T) {
	// Create Fiber app with custom error handler
	app := fiber.New(fiber.Config{
		ErrorHandler: ErrorHandler,
	})

	app.Get("/test", func(c *fiber.Ctx) error {
		return fiber.NewError(fiber.StatusInternalServerError, "Something went wrong")
	})

	helper := &testutil.HTTPTestHelper{App: app, T: t}
	resp := helper.Get("/test", nil)

	assert.Equal(t, 500, resp.Code)

	var result ErrorResponse
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.False(t, result.Success)
	assert.Equal(t, "Something went wrong", result.Error)
}
