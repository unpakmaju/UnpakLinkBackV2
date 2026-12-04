package presentation

import (
	"context"
	"log"
	"net/url"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/mehdihadeli/go-mediatr"

	"UnpakSiamida/common/helper"
	commoninfra "UnpakSiamida/common/infrastructure"
	commonpresentation "UnpakSiamida/common/presentation"
	login "UnpakSiamida/modules/account/application/Login"
	who "UnpakSiamida/modules/account/application/Whoami"
	domainaccount "UnpakSiamida/modules/account/domain"
)

// =======================================================
// POST /account
// =======================================================

// LoginHandler godoc
// @Summary Create new Account
// @Tags Account
// @Param username formData string true "Username"
// @Param password formData string true "Password"
// @Produce json
// @Success 200 {object} map[string]string "jwt"
// @Failure 400 {object} commoninfra.ResponseError
// @Failure 404 {object} commoninfra.ResponseError
// @Failure 409 {object} commoninfra.ResponseError
// @Failure 500 {object} commoninfra.ResponseError
// @Router /account [post]
func LoginHandlerfunc(c *fiber.Ctx) error {
	username := c.FormValue("username")
	password := c.FormValue("password")

	cmd := login.LoginCommand{
		Username: username,
		Password: password,
	}

	result, err := mediatr.Send[login.LoginCommand, *domainaccount.LoginResult](context.Background(), cmd)
	if err != nil {
		return commoninfra.HandleError(c, err)
	}

	return c.JSON(fiber.Map{
		// "user_id":       result.UserID,
		"access_token":  result.AccessToken,
		"refresh_token": result.RefreshToken,
	})
}

func WhoAmIHandler(c *fiber.Ctx) error {
	userID := c.FormValue("sid")

	cmd := who.WhoamiCommand{
		SID: userID,
	}
	result, err := mediatr.Send[who.WhoamiCommand, *domainaccount.Account](context.Background(), cmd)
	if err != nil {
		return commoninfra.HandleError(c, err)
	}

	return c.JSON(result)
}

func AvatarProxyHandler(c *fiber.Ctx) error {
	email := c.Query("email")
	username := c.Query("username")
	name := c.Query("name")
	refresh := c.Query("refresh")

	baseURL := os.Getenv("AVATAR_API_URL")
	if baseURL == "" {
		baseURL = "https://api-gadmin.unpak.ac.id/api/avatar"
	}

	reqURL, err := url.Parse(baseURL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Invalid avatar base URL")
	}

	q := reqURL.Query()
	if email != "" {
		q.Set("email", email)
	}
	if username != "" {
		q.Set("username", username)
	}
	if name != "" {
		q.Set("name", name)
	}
	if refresh == "1" {
		q.Set("refresh", "1")
	}
	reqURL.RawQuery = q.Encode()

	return c.Redirect(reqURL.String(), fiber.StatusFound)
}

func ModuleAccount(app *fiber.App) {
	pubKey, err := helper.LoadRSAPublicKey("public.pem")

	if err != nil {
		log.Fatal(err)
	}

	app.Post("/api/login", LoginHandlerfunc)
	app.Get("/api/whoami", commonpresentation.SmartCompress(), commonpresentation.JWTMiddleware(pubKey), WhoAmIHandler)
	app.Get("/api/avatar", AvatarProxyHandler)
}
