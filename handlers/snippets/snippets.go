package snippets

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"go.laravel.com/crypt"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SnippetRequest struct {
	Title     string `json:"title"`
	Content   string `json:"content"`
	Tags      string `json:"tags"`
	Encrypted bool   `json:"encrypted"`
	Password  string `json:"password"`
}

func blindIndexToken(key, token string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(strings.ToLower(token)))
	return hex.EncodeToString(mac.Sum(nil))[:16]
}

func buildSearchIndex(key, content string) string {
	words := strings.FieldsFunc(strings.ToLower(content), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-'
	})
	seen := make(map[string]struct{}, len(words))
	tokens := make([]string, 0, len(words))
	for _, w := range words {
		if len(w) < 2 {
			continue
		}
		tok := blindIndexToken(key, w)
		if _, ok := seen[tok]; !ok {
			seen[tok] = struct{}{}
			tokens = append(tokens, tok)
		}
	}
	return strings.Join(tokens, " ")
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

	appKey := os.Getenv("APP_KEY")
	for _, term := range strings.Fields(q) {
		pattern := "%" + term + "%"
		blindPattern := "%" + blindIndexToken(appKey, term) + "%"
		query = query.WhereGroup(func(g *model.Builder[models.Snippet]) *model.Builder[models.Snippet] {
			return g.Where("title", "like", pattern).
				OrWhere("tags", "like", pattern).
				OrWhereGroup(func(sub *model.Builder[models.Snippet]) *model.Builder[models.Snippet] {
					return sub.Where("encrypted", "=", false).Where("content", "like", pattern)
				}).
				OrWhereGroup(func(sub *model.Builder[models.Snippet]) *model.Builder[models.Snippet] {
					return sub.Where("encrypted", "=", true).Where("search_index", "like", blindPattern)
				})
		})
	}

	items, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	for i := range items {
		if items[i].Encrypted {
			decrypted, err := crypt.DecryptString(r, items[i].Content)
			if err == nil {
				items[i].Content = decrypted
			}
		}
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

	u, err := uuid.NewV7()
	if err != nil {
		return web.Fail(err)
	}

	content := form.Content
	var searchIndex *string
	if form.Encrypted {
		encrypted, err := crypt.EncryptString(r, form.Content)
		if err != nil {
			return web.Fail(err)
		}
		content = encrypted
		idx := buildSearchIndex(os.Getenv("APP_KEY"), form.Content)
		searchIndex = &idx
	}

	snippet := models.Snippet{
		UUID:        u.String(),
		UserID:      models.CurrentUser(r).ID,
		Title:       form.Title,
		Content:     content,
		Tags:        strings.TrimSpace(form.Tags),
		Encrypted:   form.Encrypted,
		SearchIndex: searchIndex,
	}
	if err := model.Create(r, &snippet); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func Update(r *web.Request) *web.Response {
	snippet, err := model.Query[models.Snippet]().
		Where("uuid", "=", r.PathValue("snippet")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if snippet.UserID != user.ID {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[SnippetRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if snippet.Encrypted && !form.Encrypted {
		if form.Password == "" || !hash.Check(form.Password, user.Password) {
			return web.Abort(http.StatusUnprocessableEntity)
		}
	}

	content := form.Content
	var searchIndex *string
	if form.Encrypted {
		encrypted, err := crypt.EncryptString(r, form.Content)
		if err != nil {
			return web.Fail(err)
		}
		content = encrypted
		idx := buildSearchIndex(os.Getenv("APP_KEY"), form.Content)
		searchIndex = &idx
	}

	snippet.Title = form.Title
	snippet.Content = content
	snippet.Tags = strings.TrimSpace(form.Tags)
	snippet.Encrypted = form.Encrypted
	snippet.SearchIndex = searchIndex

	if err := model.Save(r, &snippet); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func Destroy(r *web.Request) *web.Response {
	snippet, err := model.Query[models.Snippet]().
		Where("uuid", "=", r.PathValue("snippet")).
		First(r)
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
