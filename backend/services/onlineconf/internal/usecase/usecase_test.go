package usecase

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"vibe_market/backend/services/onlineconf/internal/domain"
)

type memoryRepos struct {
	configs       map[int64]domain.Config
	flags         map[int64]domain.FeatureFlag
	configListErr error
	flagListErr   error
	configErr     error
	flagErr       error
	history       []domain.HistoryEntry
	historyErr    error
	admin         domain.Admin
	adminErr      error
	nextID        int64
}

func newMemoryRepos() *memoryRepos {
	return &memoryRepos{configs: make(map[int64]domain.Config), flags: make(map[int64]domain.FeatureFlag), nextID: 1}
}

func (r *memoryRepos) ListConfigs(scope, query string) ([]domain.Config, error) {
	if r.configListErr != nil {
		return nil, r.configListErr
	}
	result := make([]domain.Config, 0)
	for _, cfg := range r.configs {
		if (scope == "" || cfg.Scope == scope) && (query == "" || cfg.Key == query) {
			result = append(result, cfg)
		}
	}
	return result, nil
}
func (r *memoryRepos) GetConfig(id int64) (domain.Config, error) {
	cfg, ok := r.configs[id]
	if !ok {
		return domain.Config{}, domain.ErrConfigNotFound
	}
	return cfg, nil
}
func (r *memoryRepos) CreateConfig(cfg domain.Config) (domain.Config, error) {
	if r.configErr != nil {
		return domain.Config{}, r.configErr
	}
	cfg.ID = r.nextID
	r.nextID++
	r.configs[cfg.ID] = cfg
	return cfg, nil
}
func (r *memoryRepos) UpdateConfig(cfg domain.Config) (domain.Config, error) {
	if r.configErr != nil {
		return domain.Config{}, r.configErr
	}
	old, ok := r.configs[cfg.ID]
	if !ok {
		return domain.Config{}, domain.ErrConfigNotFound
	}
	cfg.Key, cfg.Scope, cfg.CreatedBy = old.Key, old.Scope, old.CreatedBy
	r.configs[cfg.ID] = cfg
	return cfg, nil
}
func (r *memoryRepos) DeleteConfig(id int64) (domain.Config, error) {
	if r.configErr != nil {
		return domain.Config{}, r.configErr
	}
	cfg, ok := r.configs[id]
	if !ok {
		return domain.Config{}, domain.ErrConfigNotFound
	}
	delete(r.configs, id)
	return cfg, nil
}

func (r *memoryRepos) ListFlags(scope, query string) ([]domain.FeatureFlag, error) {
	if r.flagListErr != nil {
		return nil, r.flagListErr
	}
	result := make([]domain.FeatureFlag, 0)
	for _, flag := range r.flags {
		if (scope == "" || flag.Scope == scope) && (query == "" || flag.Key == query) {
			result = append(result, flag)
		}
	}
	return result, nil
}
func (r *memoryRepos) GetFlag(id int64) (domain.FeatureFlag, error) {
	flag, ok := r.flags[id]
	if !ok {
		return domain.FeatureFlag{}, domain.ErrFeatureFlagNotFound
	}
	return flag, nil
}
func (r *memoryRepos) CreateFlag(flag domain.FeatureFlag) (domain.FeatureFlag, error) {
	if r.flagErr != nil {
		return domain.FeatureFlag{}, r.flagErr
	}
	flag.ID = r.nextID
	r.nextID++
	r.flags[flag.ID] = flag
	return flag, nil
}
func (r *memoryRepos) UpdateFlag(flag domain.FeatureFlag) (domain.FeatureFlag, error) {
	if r.flagErr != nil {
		return domain.FeatureFlag{}, r.flagErr
	}
	old, ok := r.flags[flag.ID]
	if !ok {
		return domain.FeatureFlag{}, domain.ErrFeatureFlagNotFound
	}
	flag.Key, flag.Scope, flag.CreatedBy = old.Key, old.Scope, old.CreatedBy
	r.flags[flag.ID] = flag
	return flag, nil
}
func (r *memoryRepos) DeleteFlag(id int64) (domain.FeatureFlag, error) {
	if r.flagErr != nil {
		return domain.FeatureFlag{}, r.flagErr
	}
	flag, ok := r.flags[id]
	if !ok {
		return domain.FeatureFlag{}, domain.ErrFeatureFlagNotFound
	}
	delete(r.flags, id)
	return flag, nil
}

func (r *memoryRepos) CreateHistory(entry domain.HistoryEntry) error {
	if r.historyErr != nil {
		return r.historyErr
	}
	r.history = append(r.history, entry)
	return nil
}
func (r *memoryRepos) ListHistory(entityType string, entityID int64, limit int) ([]domain.HistoryEntry, error) {
	if r.historyErr != nil {
		return nil, r.historyErr
	}
	return r.history, nil
}
func (r *memoryRepos) GetAdmin(userID int64) (domain.Admin, error) {
	if r.adminErr != nil {
		return domain.Admin{}, r.adminErr
	}
	return r.admin, nil
}

var _ domain.ConfigRepo = configRepoAdapter{}

type configRepoAdapter struct{ r *memoryRepos }

func (a configRepoAdapter) List(s, q string) ([]domain.Config, error)     { return a.r.ListConfigs(s, q) }
func (a configRepoAdapter) GetByID(id int64) (domain.Config, error)       { return a.r.GetConfig(id) }
func (a configRepoAdapter) Create(c domain.Config) (domain.Config, error) { return a.r.CreateConfig(c) }
func (a configRepoAdapter) Update(c domain.Config) (domain.Config, error) { return a.r.UpdateConfig(c) }
func (a configRepoAdapter) Delete(id int64) (domain.Config, error)        { return a.r.DeleteConfig(id) }

var _ domain.FeatureFlagRepo = flagRepoAdapter{}

type flagRepoAdapter struct{ r *memoryRepos }

func (a flagRepoAdapter) List(s, q string) ([]domain.FeatureFlag, error) { return a.r.ListFlags(s, q) }
func (a flagRepoAdapter) GetByID(id int64) (domain.FeatureFlag, error)   { return a.r.GetFlag(id) }
func (a flagRepoAdapter) Create(f domain.FeatureFlag) (domain.FeatureFlag, error) {
	return a.r.CreateFlag(f)
}
func (a flagRepoAdapter) Update(f domain.FeatureFlag) (domain.FeatureFlag, error) {
	return a.r.UpdateFlag(f)
}
func (a flagRepoAdapter) Delete(id int64) (domain.FeatureFlag, error) { return a.r.DeleteFlag(id) }

var _ domain.HistoryRepo = historyRepoAdapter{}

type historyRepoAdapter struct{ r *memoryRepos }

func (a historyRepoAdapter) Create(e domain.HistoryEntry) error { return a.r.CreateHistory(e) }
func (a historyRepoAdapter) List(t string, id int64, l int) ([]domain.HistoryEntry, error) {
	return a.r.ListHistory(t, id, l)
}

var _ domain.AdminRepo = adminRepoAdapter{}

type adminRepoAdapter struct{ r *memoryRepos }

func (a adminRepoAdapter) GetByUserID(id int64) (domain.Admin, error) { return a.r.GetAdmin(id) }

func TestConfigUsecaseCRUDRecordsHistoryAndTrimsInput(t *testing.T) {
	r := newMemoryRepos()
	cache := NewRuntimeCache(configRepoAdapter{r}, flagRepoAdapter{r}, nil)
	u := NewConfigUsecase(configRepoAdapter{r}, historyRepoAdapter{r}, cache)
	created, err := u.Create(domain.CreateConfigInDTO{Key: " key ", Scope: " frontend ", ValueType: domain.ValueTypeString, Value: json.RawMessage(` "value" `), Description: "desc", AdminUserID: 10})
	if err != nil {
		t.Fatal(err)
	}
	if created.Key != "key" || created.Scope != "frontend" || string(created.Value) != `"value"` || len(r.history) != 1 {
		t.Fatalf("created=%+v history=%d", created, len(r.history))
	}
	var snapshot map[string]any
	if err := json.Unmarshal(r.history[0].NewValue, &snapshot); err != nil || snapshot["key"] != "key" {
		t.Fatalf("history snapshot: %s", r.history[0].NewValue)
	}
	updated, err := u.Update(domain.UpdateConfigInDTO{ID: created.ID, ValueType: domain.ValueTypeNumber, Value: json.RawMessage(" 7 "), AdminUserID: 11})
	if err != nil || string(updated.Value) != "7" || len(r.history) != 2 {
		t.Fatalf("updated=%+v err=%v history=%d", updated, err, len(r.history))
	}
	if err := u.Delete(created.ID, 12); err != nil || len(r.history) != 3 {
		t.Fatalf("delete err=%v history=%d", err, len(r.history))
	}
}

func TestConfigUsecaseRejectsInvalidValuesAndPropagatesHistoryErrors(t *testing.T) {
	r := newMemoryRepos()
	u := NewConfigUsecase(configRepoAdapter{r}, historyRepoAdapter{r}, nil)
	for _, dto := range []domain.CreateConfigInDTO{{Key: "Bad", Scope: "x", ValueType: domain.ValueTypeString, Value: json.RawMessage(`"x"`)}, {Key: "x", Scope: "s", ValueType: domain.ValueTypeArray, Value: json.RawMessage(`{}`)}, {Key: "x", Scope: "s", ValueType: domain.ValueTypeJSON, Value: json.RawMessage(`[]`)}} {
		if _, err := u.Create(dto); !errors.Is(err, domain.ErrKeyInvalid) && !errors.Is(err, domain.ErrConfigValueType) {
			t.Fatalf("Create error = %v", err)
		}
	}
	if _, err := u.Update(domain.UpdateConfigInDTO{ID: 0, ValueType: domain.ValueTypeString, Value: json.RawMessage(`"x"`)}); !errors.Is(err, domain.ErrConfigInvalid) {
		t.Fatalf("Update error = %v", err)
	}
	r.historyErr = errors.New("history unavailable")
	if _, err := u.Create(domain.CreateConfigInDTO{Key: "x", Scope: "s", ValueType: domain.ValueTypeString, Value: json.RawMessage(`"x"`)}); !errors.Is(err, r.historyErr) {
		t.Fatalf("history error = %v", err)
	}
}

func TestFeatureFlagUsecaseNormalizesListsAndEvaluates(t *testing.T) {
	r := newMemoryRepos()
	u := NewFeatureFlagUsecase(flagRepoAdapter{r}, historyRepoAdapter{r}, nil)
	flag, err := u.Create(domain.CreateFeatureFlagInDTO{Key: " flag ", Scope: " common ", Enabled: true, RolloutPercent: 100, Whitelist: nil, Blacklist: []int64{8}, AdminUserID: 4})
	if err != nil {
		t.Fatal(err)
	}
	if flag.Key != "flag" || !reflect.DeepEqual(flag.Whitelist, []int64{}) {
		t.Fatalf("flag=%+v", flag)
	}
	result, err := u.Evaluate(flag.ID, 8)
	if err != nil || result.Enabled || result.Reason != domain.ReasonBlacklist {
		t.Fatalf("evaluation=%+v err=%v", result, err)
	}
	if _, err := u.Create(domain.CreateFeatureFlagInDTO{Key: "x", Scope: "s", RolloutPercent: 101}); !errors.Is(err, domain.ErrFeatureFlagRolloutInvalid) {
		t.Fatalf("invalid rollout error=%v", err)
	}
	if _, err := u.Update(domain.UpdateFeatureFlagInDTO{ID: 0}); !errors.Is(err, domain.ErrFeatureFlagInvalid) {
		t.Fatalf("invalid update error=%v", err)
	}
	if err := u.Delete(0, 1); !errors.Is(err, domain.ErrFeatureFlagNotFound) {
		t.Fatalf("invalid delete error=%v", err)
	}
	updated, err := u.Update(domain.UpdateFeatureFlagInDTO{ID: flag.ID, Whitelist: []int64{8}, AdminUserID: 5})
	if err != nil || updated.Key != "flag" || updated.Enabled || !reflect.DeepEqual(updated.Blacklist, []int64{}) {
		t.Fatalf("updated=%+v err=%v", updated, err)
	}
	result, err = u.Evaluate(flag.ID, 8)
	if err != nil || !result.Enabled || result.Reason != domain.ReasonWhitelist {
		t.Fatalf("evaluation after update=%+v err=%v", result, err)
	}
	if err := u.Delete(flag.ID, 6); err != nil {
		t.Fatal(err)
	}
	if len(r.history) != 3 || r.history[1].Action != domain.HistoryActionUpdate || r.history[2].Action != domain.HistoryActionDelete || r.history[2].NewValue != nil {
		t.Fatalf("history=%+v", r.history)
	}
	if _, err := u.Evaluate(flag.ID, 8); !errors.Is(err, domain.ErrFeatureFlagNotFound) {
		t.Fatalf("evaluate deleted flag: %v", err)
	}
}

func TestValidateConfigValue(t *testing.T) {
	tests := []struct {
		valueType, raw string
		valid          bool
	}{
		{domain.ValueTypeString, `"x"`, true}, {domain.ValueTypeString, `1`, false},
		{domain.ValueTypeNumber, `-1.5`, true}, {domain.ValueTypeNumber, `"1"`, false},
		{domain.ValueTypeBoolean, `true`, true}, {domain.ValueTypeBoolean, `0`, false},
		{domain.ValueTypeArray, `[1, "x"]`, true}, {domain.ValueTypeArray, `{}`, false},
		{domain.ValueTypeJSON, `{"x":1}`, true}, {domain.ValueTypeJSON, `[]`, false},
		{domain.ValueTypeJSON, `null`, false}, {domain.ValueTypeJSON, `{`, false},
		{domain.ValueTypeString, ` `, false}, {"unknown", `true`, false},
	}
	for _, tt := range tests {
		t.Run(tt.valueType+"/"+tt.raw, func(t *testing.T) {
			err := validateConfigValue(tt.valueType, json.RawMessage(tt.raw))
			if tt.valid && err != nil || !tt.valid && !errors.Is(err, domain.ErrConfigValueType) {
				t.Fatalf("validateConfigValue(%q, %q) = %v", tt.valueType, tt.raw, err)
			}
		})
	}
}

func TestCacheRefreshFailurePreservesSnapshot(t *testing.T) {
	r := newMemoryRepos()
	r.configs[1] = domain.Config{ID: 1, Key: "old"}
	r.flags[2] = domain.FeatureFlag{ID: 2, Key: "old"}
	cache := NewRuntimeCache(configRepoAdapter{r}, flagRepoAdapter{r}, nil)
	if err := cache.Refresh(); err != nil {
		t.Fatal(err)
	}
	r.configs[1] = domain.Config{ID: 1, Key: "new"}
	failure := errors.New("unavailable")
	for _, failFlags := range []bool{false, true} {
		if failFlags {
			r.configListErr = nil
			r.flagListErr = failure
		} else {
			r.configListErr = failure
		}
		if err := cache.Refresh(); !errors.Is(err, failure) {
			t.Fatalf("refresh error=%v", err)
		}
		configs, flags := cache.Snapshot()
		if len(configs) != 1 || configs[0].Key != "old" || len(flags) != 1 || flags[0].Key != "old" {
			t.Fatalf("snapshot after failed refresh: %+v %+v", configs, flags)
		}
	}
	r.flagListErr = nil
	NewRuntimeUsecase(cache).Invalidate()
	configs, _ := cache.Snapshot()
	if configs[0].Key != "new" {
		t.Fatalf("invalidation did not refresh: %+v", configs)
	}
}

func TestRuntimeCacheAndRuntimeUsecase(t *testing.T) {
	r := newMemoryRepos()
	r.configs[1] = domain.Config{ID: 1, Key: "color", Scope: "common", Value: json.RawMessage(`"blue"`), ValueType: domain.ValueTypeString}
	r.configs[2] = domain.Config{ID: 2, Key: "color", Scope: "frontend", Value: json.RawMessage(`"red"`), ValueType: domain.ValueTypeString}
	r.flags[3] = domain.FeatureFlag{ID: 3, Key: "beta", Scope: "common", Enabled: true, RolloutPercent: 100}
	cache := NewRuntimeCache(configRepoAdapter{r}, flagRepoAdapter{r}, nil)
	if err := cache.Refresh(); err != nil {
		t.Fatal(err)
	}
	configs, flags := cache.Snapshot()
	configs[0].Key = "changed"
	flags[0].Key = "changed"
	if string(cacheSnapshotValue(t, cache, "color")) != `"blue"` {
		t.Fatal("snapshot modified cached config")
	}
	runtime := NewRuntimeUsecase(cache)
	frontend := runtime.FrontendRuntime(1)
	if string(frontend.Configs["color"]) != `"red"` || !frontend.Flags["beta"] {
		t.Fatalf("runtime=%+v", frontend)
	}
	snapshot := runtime.Snapshot()
	if len(snapshot.Configs) != 2 || len(snapshot.Flags) != 1 {
		t.Fatalf("snapshot=%+v", snapshot)
	}
	if err := cache.Refresh(); err != nil {
		t.Fatal(err)
	}
}

func cacheSnapshotValue(t *testing.T, cache *RuntimeCache, key string) json.RawMessage {
	t.Helper()
	configs, _ := cache.Snapshot()
	for _, cfg := range configs {
		if cfg.Key == key && cfg.Scope == "common" {
			return cfg.Value
		}
	}
	return nil
}

func TestHistoryAndAdminUsecasesValidateInputs(t *testing.T) {
	r := newMemoryRepos()
	history := NewHistoryUsecase(historyRepoAdapter{r})
	for _, dto := range []domain.ListHistoryInDTO{{EntityType: "unknown"}, {EntityID: -1}, {Limit: -1}, {Limit: 501}} {
		if _, err := history.List(dto); !errors.Is(err, domain.ErrHistoryEntityTypeInvalid) && !errors.Is(err, domain.ErrHistoryLimitInvalid) {
			t.Fatalf("history error=%v", err)
		}
	}
	if _, err := history.List(domain.ListHistoryInDTO{EntityType: " config ", Limit: 0}); err != nil {
		t.Fatal(err)
	}
	admin := NewAdminUsecase(adminRepoAdapter{r})
	if _, err := admin.GetByUserID(0); !errors.Is(err, domain.ErrAdminForbidden) {
		t.Fatalf("admin error=%v", err)
	}
	r.admin = domain.Admin{UserID: 7, Role: domain.AdminRoleAdmin}
	got, err := admin.GetByUserID(7)
	if err != nil || got.UserID != 7 {
		t.Fatalf("admin=%+v err=%v", got, err)
	}
}
