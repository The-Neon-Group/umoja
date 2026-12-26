package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"theneon.group/umoja/crdt"
	"theneon.group/umoja/crdtsync"
	"theneon.group/umoja/internal/auth"
	"theneon.group/umoja/storage"
	"theneon.group/umoja/web/dto"
)

func init() {
	gin.SetMode(gin.TestMode)
}

type testEnv struct {
	router        *gin.Engine
	store         *crdtsync.Store
	authStore     *auth.Store
	service       *auth.Service
	adminToken    string
	residentToken string
	otherToken    string // second resident, for ownership tests
	residentID    string
	otherID       string
	adminEmail    string
	adminPassword string
	residentEmail string
	residentPass  string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()

	dir := t.TempDir()

	local, err := storage.NewLocalStore(filepath.Join(dir, "central.db"))
	if err != nil {
		t.Fatalf("local store: %v", err)
	}
	t.Cleanup(func() { _ = local.Close() })
	store := crdtsync.New(local)

	authStore, err := auth.NewSQLiteStore(filepath.Join(dir, "auth.db"))
	if err != nil {
		t.Fatalf("auth store: %v", err)
	}
	t.Cleanup(func() { _ = authStore.Close() })

	tokens, err := auth.NewTokenManager(
		"0123456789abcdef0123456789abcdef-test-secret",
		15*time.Minute,
		time.Hour,
	)
	if err != nil {
		t.Fatalf("token manager: %v", err)
	}

	service := auth.NewService(authStore, tokens)

	ctx := context.Background()

	admin, err := authStore.CreateAccount(
		ctx, "admin@example.com", "admin-password-123", auth.RoleAdmin, "",
	)
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}

	residentID := "resident-1"
	resident, err := authStore.CreateAccount(
		ctx, "resident@example.com", "resident-password-123", auth.RoleResident, residentID,
	)
	if err != nil {
		t.Fatalf("create resident: %v", err)
	}

	otherID := "resident-2"
	other, err := authStore.CreateAccount(
		ctx, "other@example.com", "other-password-123", auth.RoleResident, otherID,
	)
	if err != nil {
		t.Fatalf("create other resident: %v", err)
	}

	issue := func(account auth.Account) string {
		pair, err := tokens.Issue(account)
		if err != nil {
			t.Fatalf("issue token: %v", err)
		}
		return pair.AccessToken
	}

	return &testEnv{
		router:        newRouter(store, service),
		store:         store,
		authStore:     authStore,
		service:       service,
		adminToken:    issue(admin),
		residentToken: issue(resident),
		otherToken:    issue(other),
		residentID:    residentID,
		otherID:       otherID,
		adminEmail:    admin.Email,
		adminPassword: "admin-password-123",
		residentEmail: resident.Email,
		residentPass:  "resident-password-123",
	}
}

func doRequest(
	t *testing.T,
	router *gin.Engine,
	method, path, token string,
	body []byte,
	contentType string,
) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}

	request := httptest.NewRequest(method, path, reader)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func doJSON(
	t *testing.T,
	router *gin.Engine,
	method, path string,
	body any,
) *httptest.ResponseRecorder {
	t.Helper()

	var raw []byte
	if body != nil {
		var err error
		raw, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
	}
	return doRequest(t, router, method, path, "", raw, "application/json")
}

func TestCRDTSyncResident(t *testing.T) {
	gin.SetMode(gin.TestMode)

	central, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "central.db"))
	if err != nil {
		t.Fatal(err)
	}
	store := crdtsync.New(central)
	defer central.Close()

	env := newTestEnv(t)
	router := env.router

	// Seed the central DB with a document where registeredVoter=true.
	seedDoc, err := crdt.NewResidentDoc("01", "Ricki Lake", "old address", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Merge(context.Background(), "01", seedDoc.Bytes()); err != nil {
		t.Fatal(err)
	}

	// The shard loads the current doc, changes only address, and pushes
	stored, err := store.Get(context.Background(), "01")
	if err != nil {
		t.Fatal(err)
	}

	// The shard pushes a document where only address changed.
	localDoc, err := crdt.LoadResidentDoc(stored.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := localDoc.Set("address", "new address"); err != nil {
		t.Fatal(err)
	}

	rec := doRequest(t, router, http.MethodPost, "/sync/resident/01", env.residentToken, localDoc.Bytes(), "application/octet-stream")

	if rec.Code != http.StatusOK {
		t.Fatalf("push status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Read back the merged doc from central.
	stored, err = store.Get(context.Background(), "01")
	if err != nil {
		t.Fatal(err)
	}
	merged, err := crdt.LoadResidentDoc(stored.Payload)
	if err != nil {
		t.Fatal(err)
	}

	addr, _ := merged.Get("address")
	voter, _ := merged.Get("registeredVoter")
	if addr != "new address" {
		t.Errorf("address = %v, want new address", addr)
	}
	if voter != true {
		t.Errorf("registeredVoter = %v, want true", voter)
	}
}

func TestCRDTMergeEmptyDB(t *testing.T) {
	gin.SetMode(gin.TestMode)

	central, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "central.db"))
	if err != nil {
		t.Fatal(err)
	}
	store := crdtsync.New(central)
	defer central.Close()

	env := newTestEnv(t)
	router := env.router

	// the shard pushes a document where the table is empty
	doc, _ := crdt.NewResidentDoc("99", "Fresh Resident", "123 Main Street", false)

	req := httptest.NewRequest(http.MethodPost, "/sync/resident/99",
		bytes.NewReader(doc.Bytes()))
	req.Header.Set("Content-Type", "application/octet-stream")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("push status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Read back the merged doc from central.
	stored, err := store.Get(context.Background(), "99")
	if err != nil {
		t.Fatal(err)
	}
	merged, err := crdt.LoadResidentDoc(stored.Payload)
	if err != nil {
		t.Fatal(err)
	}

	addr, _ := merged.Get("address")
	voter, _ := merged.Get("registeredVoter")
	if addr != "123 Main Street" {
		t.Errorf("address = %v, want new address", addr)
	}
	if voter != false {
		t.Errorf("registeredVoter = %v, want false", voter)
	}
}

func TestCRDTConcurrentFieldMerge(t *testing.T) {
	gin.SetMode(gin.TestMode)
	central, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "c.db"))
	if err != nil {
		t.Fatal(err)
	}
	store := crdtsync.New(central)

	// Seed the central DB
	base, err := crdt.NewResidentDoc("01", "Ricki Lake", "old address", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Merge(context.Background(), "01", base.Bytes()); err != nil {
		t.Fatal(err)
	}

	// Two independent forks of the same base - each gets a new actor ID
	shardA, err := base.Fork()
	if err != nil {
		t.Fatal(err)
	}

	shardB, err := base.Fork()
	if err != nil {
		t.Fatal(err)
	}

	// Concurrent edits to different fields
	if err := shardA.Set("address", "new address"); err != nil {
		t.Fatal(err)
	} // A changes address
	if err := shardB.Set("registeredVoter", false); err != nil {
		t.Fatal(err)
	} // B changes voter

	// Merge both back into central.
	if _, err := store.Merge(context.Background(), "01", shardA.Bytes()); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Merge(context.Background(), "01", shardB.Bytes()); err != nil {
		t.Fatal(err)
	}

	// Both changes must survive - they touched different keys
	rec, err := store.Get(context.Background(), "01")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := crdt.LoadResidentDoc(rec.Payload)
	if err != nil {
		t.Fatal(err)
	}

	addr, _ := doc.Get("address")
	voter, _ := doc.Get("registeredVoter")
	if addr != "new address" {
		t.Errorf("address = %v, want new address", addr)
	}
	if voter != false {
		t.Errorf("registeredVoter = %v, want false", voter)
	}
}

func TestListResidents(t *testing.T) {
	gin.SetMode(gin.TestMode)

	central, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "central.db"))
	if err != nil {
		t.Fatal(err)
	}
	store := crdtsync.New(central)
	defer central.Close()

	env := newTestEnv(t)
	router := env.router

	// Seed two docs in non-sorted order to prove ORDER BY works.
	for _, args := range [][4]any{
		{"02", "Marge Simpson", "5375 Carolwood Dr", false},
		{"01", "Ricki Lake", "44 Autumn Park", true},
	} {
		doc, err := crdt.NewResidentDoc(
			args[0].(string), args[1].(string), args[2].(string), args[3].(bool))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Merge(context.Background(), args[0].(string), doc.Bytes()); err != nil {
			t.Fatal(err)
		}
	}

	rec := doRequest(t, router, http.MethodGet, "/resident", env.residentToken, nil, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var got []dto.Resident
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v (body = %s)", err, rec.Body.String())
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].ID != "01" || got[1].ID != "02" {
		t.Errorf("order = %s,%s; want 01,02", got[0].ID, got[1].ID)
	}

	// The empty-table case belongs here too — or its own test.
}
