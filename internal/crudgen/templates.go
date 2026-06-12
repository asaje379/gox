package crudgen

const modelTemplate = `package {{ .Spec.Package }}

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type {{ .Spec.Name }} struct {
	ID string ` + "`json:\"id\" gorm:\"primaryKey;size:32\"`" + `
{{- range .Spec.Fields }}
	{{ .GoName }} {{ .GoType }} ` + "`json:\"{{ .JSON }}\"`" + `
{{- end }}
	CreatedAt time.Time ` + "`json:\"created_at\"`" + `
	UpdatedAt time.Time ` + "`json:\"updated_at\"`" + `
{{- if .Spec.SoftDelete }}
	DeletedAt gorm.DeletedAt ` + "`json:\"-\" gorm:\"index\"`" + `
{{- end }}
}

func (m *{{ .Spec.Name }}) BeforeCreate(*gorm.DB) error {
	if m.ID == "" {
		m.ID = randomID()
	}
	return nil
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&{{ .Spec.Name }}{})
}

func randomID() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes[:])
}
`

const dtoTemplate = `package {{ .Spec.Package }}

{{ if hasTime .Spec.Fields }}import "time"
{{ end }}
type Create{{ .Spec.Name }}Request struct {
{{- range .Spec.Fields }}
	{{ .GoName }} {{ .GoType }} ` + "`json:\"{{ .JSON }}\"`" + `
{{- end }}
}

type Update{{ .Spec.Name }}Request struct {
{{- range .Spec.Fields }}
	{{ .GoName }} {{ .GoType }} ` + "`json:\"{{ .JSON }}\"`" + `
{{- end }}
}
`

const repositoryTemplate = `package {{ .Spec.Package }}

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"{{ .ModulePath }}/internal/shared"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("{{ .Spec.Name }} not found")

type Repository interface {
	List(context.Context, shared.ListQuery) ([]{{ .Spec.Name }}, int64, error)
	ListDeleted(context.Context, shared.ListQuery) ([]{{ .Spec.Name }}, int64, error)
	GetByID(context.Context, string) (*{{ .Spec.Name }}, error)
	Create(context.Context, *{{ .Spec.Name }}) error
	Update(context.Context, *{{ .Spec.Name }}) error
	Delete(context.Context, string) error
	Restore(context.Context, string) error
	ForceDelete(context.Context, string) error
}

func NewRepository(db *gorm.DB) Repository {
	if db == nil {
		return NewMemoryRepository()
	}
	return NewGormRepository(db)
}

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) List(ctx context.Context, query shared.ListQuery) ([]{{ .Spec.Name }}, int64, error) {
	var items []{{ .Spec.Name }}
	statement := r.db.WithContext(ctx).Model(&{{ .Spec.Name }}{})
{{- $stringFields := stringFields .Spec.Fields }}
{{- if $stringFields }}
	if query.Search != "" {
		search := "%" + strings.ToLower(query.Search) + "%"
		statement = statement.Where({{ range $index, $field := $stringFields }}{{ if $index }}+" OR "+{{ end }}"LOWER({{ .JSON }}) LIKE ?"{{ end }}, {{ range $index, $field := $stringFields }}{{ if $index }}, {{ end }}search{{ end }})
	}
{{- end }}

	var total int64
	if err := statement.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sort := safeSort(query.Sort)
	if sort == "" {
		sort = "created_at"
	}
	statement = statement.Order(fmt.Sprintf("%s %s", sort, query.Order))
	if query.Page != 0 {
		statement = statement.Offset((query.Page - 1) * query.PerPage).Limit(query.PerPage)
	} else {
		statement = statement.Limit(shared.MaxSafeResults)
	}

	return items, total, statement.Find(&items).Error
}

func (r *GormRepository) GetByID(ctx context.Context, id string) (*{{ .Spec.Name }}, error) {
	var item {{ .Spec.Name }}
	err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &item, err
}

func (r *GormRepository) ListDeleted(ctx context.Context, query shared.ListQuery) ([]{{ .Spec.Name }}, int64, error) {
	var items []{{ .Spec.Name }}
	statement := r.db.WithContext(ctx).Unscoped().Model(&{{ .Spec.Name }}{}).Where("deleted_at IS NOT NULL")
{{- $stringFields := stringFields .Spec.Fields }}
{{- if $stringFields }}
	if query.Search != "" {
		search := "%" + strings.ToLower(query.Search) + "%"
		statement = statement.Where({{ range $index, $field := $stringFields }}{{ if $index }}+" OR "+{{ end }}"LOWER({{ .JSON }}) LIKE ?"{{ end }}, {{ range $index, $field := $stringFields }}{{ if $index }}, {{ end }}search{{ end }})
	}
{{- end }}

	var total int64
	if err := statement.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sort := safeSort(query.Sort)
	if sort == "" {
		sort = "deleted_at"
	}
	statement = statement.Order(fmt.Sprintf("%s %s", sort, query.Order))
	if query.Page != 0 {
		statement = statement.Offset((query.Page - 1) * query.PerPage).Limit(query.PerPage)
	} else {
		statement = statement.Limit(shared.MaxSafeResults)
	}

	return items, total, statement.Find(&items).Error
}

func (r *GormRepository) Create(ctx context.Context, item *{{ .Spec.Name }}) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *GormRepository) Update(ctx context.Context, item *{{ .Spec.Name }}) error {
	return r.db.WithContext(ctx).Save(item).Error
}

func (r *GormRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&{{ .Spec.Name }}{}, "id = ?", id).Error
}

func (r *GormRepository) Restore(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Unscoped().Model(&{{ .Spec.Name }}{}).Where("id = ?", id).Update("deleted_at", nil).Error
}

func (r *GormRepository) ForceDelete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&{{ .Spec.Name }}{}, "id = ?", id).Error
}

type MemoryRepository struct {
	mu    sync.RWMutex
	items map[string]*{{ .Spec.Name }}
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{items: map[string]*{{ .Spec.Name }}{}}
}

func (r *MemoryRepository) List(_ context.Context, query shared.ListQuery) ([]{{ .Spec.Name }}, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]{{ .Spec.Name }}, 0, len(r.items))
	for _, item := range r.items {
		if query.Search != "" && !strings.Contains(strings.ToLower(fmt.Sprint(*item)), strings.ToLower(query.Search)) {
			continue
		}
		items = append(items, *item)
	}

	total := int64(len(items))
	if query.Page == 0 {
		return items, total, nil
	}
	start := (query.Page - 1) * query.PerPage
	if start >= len(items) {
		return []{{ .Spec.Name }}{}, total, nil
	}
	end := start + query.PerPage
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], total, nil
}

func (r *MemoryRepository) GetByID(_ context.Context, id string) (*{{ .Spec.Name }}, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	item, ok := r.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	copy := *item
	return &copy, nil
}

func (r *MemoryRepository) ListDeleted(_ context.Context, query shared.ListQuery) ([]{{ .Spec.Name }}, int64, error) {
	return nil, 0, nil
}

func (r *MemoryRepository) Create(_ context.Context, item *{{ .Spec.Name }}) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if item.ID == "" {
		item.ID = randomID()
	}
	copy := *item
	r.items[item.ID] = &copy
	return nil
}

func (r *MemoryRepository) Update(_ context.Context, item *{{ .Spec.Name }}) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.items[item.ID]; !ok {
		return ErrNotFound
	}
	copy := *item
	r.items[item.ID] = &copy
	return nil
}

func (r *MemoryRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}

func (r *MemoryRepository) Restore(context.Context, string) error {
	return nil
}

func (r *MemoryRepository) ForceDelete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}

func safeSort(value string) string {
	switch value {
	case "created_at", "updated_at"{{ range .Spec.Fields }}, "{{ .JSON }}"{{ end }}:
		return value
	default:
		return "created_at"
	}
}
`

const serviceTemplate = `package {{ .Spec.Package }}

import (
	"context"

	"{{ .ModulePath }}/internal/shared"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) List(ctx context.Context, query shared.ListQuery) ([]{{ .Spec.Name }}, int64, error) {
	return s.repository.List(ctx, query)
}

func (s *Service) ListDeleted(ctx context.Context, query shared.ListQuery) ([]{{ .Spec.Name }}, int64, error) {
	return s.repository.ListDeleted(ctx, query)
}

func (s *Service) GetByID(ctx context.Context, id string) (*{{ .Spec.Name }}, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, input Create{{ .Spec.Name }}Request) (*{{ .Spec.Name }}, error) {
	item := &{{ .Spec.Name }}{
{{- range .Spec.Fields }}
		{{ .GoName }}: input.{{ .GoName }},
{{- end }}
	}
	if err := s.repository.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) Update(ctx context.Context, id string, input Update{{ .Spec.Name }}Request) (*{{ .Spec.Name }}, error) {
	item, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
{{- range .Spec.Fields }}
	item.{{ .GoName }} = input.{{ .GoName }}
{{- end }}
	if err := s.repository.Update(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repository.Delete(ctx, id)
}

func (s *Service) Restore(ctx context.Context, id string) error {
	return s.repository.Restore(ctx, id)
}

func (s *Service) ForceDelete(ctx context.Context, id string) error {
	return s.repository.ForceDelete(ctx, id)
}
`

const handlerTemplate = `package {{ .Spec.Package }}

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"{{ .ModulePath }}/internal/shared"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(ctx *gin.Context) {
	query := shared.ParseListQuery(ctx, 100)
	items, total, err := h.service.List(ctx.Request.Context(), query)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, shared.ListResponse[{{ .Spec.Name }}]{
		Data: items,
		Meta: shared.NewListMeta(query, total),
	})
}

func (h *Handler) Get(ctx *gin.Context) {
	item, err := h.service.GetByID(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		ctx.JSON(status, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, item)
}

func (h *Handler) Create(ctx *gin.Context) {
	var input Create{{ .Spec.Name }}Request
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	item, err := h.service.Create(ctx.Request.Context(), input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, item)
}

func (h *Handler) Update(ctx *gin.Context) {
	var input Update{{ .Spec.Name }}Request
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	item, err := h.service.Update(ctx.Request.Context(), ctx.Param("id"), input)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		ctx.JSON(status, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, item)
}

func (h *Handler) Delete(ctx *gin.Context) {
	if err := h.service.Delete(ctx.Request.Context(), ctx.Param("id")); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) Restore(ctx *gin.Context) {
	if err := h.service.Restore(ctx.Request.Context(), ctx.Param("id")); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) ForceDelete(ctx *gin.Context) {
	if err := h.service.ForceDelete(ctx.Request.Context(), ctx.Param("id")); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}
`

const routesTemplate = `package {{ .Spec.Package }}

import (
	"github.com/gin-gonic/gin"

	"{{ .ModulePath }}/internal/middleware"
)

func RegisterRoutes(group *gin.RouterGroup, checker middleware.RBACChecker, handler *Handler) {
	resource := group.Group("/{{ .Spec.Route }}")
	resource.GET("", withPermission(checker, "{{ .Spec.Route }}.view"), handler.List)
	resource.GET("/:id", withPermission(checker, "{{ .Spec.Route }}.view"), handler.Get)
	resource.POST("", withPermission(checker, "{{ .Spec.Route }}.create"), handler.Create)
	resource.PUT("/:id", withPermission(checker, "{{ .Spec.Route }}.update"), handler.Update)
	resource.PATCH("/:id", withPermission(checker, "{{ .Spec.Route }}.update"), handler.Update)
	resource.DELETE("/:id", withPermission(checker, "{{ .Spec.Route }}.delete"), handler.Delete)
	resource.POST("/:id/restore", withPermission(checker, "{{ .Spec.Route }}.restore"), handler.Restore)
	resource.DELETE("/:id/force", withPermission(checker, "{{ .Spec.Route }}.force_delete"), handler.ForceDelete)
}

func withPermission(checker middleware.RBACChecker, permissionCode string) gin.HandlerFunc {
	if checker == nil {
		return func(ctx *gin.Context) {
			ctx.Next()
		}
	}
	return middleware.RequirePermission(checker, permissionCode)
}
`

const permissionsTemplate = `package {{ .Spec.Package }}

import "{{ .ModulePath }}/internal/modules/rbac"

var Permissions = rbac.ResourcePermissions("{{ .Spec.Route }}")
`

const adminTemplate = `package {{ .Spec.Package }}

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"{{ .ModulePath }}/internal/admin"
	"{{ .ModulePath }}/internal/shared"
)

func AdminResource() admin.Resource {
	return admin.Resource{
		ID: "{{ .Spec.Route }}",
		Label: "{{ .Spec.Name }}",
		Route: "/admin/resources/{{ .Spec.Route }}",
		Description: "Generated {{ .Spec.Name }} resource",
		Fields: []admin.Field{
{{- range .Spec.Fields }}
			{Key: "{{ .JSON }}", Label: "{{ .GoName }}", Type: "{{ adminInputType . }}"},
{{- end }}
		},
	}
}

func RegisterAdminRoutes(group *gin.RouterGroup, handler *Handler) {
	group.GET("/resources/{{ .Spec.Route }}", handler.AdminList)
	group.GET("/resources/{{ .Spec.Route }}/new", handler.AdminNew)
	group.POST("/resources/{{ .Spec.Route }}", handler.AdminCreate)
	group.GET("/resources/{{ .Spec.Route }}/:id/edit", handler.AdminEdit)
	group.POST("/resources/{{ .Spec.Route }}/:id", handler.AdminUpdate)
	group.POST("/resources/{{ .Spec.Route }}/:id/delete", handler.AdminDelete)
	group.GET("/resources/{{ .Spec.Route }}/trash", handler.AdminTrash)
	group.POST("/resources/{{ .Spec.Route }}/:id/restore", handler.AdminRestore)
	group.POST("/resources/{{ .Spec.Route }}/:id/force-delete", handler.AdminForceDelete)
}

func (h *Handler) AdminList(ctx *gin.Context) {
	query := shared.ParseListQuery(ctx, 50)
	items, total, err := h.service.List(ctx.Request.Context(), query)
	if err != nil {
		ctx.String(http.StatusInternalServerError, err.Error())
		return
	}
	admin.RenderResourceList(ctx, AdminResource(), adminRows(items), shared.NewListMeta(query, total), ctx.Query("notice"))
}

func (h *Handler) AdminNew(ctx *gin.Context) {
	admin.RenderResourceForm(ctx, AdminResource(), "/admin/resources/{{ .Spec.Route }}", map[string]string{}, nil, "create")
}

func (h *Handler) AdminCreate(ctx *gin.Context) {
	input, errors := bindCreate{{ .Spec.Name }}AdminInput(ctx)
	if len(errors) > 0 {
		admin.RenderResourceForm(ctx, AdminResource(), "/admin/resources/{{ .Spec.Route }}", adminFormValues(ctx), errors, "create")
		return
	}
	if _, err := h.service.Create(ctx.Request.Context(), input); err != nil {
		admin.RenderResourceForm(ctx, AdminResource(), "/admin/resources/{{ .Spec.Route }}", adminFormValues(ctx), []string{err.Error()}, "create")
		return
	}
	ctx.Redirect(http.StatusFound, "/admin/resources/{{ .Spec.Route }}?notice=created")
}

func (h *Handler) AdminEdit(ctx *gin.Context) {
	item, err := h.service.GetByID(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		ctx.String(http.StatusNotFound, err.Error())
		return
	}
	admin.RenderResourceForm(ctx, AdminResource(), "/admin/resources/{{ .Spec.Route }}/"+item.ID, adminValues(item), nil, "edit")
}

func (h *Handler) AdminUpdate(ctx *gin.Context) {
	input, errors := bindUpdate{{ .Spec.Name }}AdminInput(ctx)
	if len(errors) > 0 {
		admin.RenderResourceForm(ctx, AdminResource(), "/admin/resources/{{ .Spec.Route }}/"+ctx.Param("id"), adminFormValues(ctx), errors, "edit")
		return
	}
	if _, err := h.service.Update(ctx.Request.Context(), ctx.Param("id"), input); err != nil {
		admin.RenderResourceForm(ctx, AdminResource(), "/admin/resources/{{ .Spec.Route }}/"+ctx.Param("id"), adminFormValues(ctx), []string{err.Error()}, "edit")
		return
	}
	ctx.Redirect(http.StatusFound, "/admin/resources/{{ .Spec.Route }}?notice=updated")
}

func (h *Handler) AdminDelete(ctx *gin.Context) {
	if err := h.service.Delete(ctx.Request.Context(), ctx.Param("id")); err != nil {
		ctx.String(http.StatusInternalServerError, err.Error())
		return
	}
	ctx.Redirect(http.StatusFound, "/admin/resources/{{ .Spec.Route }}?notice=deleted")
}

func (h *Handler) AdminTrash(ctx *gin.Context) {
	query := shared.ParseListQuery(ctx, 50)
	items, total, err := h.service.ListDeleted(ctx.Request.Context(), query)
	if err != nil {
		ctx.String(http.StatusInternalServerError, err.Error())
		return
	}
	resource := AdminResource()
	resource.Route = resource.Route + "/trash"
	admin.RenderTrashList(ctx, resource, adminRows(items), shared.NewListMeta(query, total), ctx.Query("notice"))
}

func (h *Handler) AdminRestore(ctx *gin.Context) {
	if err := h.service.Restore(ctx.Request.Context(), ctx.Param("id")); err != nil {
		ctx.String(http.StatusInternalServerError, err.Error())
		return
	}
	ctx.Redirect(http.StatusFound, "/admin/resources/{{ .Spec.Route }}/trash?notice=restored")
}

func (h *Handler) AdminForceDelete(ctx *gin.Context) {
	if err := h.service.ForceDelete(ctx.Request.Context(), ctx.Param("id")); err != nil {
		ctx.String(http.StatusInternalServerError, err.Error())
		return
	}
	ctx.Redirect(http.StatusFound, "/admin/resources/{{ .Spec.Route }}/trash?notice=permanently_deleted")
}

func adminRows(items []{{ .Spec.Name }}) []admin.Row {
	rows := make([]admin.Row, 0, len(items))
	for _, item := range items {
		rows = append(rows, admin.Row{
			ID: item.ID,
			Cells: []admin.Cell{
{{- range .Spec.Fields }}
				{Label: "{{ .GoName }}", Value: adminFormat(item.{{ .GoName }})},
{{- end }}
			},
		})
	}
	return rows
}

func adminValues(item *{{ .Spec.Name }}) map[string]string {
	return map[string]string{
{{- range .Spec.Fields }}
		"{{ .JSON }}": adminFormat(item.{{ .GoName }}),
{{- end }}
	}
}

func adminFormValues(ctx *gin.Context) map[string]string {
	return map[string]string{
{{- range .Spec.Fields }}
		"{{ .JSON }}": ctx.PostForm("{{ .JSON }}"),
{{- end }}
	}
}

func bindCreate{{ .Spec.Name }}AdminInput(ctx *gin.Context) (Create{{ .Spec.Name }}Request, []string) {
	var errors []string
	return Create{{ .Spec.Name }}Request{
{{- range .Spec.Fields }}
{{- if eq .GoType "int" }}
		{{ .GoName }}: adminFormInt(ctx, "{{ .JSON }}", "{{ .GoName }}", &errors),
{{- else if eq .GoType "float64" }}
		{{ .GoName }}: adminFormFloat(ctx, "{{ .JSON }}", "{{ .GoName }}", &errors),
{{- else if eq .GoType "bool" }}
		{{ .GoName }}: adminFormBool(ctx, "{{ .JSON }}"),
{{- else if eq .GoType "time.Time" }}
		{{ .GoName }}: adminFormTime(ctx, "{{ .JSON }}", "{{ .GoName }}", &errors),
{{- else }}
		{{ .GoName }}: ctx.PostForm("{{ .JSON }}"),
{{- end }}
{{- end }}
	}, errors
}

func bindUpdate{{ .Spec.Name }}AdminInput(ctx *gin.Context) (Update{{ .Spec.Name }}Request, []string) {
	var errors []string
	return Update{{ .Spec.Name }}Request{
{{- range .Spec.Fields }}
{{- if eq .GoType "int" }}
		{{ .GoName }}: adminFormInt(ctx, "{{ .JSON }}", "{{ .GoName }}", &errors),
{{- else if eq .GoType "float64" }}
		{{ .GoName }}: adminFormFloat(ctx, "{{ .JSON }}", "{{ .GoName }}", &errors),
{{- else if eq .GoType "bool" }}
		{{ .GoName }}: adminFormBool(ctx, "{{ .JSON }}"),
{{- else if eq .GoType "time.Time" }}
		{{ .GoName }}: adminFormTime(ctx, "{{ .JSON }}", "{{ .GoName }}", &errors),
{{- else }}
		{{ .GoName }}: ctx.PostForm("{{ .JSON }}"),
{{- end }}
{{- end }}
	}, errors
}

func adminFormInt(ctx *gin.Context, key, label string, errors *[]string) int {
	value, err := strconv.Atoi(ctx.PostForm(key))
	if err != nil {
		*errors = append(*errors, label+" must be an integer")
	}
	return value
}

func adminFormFloat(ctx *gin.Context, key, label string, errors *[]string) float64 {
	value, err := strconv.ParseFloat(ctx.PostForm(key), 64)
	if err != nil {
		*errors = append(*errors, label+" must be a number")
	}
	return value
}

func adminFormBool(ctx *gin.Context, key string) bool {
	value := ctx.PostForm(key)
	return value == "on" || value == "true" || value == "1"
}

func adminFormTime(ctx *gin.Context, key, label string, errors *[]string) time.Time {
	value := ctx.PostForm(key)
	if value == "" {
		return time.Time{}
	}
	parsed, err := time.Parse("2006-01-02T15:04", value)
	if err != nil {
		*errors = append(*errors, label+" must be a date/time")
	}
	return parsed
}

func adminFormat(value any) string {
	switch typed := value.(type) {
	case time.Time:
		if typed.IsZero() {
			return ""
		}
		return typed.Format("2006-01-02T15:04")
	default:
		return fmt.Sprint(value)
	}
}
`

const handlerTestTemplate = `package {{ .Spec.Package }}

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCRUDHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHandler(NewService(NewMemoryRepository()))
	RegisterRoutes(router.Group("/api"), nil, handler)

	createBody := bytes.NewBufferString(` + "`" + `{
{{- range $index, $field := .Spec.Fields }}{{ if $index }},{{ end }}
  "{{ .JSON }}": {{ if eq .GoType "string" }}"sample"{{ else if eq .GoType "bool" }}true{{ else }}12{{ end }}
{{- end }}
}` + "`" + `)
	createResponse := httptest.NewRecorder()
	router.ServeHTTP(createResponse, httptest.NewRequest(http.MethodPost, "/api/{{ .Spec.Route }}", createBody))
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("expected create status 201, got %d: %s", createResponse.Code, createResponse.Body.String())
	}

	var created {{ .Spec.Name }}
	if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	listResponse := httptest.NewRecorder()
	router.ServeHTTP(listResponse, httptest.NewRequest(http.MethodGet, "/api/{{ .Spec.Route }}?page=1&per_page=20", nil))
	if listResponse.Code != http.StatusOK {
		t.Fatalf("expected list status 200, got %d", listResponse.Code)
	}
	var listPayload struct {
		Data []{{ .Spec.Name }} ` + "`json:\"data\"`" + `
		Meta struct {
			Page int ` + "`json:\"page\"`" + `
			PerPage int ` + "`json:\"per_page\"`" + `
			Total int64 ` + "`json:\"total\"`" + `
		} ` + "`json:\"meta\"`" + `
	}
	if err := json.Unmarshal(listResponse.Body.Bytes(), &listPayload); err != nil {
		t.Fatal(err)
	}
	if listPayload.Meta.Page != 1 || listPayload.Meta.PerPage != 20 || listPayload.Meta.Total != 1 {
		t.Fatalf("expected standard list meta, got %+v", listPayload.Meta)
	}

	getResponse := httptest.NewRecorder()
	router.ServeHTTP(getResponse, httptest.NewRequest(http.MethodGet, "/api/{{ .Spec.Route }}/"+created.ID, nil))
	if getResponse.Code != http.StatusOK {
		t.Fatalf("expected get status 200, got %d", getResponse.Code)
	}

	deleteResponse := httptest.NewRecorder()
	router.ServeHTTP(deleteResponse, httptest.NewRequest(http.MethodDelete, "/api/{{ .Spec.Route }}/"+created.ID, nil))
	if deleteResponse.Code != http.StatusOK {
		t.Fatalf("expected delete status 200, got %d", deleteResponse.Code)
	}
}

func TestAdminCRUDHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHandler(NewService(NewMemoryRepository()))
	RegisterAdminRoutes(router.Group("/admin"), handler)

	form := url.Values{}
{{- range .Spec.Fields }}
{{- if eq .GoType "bool" }}
	form.Set("{{ .JSON }}", "on")
{{- else if eq .GoType "time.Time" }}
	form.Set("{{ .JSON }}", "2026-01-02T15:04")
{{- else if eq .GoType "string" }}
	form.Set("{{ .JSON }}", "sample")
{{- else }}
	form.Set("{{ .JSON }}", "12")
{{- end }}
{{- end }}
	createResponse := httptest.NewRecorder()
	createRequest := httptest.NewRequest(http.MethodPost, "/admin/resources/{{ .Spec.Route }}", strings.NewReader(form.Encode()))
	createRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	router.ServeHTTP(createResponse, createRequest)
	if createResponse.Code != http.StatusFound {
		t.Fatalf("expected admin create redirect, got %d: %s", createResponse.Code, createResponse.Body.String())
	}

	listResponse := httptest.NewRecorder()
	router.ServeHTTP(listResponse, httptest.NewRequest(http.MethodGet, "/admin/resources/{{ .Spec.Route }}", nil))
	if listResponse.Code != http.StatusOK {
		t.Fatalf("expected admin list status 200, got %d", listResponse.Code)
	}
	if !strings.Contains(listResponse.Body.String(), "{{ .Spec.Name }}") {
		t.Fatalf("expected admin list to render resource name:\n%s", listResponse.Body.String())
	}
}
`

const permissionsTestTemplate = `package {{ .Spec.Package }}

import "testing"

func TestPermissions(t *testing.T) {
	if len(Permissions) == 0 {
		t.Fatal("expected generated permissions")
	}
	if Permissions[0].Code != "{{ .Spec.Route }}.view" {
		t.Fatalf("expected first permission to use resource.action format, got %q", Permissions[0].Code)
	}
}
`
