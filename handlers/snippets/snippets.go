package snippets

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SnippetRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Tags    string `json:"tags"`
}

func (f *SnippetRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Content, rule.Required),
		rule.Field(&f.Tags, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))

	query := model.Query[models.Snippet]().
		Where("user_id", "=", user.ID).
		OrderByDesc("updated_at")

	for _, term := range strings.Fields(q) {
		pattern := "%" + term + "%"
		query = query.WhereGroup(func(g *model.Builder[models.Snippet]) *model.Builder[models.Snippet] {
			return g.Where("title", "like", pattern).
				OrWhere("tags", "like", pattern).
				OrWhere("content", "like", pattern)
		})
	}

	items, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("snippets/Index", inertia.Props{
		"snippets": items,
		"filters": map[string]string{
			"q": q,
		},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SnippetRequest]()
	if err != nil {
		return web.Fail(err)
	}

	snippet := models.Snippet{
		UserID:  models.CurrentUser(r).ID,
		Title:   form.Title,
		Content: form.Content,
		Tags:    strings.TrimSpace(form.Tags),
	}
	if err := model.Create(r, &snippet); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func Update(r *web.Request) *web.Response {
	snippet, err := model.FromRoute[models.Snippet](r, "snippet")
	if err != nil {
		return web.Fail(err)
	}
	if snippet.UserID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[SnippetRequest]()
	if err != nil {
		return web.Fail(err)
	}

	snippet.Title = form.Title
	snippet.Content = form.Content
	snippet.Tags = strings.TrimSpace(form.Tags)

	if err := model.Save(r, &snippet); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func Destroy(r *web.Request) *web.Response {
	snippet, err := model.FromRoute[models.Snippet](r, "snippet")
	if err != nil {
		return web.Fail(err)
	}
	if snippet.UserID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusForbidden)
	}

	if err := model.Delete(r, &snippet); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}
