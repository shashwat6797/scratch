package profile

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateInfoRequest struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateInfoRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
	)
}

type UpdatePasswordRequest struct {
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *UpdatePasswordRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("profile/Show", nil)
}

func UpdateInfo(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateInfoRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if form.Email != user.Email {
		exists, err := model.Query[models.User]().
			Where("email", "=", form.Email).
			Where("id", "!=", user.ID).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if exists {
			return web.Back().WithError("email", "The email has already been taken.")
		}
	}

	user.Name = form.Name
	user.Email = form.Email
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func UpdatePassword(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if !hash.Check(form.CurrentPassword, user.Password) {
		return web.Back().WithError("current_password", "The current password is incorrect.")
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user.Password = hashed
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type UpdateAvatarRequest struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *UpdateAvatarRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Avatar, rule.Required, rule.Image, rule.Max(5120)),
	)
}

func UpdateAvatar(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateAvatarRequest]()
	if err != nil {
		return web.Fail(err)
	}

	file, err := form.Avatar.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(form.Avatar.Name))
	if ext == "" {
		ext = ".png"
	}

	if err := os.MkdirAll("public/uploads/avatars", 0o755); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	filename := fmt.Sprintf("user_%d_%d%s", user.ID, time.Now().Unix(), ext)
	dstPath := filepath.Join("public/uploads/avatars", filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		return web.Fail(err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return web.Fail(err)
	}

	avatarURL := "/uploads/avatars/" + filename
	user.Avatar = &avatarURL
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
