package delivery

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"testing"
	"time"

	"vibe_market/backend/services/onlineconf/internal/domain"
	"vibe_market/backend/services/onlineconf/internal/usecase"

	"github.com/golang-jwt/jwt/v5"
)

type handlerMemoryRepo struct {
	configs map[int64]domain.Config
	flags   map[int64]domain.FeatureFlag
	history []domain.HistoryEntry
	admin   domain.Admin
	nextID  int64
}

func newHandlerMemoryRepo() *handlerMemoryRepo {
	return &handlerMemoryRepo{
		configs: make(map[int64]domain.Config),
		flags:   make(map[int64]domain.FeatureFlag),
		nextID:  1,
		admin:   domain.Admin{UserID: 42, Role: domain.AdminRoleAdmin},
	}
}

func (r *handlerMemoryRepo) List(scope, query string) ([]domain.Config, error) {
	result := make([]domain.Config, 0)
	for _, cfg := range r.configs {
		if (scope == "" || cfg.Scope == scope) && (query == "" || cfg.Key == query) {
			result = append(result, cfg)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (r *handlerMemoryRepo) GetByID(id int64) (domain.Config, error) {
	cfg, ok := r.configs[id]
	if !ok {
		return domain.Config{}, domain.ErrConfigNotFound
	}
	return cfg, nil
}

func (r *handlerMemoryRepo) CreateConfig(cfg domain.Config) (domain.Config, error) {
	for _, existing := range r.configs {
		if existing.Key == cfg.Key && existing.Scope == cfg.Scope {
			return domain.Config{}, domain.ErrConfigAlreadyExists
		}
	}
	cfg.ID = r.nextID
	r.nextID++
	r.configs[cfg.ID] = cfg
	return cfg, nil
}

func (r *handlerMemoryRepo) Update(cfg domain.Config) (domain.Config, error) {
	old, ok := r.configs[cfg.ID]
	if !ok {
		return domain.Config{}, domain.ErrConfigNotFound
	}
	cfg.Key, cfg.Scope, cfg.CreatedBy = old.Key, old.Scope, old.CreatedBy
	r.configs[cfg.ID] = cfg
	return cfg, nil
}

func (r *handlerMemoryRepo) Delete(id int64) (domain.Config, error) {
	cfg, err := r.GetByID(id)
	if err != nil {
		return domain.Config{}, err
	}
	delete(r.configs, id)
	return cfg, nil
}

func (r *handlerMemoryRepo) ListFlags(scope, query string) ([]domain.FeatureFlag, error) {
	result := make([]domain.FeatureFlag, 0)
	for _, flag := range r.flags {
		if (scope == "" || flag.Scope == scope) && (query == "" || flag.Key == query) {
			result = append(result, flag)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (r *handlerMemoryRepo) GetFlag(id int64) (domain.FeatureFlag, error) {
	flag, ok := r.flags[id]
	if !ok {
		return domain.FeatureFlag{}, domain.ErrFeatureFlagNotFound
	}
	return flag, nil
}

func (r *handlerMemoryRepo) CreateFlag(flag domain.FeatureFlag) (domain.FeatureFlag, error) {
	for _, existing := range r.flags {
		if existing.Key == flag.Key && existing.Scope == flag.Scope {
			return domain.FeatureFlag{}, domain.ErrFeatureFlagAlreadyExists
		}
	}
	flag.ID = r.nextID
	r.nextID++
	r.flags[flag.ID] = flag
	return flag, nil
}

func (r *handlerMemoryRepo) UpdateFlag(flag domain.FeatureFlag) (domain.FeatureFlag, error) {
	old, ok := r.flags[flag.ID]
	if !ok {
		return domain.FeatureFlag{}, domain.ErrFeatureFlagNotFound
	}
	flag.Key, flag.Scope, flag.CreatedBy = old.Key, old.Scope, old.CreatedBy
	r.flags[flag.ID] = flag
	return flag, nil
}

func (r *handlerMemoryRepo) DeleteFlag(id int64) (domain.FeatureFlag, error) {
	flag, err := r.GetFlag(id)
	if err != nil {
		return domain.FeatureFlag{}, err
	}
	delete(r.flags, id)
	return flag, nil
}

func (r *handlerMemoryRepo) CreateHistory(entry domain.HistoryEntry) error {
	r.history = append(r.history, entry)
	return nil
}

func (r *handlerMemoryRepo) ListHistory(string, int64, int) ([]domain.HistoryEntry, error) {
	return r.history, nil
}

func (r *handlerMemoryRepo) GetByUserID(int64) (domain.Admin, error) { return r.admin, nil }

type handlerFixture struct {
	repo    *handlerMemoryRepo
	configs *usecase.ConfigUsecase
	flags   *usecase.FeatureFlagUsecase
	runtime *usecase.RuntimeUsecase
	cache   *usecase.RuntimeCache
}

func newHandlerFixture(t *testing.T) handlerFixture {
	t.Helper()
	repo := newHandlerMemoryRepo()
	cache := usecase.NewRuntimeCache(configRepoAdapter{repo}, flagRepoAdapter{repo}, nil)
	if err := cache.Refresh(); err != nil {
		t.Fatal(err)
	}
	return handlerFixture{
		repo:    repo,
		configs: usecase.NewConfigUsecase(configRepoAdapter{repo}, historyRepoAdapter{repo}, cache),
		flags:   usecase.NewFeatureFlagUsecase(flagRepoAdapter{repo}, historyRepoAdapter{repo}, cache),
		runtime: usecase.NewRuntimeUsecase(cache),
		cache:   cache,
	}
}

type configRepoAdapter struct{ repo *handlerMemoryRepo }

func (a configRepoAdapter) List(s, q string) ([]domain.Config, error) { return a.repo.List(s, q) }
func (a configRepoAdapter) GetByID(id int64) (domain.Config, error)   { return a.repo.GetByID(id) }
func (a configRepoAdapter) Create(c domain.Config) (domain.Config, error) {
	return a.repo.CreateConfig(c)
}
func (a configRepoAdapter) Update(c domain.Config) (domain.Config, error) { return a.repo.Update(c) }
func (a configRepoAdapter) Delete(id int64) (domain.Config, error)        { return a.repo.Delete(id) }

type flagRepoAdapter struct{ repo *handlerMemoryRepo }

func (a flagRepoAdapter) List(s, q string) ([]domain.FeatureFlag, error) {
	return a.repo.ListFlags(s, q)
}
func (a flagRepoAdapter) GetByID(id int64) (domain.FeatureFlag, error) { return a.repo.GetFlag(id) }
func (a flagRepoAdapter) Create(f domain.FeatureFlag) (domain.FeatureFlag, error) {
	return a.repo.CreateFlag(f)
}
func (a flagRepoAdapter) Update(f domain.FeatureFlag) (domain.FeatureFlag, error) {
	return a.repo.UpdateFlag(f)
}
func (a flagRepoAdapter) Delete(id int64) (domain.FeatureFlag, error) { return a.repo.DeleteFlag(id) }

type historyRepoAdapter struct{ repo *handlerMemoryRepo }

func (a historyRepoAdapter) Create(e domain.HistoryEntry) error { return a.repo.CreateHistory(e) }
func (a historyRepoAdapter) List(t string, id int64, limit int) ([]domain.HistoryEntry, error) {
	return a.repo.ListHistory(t, id, limit)
}

func adminRequest(method, target, body string) *http.Request {
	r := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	return r.WithContext(context.WithValue(r.Context(), AdminContextKey, domain.Admin{UserID: 42, Role: domain.AdminRoleAdmin}))
}

func decodeBody(t *testing.T, response *httptest.ResponseRecorder, value any) {
	t.Helper()
	if err := json.Unmarshal(response.Body.Bytes(), value); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, response.Body.Bytes())
	}
}

func setID(r *http.Request, id string) {
	r.SetPathValue("id", id)
}

func TestConfigsHandlerCRUDUsesRealUsecaseAndRecordsHistory(t *testing.T) {
	fixture := newHandlerFixture(t)
	handler := NewConfigsHandler(fixture.configs, nil)

	create := adminRequest(http.MethodPost, "/configs", `{"key":" color ","scope":" common ","valueType":"string","value":"blue","description":"theme"}`)
	createdResponse := httptest.NewRecorder()
	handler.PostConfig(createdResponse, create)
	if createdResponse.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body=%s", createdResponse.Code, createdResponse.Body.Bytes())
	}
	var created configItemResponse
	decodeBody(t, createdResponse, &created)
	if created.ID == 0 || created.Key != "color" || created.Scope != "common" || string(created.Value) != `"blue"` || created.CreatedBy != 42 {
		t.Fatalf("created response = %+v", created)
	}

	listResponse := httptest.NewRecorder()
	handler.Configs(listResponse, httptest.NewRequest(http.MethodGet, "/configs?scope=common&q=color", nil))
	var listed configsResponse
	decodeBody(t, listResponse, &listed)
	if listResponse.Code != http.StatusOK || len(listed.Configs) != 1 || listed.Configs[0].ID != created.ID {
		t.Fatalf("filtered list status=%d response=%+v", listResponse.Code, listed)
	}

	update := adminRequest(http.MethodPut, "/configs/1", `{"valueType":"number","value":7,"description":"updated"}`)
	setID(update, "1")
	updatedResponse := httptest.NewRecorder()
	handler.PutConfig(updatedResponse, update)
	var updated configItemResponse
	decodeBody(t, updatedResponse, &updated)
	if updatedResponse.Code != http.StatusOK || updated.ValueType != domain.ValueTypeNumber || string(updated.Value) != "7" || updated.Key != "color" {
		t.Fatalf("updated status=%d response=%+v", updatedResponse.Code, updated)
	}

	deleteRequest := adminRequest(http.MethodDelete, "/configs/1", "")
	setID(deleteRequest, "1")
	deletedResponse := httptest.NewRecorder()
	handler.DeleteConfig(deletedResponse, deleteRequest)
	if deletedResponse.Code != http.StatusNoContent || len(fixture.repo.configs) != 0 {
		t.Fatalf("delete status=%d configs=%d", deletedResponse.Code, len(fixture.repo.configs))
	}
	if len(fixture.repo.history) != 3 || fixture.repo.history[0].Action != domain.HistoryActionCreate || fixture.repo.history[1].Action != domain.HistoryActionUpdate || fixture.repo.history[2].Action != domain.HistoryActionDelete {
		t.Fatalf("history = %+v", fixture.repo.history)
	}
}

func TestConfigsHandlerMapsValidationAndAccessErrors(t *testing.T) {
	fixture := newHandlerFixture(t)
	handler := NewConfigsHandler(fixture.configs, nil)

	tests := []struct {
		name    string
		request *http.Request
		status  int
	}{
		{"missing admin", httptest.NewRequest(http.MethodPost, "/configs", bytes.NewBufferString(`{}`)), http.StatusForbidden},
		{"invalid JSON", adminRequest(http.MethodPost, "/configs", `{`), http.StatusBadRequest},
		{"missing required field", adminRequest(http.MethodPost, "/configs", `{"key":"x"}`), http.StatusUnprocessableEntity},
		{"invalid value", adminRequest(http.MethodPost, "/configs", `{"key":"x","scope":"s","valueType":"number","value":"\"no\""}`), http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.PostConfig(response, tt.request)
			if response.Code != tt.status {
				t.Fatalf("status=%d body=%s, want %d", response.Code, response.Body.Bytes(), tt.status)
			}
		})
	}

	missing := adminRequest(http.MethodPut, "/configs/99", `{"valueType":"string","value":"x"}`)
	setID(missing, "99")
	response := httptest.NewRecorder()
	handler.PutConfig(response, missing)
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing update status=%d", response.Code)
	}
}

func TestFlagsHandlerCRUDEvaluationAndErrors(t *testing.T) {
	fixture := newHandlerFixture(t)
	handler := NewFlagsHandler(fixture.flags, nil)

	create := adminRequest(http.MethodPost, "/flags", `{"key":"beta","scope":"frontend","enabled":false,"rolloutPercent":0,"whitelist":[7],"blacklist":[8],"description":"new UI"}`)
	createdResponse := httptest.NewRecorder()
	handler.PostFlag(createdResponse, create)
	var created flagItemResponse
	decodeBody(t, createdResponse, &created)
	if createdResponse.Code != http.StatusCreated || !reflect.DeepEqual(created.Whitelist, []int64{7}) || !reflect.DeepEqual(created.Blacklist, []int64{8}) {
		t.Fatalf("created status=%d flag=%+v", createdResponse.Code, created)
	}

	evaluate := httptest.NewRecorder()
	evaluateRequest := httptest.NewRequest(http.MethodGet, "/flags/1/evaluate?userId=7", nil)
	setID(evaluateRequest, "1")
	handler.EvaluateFlag(evaluate, evaluateRequest)
	var evaluated evaluateFlagResponse
	decodeBody(t, evaluate, &evaluated)
	if evaluate.Code != http.StatusOK || !evaluated.Enabled || evaluated.Reason != domain.ReasonWhitelist || evaluated.UserID != 7 {
		t.Fatalf("evaluation status=%d result=%+v", evaluate.Code, evaluated)
	}

	update := adminRequest(http.MethodPut, "/flags/1", `{"enabled":true,"rolloutPercent":100,"whitelist":[],"blacklist":[7]}`)
	setID(update, "1")
	updatedResponse := httptest.NewRecorder()
	handler.PutFlag(updatedResponse, update)
	if updatedResponse.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", updatedResponse.Code, updatedResponse.Body.Bytes())
	}

	blacklisted := httptest.NewRecorder()
	blacklistedRequest := httptest.NewRequest(http.MethodGet, "/flags/1/evaluate?userId=7", nil)
	setID(blacklistedRequest, "1")
	handler.EvaluateFlag(blacklisted, blacklistedRequest)
	decodeBody(t, blacklisted, &evaluated)
	if !(!evaluated.Enabled && evaluated.Reason == domain.ReasonBlacklist) {
		t.Fatalf("blacklist evaluation = %+v", evaluated)
	}

	badEvaluate := httptest.NewRecorder()
	handler.EvaluateFlag(badEvaluate, httptest.NewRequest(http.MethodGet, "/flags/1/evaluate", nil))
	if badEvaluate.Code != http.StatusNotFound {
		t.Fatalf("missing path id status=%d", badEvaluate.Code)
	}
	badUser := httptest.NewRecorder()
	badUserRequest := httptest.NewRequest(http.MethodGet, "/flags/1/evaluate?userId=abc", nil)
	setID(badUserRequest, "1")
	handler.EvaluateFlag(badUser, badUserRequest)
	if badUser.Code != http.StatusBadRequest {
		t.Fatalf("invalid user status=%d", badUser.Code)
	}

	deleteRequest := adminRequest(http.MethodDelete, "/flags/1", "")
	setID(deleteRequest, "1")
	deleted := httptest.NewRecorder()
	handler.DeleteFlag(deleted, deleteRequest)
	if deleted.Code != http.StatusNoContent || len(fixture.repo.flags) != 0 || len(fixture.repo.history) != 3 {
		t.Fatalf("delete status=%d flags=%d history=%d", deleted.Code, len(fixture.repo.flags), len(fixture.repo.history))
	}
}

func TestFlagsHandlerMapsInvalidCreateAndNotFound(t *testing.T) {
	fixture := newHandlerFixture(t)
	handler := NewFlagsHandler(fixture.flags, nil)

	invalid := adminRequest(http.MethodPost, "/flags", `{"key":"flag","scope":"frontend","enabled":true,"rolloutPercent":101}`)
	response := httptest.NewRecorder()
	handler.PostFlag(response, invalid)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid rollout status=%d", response.Code)
	}

	missing := adminRequest(http.MethodDelete, "/flags/9", "")
	setID(missing, "9")
	response = httptest.NewRecorder()
	handler.DeleteFlag(response, missing)
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing delete status=%d", response.Code)
	}
}

func TestRuntimeHandlersExposeCachePrecedenceAndDeviceIdentity(t *testing.T) {
	fixture := newHandlerFixture(t)
	fixture.repo.configs[1] = domain.Config{ID: 1, Key: "color", Scope: "common", ValueType: domain.ValueTypeString, Value: json.RawMessage(`"blue"`)}
	fixture.repo.configs[2] = domain.Config{ID: 2, Key: "color", Scope: "frontend", ValueType: domain.ValueTypeString, Value: json.RawMessage(`"red"`)}
	fixture.repo.flags[3] = domain.FeatureFlag{ID: 3, Key: "beta", Scope: "common", Enabled: true, RolloutPercent: 0, Whitelist: []int64{7}}
	fixture.repo.flags[4] = domain.FeatureFlag{ID: 4, Key: "new", Scope: "frontend", Enabled: true, RolloutPercent: 100}
	fixture.cache.Invalidate()
	handler := NewRuntimeHandler(fixture.runtime, nil, nil)

	frontend := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/runtime/frontend", nil)
	request.Header.Set("X-Device-Id", "7")
	handler.FrontendRuntime(frontend, request)
	var runtimeResponse runtimeFrontendResponse
	decodeBody(t, frontend, &runtimeResponse)
	if frontend.Code != http.StatusOK || string(runtimeResponse.Configs["color"]) != `"red"` || !runtimeResponse.Flags["beta"] || !runtimeResponse.Flags["new"] {
		t.Fatalf("runtime status=%d response=%+v", frontend.Code, runtimeResponse)
	}

	snapshot := httptest.NewRecorder()
	handler.Snapshot(snapshot, httptest.NewRequest(http.MethodGet, "/snapshot", nil))
	var snapshotResponse snapshotResponse
	decodeBody(t, snapshot, &snapshotResponse)
	if snapshot.Code != http.StatusOK || len(snapshotResponse.Configs) != 2 || len(snapshotResponse.Flags) != 2 {
		t.Fatalf("snapshot status=%d response=%+v", snapshot.Code, snapshotResponse)
	}
	for _, flag := range snapshotResponse.Flags {
		if flag.Key == "beta" && !reflect.DeepEqual(flag.Whitelist, []int64{7}) {
			t.Fatalf("snapshot flag=%+v", flag)
		}
	}

	device := httptest.NewRecorder()
	deviceRequest := httptest.NewRequest(http.MethodGet, "/runtime/frontend", nil)
	deviceRequest.Header.Set("X-Device-Id", "not-a-number")
	handler.FrontendRuntime(device, deviceRequest)
	if device.Code != http.StatusOK {
		t.Fatalf("hashed device status=%d", device.Code)
	}
}

func TestHandlerValidationAndConflicts(t *testing.T) {
	fixture := newHandlerFixture(t)
	configs := NewConfigsHandler(fixture.configs, nil)
	flags := NewFlagsHandler(fixture.flags, nil)
	tests := []struct {
		name, body string
		handle     http.HandlerFunc
		status     int
	}{
		{"config create", `{"key":"x","scope":"common","valueType":"boolean","value":false}`, configs.PostConfig, 201},
		{"config duplicate", `{"key":"x","scope":"common","valueType":"boolean","value":true}`, configs.PostConfig, 409},
		{"config null", `{"key":"y","scope":"common","valueType":"boolean","value":null}`, configs.PostConfig, 422},
		{"config type mismatch", `{"key":"y","scope":"common","valueType":"number","value":"7"}`, configs.PostConfig, 422},
		{"config bad key", `{"key":"bad key","scope":"common","valueType":"number","value":7}`, configs.PostConfig, 422},
		{"flag create false and zero", `{"key":"f","scope":"common","enabled":false,"rolloutPercent":0}`, flags.PostFlag, 201},
		{"flag duplicate", `{"key":"f","scope":"common","enabled":true,"rolloutPercent":100}`, flags.PostFlag, 409},
		{"flag missing enabled", `{"key":"g","scope":"common","rolloutPercent":0}`, flags.PostFlag, 422},
		{"flag negative rollout", `{"key":"g","scope":"common","enabled":true,"rolloutPercent":-1}`, flags.PostFlag, 422},
		{"flag malformed JSON", `{`, flags.PostFlag, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			tt.handle(response, adminRequest(http.MethodPost, "/", tt.body))
			if response.Code != tt.status {
				t.Fatalf("status=%d body=%s, want %d", response.Code, response.Body, tt.status)
			}
			if response.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("content type=%q", response.Header().Get("Content-Type"))
			}
			if tt.status >= 400 {
				var body errorResponse
				decodeBody(t, response, &body)
				if body.ErrMessage == "" {
					t.Fatal("empty error message")
				}
			}
		})
	}
	if len(fixture.repo.configs) != 1 || len(fixture.repo.flags) != 1 || len(fixture.repo.history) != 2 {
		t.Fatalf("failed writes changed state: configs=%d flags=%d history=%d", len(fixture.repo.configs), len(fixture.repo.flags), len(fixture.repo.history))
	}
}

func TestHandlerInvalidIDsAndUpdates(t *testing.T) {
	fixture := newHandlerFixture(t)
	configs := NewConfigsHandler(fixture.configs, nil)
	flags := NewFlagsHandler(fixture.flags, nil)
	tests := []struct {
		name, id, body string
		handle         http.HandlerFunc
		status         int
	}{
		{"config bad id", "abc", `{}`, configs.PutConfig, 404},
		{"config zero id", "0", ``, configs.DeleteConfig, 404},
		{"config missing", "99", `{"valueType":"number","value":1}`, configs.PutConfig, 404},
		{"config missing fields", "1", `{}`, configs.PutConfig, 422},
		{"config malformed", "1", `{`, configs.PutConfig, 400},
		{"flag negative id", "-1", ``, flags.DeleteFlag, 404},
		{"flag missing", "99", ``, flags.DeleteFlag, 404},
		{"flag missing fields", "1", `{"enabled":false}`, flags.PutFlag, 422},
		{"flag invalid rollout", "1", `{"enabled":true,"rolloutPercent":101}`, flags.PutFlag, 422},
		{"flag malformed", "1", `{`, flags.PutFlag, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := adminRequest(http.MethodPut, "/", tt.body)
			setID(r, tt.id)
			response := httptest.NewRecorder()
			tt.handle(response, r)
			if response.Code != tt.status {
				t.Fatalf("status=%d body=%s, want %d", response.Code, response.Body, tt.status)
			}
		})
	}
}

func TestRuntimeReflectsCRUDAndIdentity(t *testing.T) {
	fixture := newHandlerFixture(t)
	configs := NewConfigsHandler(fixture.configs, nil)
	flags := NewFlagsHandler(fixture.flags, nil)
	secret := []byte("test-secret")
	runtime := NewRuntimeHandler(fixture.runtime, secret, nil)
	call := func(handler http.HandlerFunc, method, body, id string) {
		t.Helper()
		r := adminRequest(method, "/", body)
		setID(r, id)
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != http.StatusCreated && w.Code != http.StatusOK && w.Code != http.StatusNoContent {
			t.Fatalf("write status=%d body=%s", w.Code, w.Body)
		}
	}
	read := func(device, auth string) runtimeFrontendResponse {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, "/runtime/frontend", nil)
		r.Header.Set("X-Device-Id", device)
		r.Header.Set("Authorization", auth)
		w := httptest.NewRecorder()
		runtime.FrontendRuntime(w, r)
		var result runtimeFrontendResponse
		decodeBody(t, w, &result)
		if w.Code != http.StatusOK {
			t.Fatalf("runtime status=%d", w.Code)
		}
		return result
	}
	call(configs.PostConfig, http.MethodPost, `{"key":"color","scope":"common","valueType":"string","value":"blue"}`, "")
	call(flags.PostFlag, http.MethodPost, `{"key":"beta","scope":"frontend","enabled":false,"rolloutPercent":0,"whitelist":[7]}`, "")
	result := read("7", "")
	if string(result.Configs["color"]) != `"blue"` || !result.Flags["beta"] {
		t.Fatalf("after create: %+v", result)
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessTokenPayload{UserID: 8, RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	if read("7", "Bearer "+token).Flags["beta"] {
		t.Fatal("valid token must take precedence over whitelisted device")
	}
	if !read("7", "Bearer invalid").Flags["beta"] {
		t.Fatal("invalid token must fall back to device")
	}
	call(configs.PutConfig, http.MethodPut, `{"valueType":"number","value":9}`, "1")
	call(flags.PutFlag, http.MethodPut, `{"enabled":true,"rolloutPercent":100,"blacklist":[7]}`, "2")
	result = read("7", "")
	if string(result.Configs["color"]) != "9" || result.Flags["beta"] {
		t.Fatalf("after update: %+v", result)
	}
	call(configs.DeleteConfig, http.MethodDelete, "", "1")
	call(flags.DeleteFlag, http.MethodDelete, "", "2")
	result = read("7", "")
	if len(result.Configs) != 0 || len(result.Flags) != 0 {
		t.Fatalf("after delete: %+v", result)
	}
}

func TestFlagsListAndEvaluate(t *testing.T) {
	fixture := newHandlerFixture(t)
	handler := NewFlagsHandler(fixture.flags, nil)
	for _, body := range []string{
		`{"key":"beta","scope":"common","enabled":true,"rolloutPercent":100,"whitelist":[7],"blacklist":[7]}`,
		`{"key":"beta","scope":"frontend","enabled":false,"rolloutPercent":0}`,
	} {
		w := httptest.NewRecorder()
		handler.PostFlag(w, adminRequest(http.MethodPost, "/flags", body))
		if w.Code != http.StatusCreated {
			t.Fatalf("create status=%d body=%s", w.Code, w.Body)
		}
	}
	list := httptest.NewRecorder()
	handler.Flags(list, httptest.NewRequest(http.MethodGet, "/flags?scope=frontend&q=beta", nil))
	var result flagsResponse
	decodeBody(t, list, &result)
	if list.Code != 200 || len(result.Flags) != 1 || result.Flags[0].ID != 2 || result.Flags[0].Whitelist == nil || result.Flags[0].Blacklist == nil {
		t.Fatalf("list status=%d response=%+v", list.Code, result)
	}
	tests := []struct {
		id, query string
		status    int
		enabled   bool
		reason    string
	}{
		{"1", "userId=7", 200, false, domain.ReasonBlacklist},
		{"2", "userId=7", 200, false, domain.ReasonDisabled},
		{"99", "userId=7", 404, false, ""},
		{"1", "", 400, false, ""},
		{"1", "userId=-1", 400, false, ""},
		{"bad", "userId=7", 404, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.id+"/"+tt.query, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/flags/evaluate?"+tt.query, nil)
			setID(r, tt.id)
			w := httptest.NewRecorder()
			handler.EvaluateFlag(w, r)
			if w.Code != tt.status {
				t.Fatalf("status=%d body=%s", w.Code, w.Body)
			}
			if tt.status == 200 {
				var evaluated evaluateFlagResponse
				decodeBody(t, w, &evaluated)
				if evaluated.Enabled != tt.enabled || evaluated.Reason != tt.reason || evaluated.UserID != 7 || evaluated.Key != "beta" {
					t.Fatalf("evaluation=%+v", evaluated)
				}
			}
		})
	}
}

func TestAdminMiddlewareWithRealUsecase(t *testing.T) {
	fixture := newHandlerFixture(t)
	secret := []byte("secret")
	guard := AdminMiddleware(secret, usecase.NewAdminUsecase(fixture.repo), nil)
	handler := guard(http.HandlerFunc(NewAdminsHandler(usecase.NewAdminUsecase(fixture.repo), nil).Me))
	valid, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessTokenPayload{UserID: 42}).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	wrong, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessTokenPayload{UserID: 42}).SignedString([]byte("wrong"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		auth   string
		status int
	}{{"", 401}, {"Bearer " + wrong, 401}, {"Bearer " + valid, 200}} {
		r := httptest.NewRequest(http.MethodGet, "/me", nil)
		r.Header.Set("Authorization", tt.auth)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tt.status {
			t.Fatalf("auth %q: status=%d body=%s", tt.auth, w.Code, w.Body)
		}
		if tt.status == 200 {
			var me meResponse
			decodeBody(t, w, &me)
			if me.UserID != 42 || me.Role != domain.AdminRoleAdmin {
				t.Fatalf("me=%+v", me)
			}
		}
	}
}

var (
	_ domain.ConfigRepo      = configRepoAdapter{}
	_ domain.FeatureFlagRepo = flagRepoAdapter{}
	_ domain.HistoryRepo     = historyRepoAdapter{}
	_ domain.AdminRepo       = (*handlerMemoryRepo)(nil)
)
