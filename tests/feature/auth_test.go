package feature_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mikrotik"
	"app/models"
	"app/services"
	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/users").AssertRedirect("/login")
}

func TestAdminCanLogIn(t *testing.T) {
	client := tests.New(t)

	password, err := hash.Make(client.Context(), "password")
	if err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "admin@example.com"
		u.Password = password
		u.Role = "admin"
	})

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)

	client.Get("/dashboard").AssertOK()
}

func TestDashboardShowsProfileCounts(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = "admin"
	})

	profiles := []models.Profile{
		models.ProfileSiswa,
		models.ProfileSiswa,
		models.ProfileGuru,
		models.ProfileAdmin,
	}
	for i, profile := range profiles {
		user := models.HotspotUser{
			Name:         fmt.Sprintf("hotspot-%d", i),
			PasswordHash: "hash",
			Profile:      profile,
		}
		if err := model.Create(client.Context(), &user); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&admin).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("counts.siswa", 2).
		AssertProp("counts.guru", 1).
		AssertProp("counts.admin", 1)
}

func TestAdminCanCreateHotspotUser(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = "admin"
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodPut && r.URL.Path == "/rest/ip/hotspot/user":
			fmt.Fprint(w, `{".id":"*1","name":"siswa-001","password":"secret","profile":"siswa","disabled":"false"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/ip/hotspot/user":
			fmt.Fprint(w, `[{".id":"*1","name":"siswa-001","password":"secret","profile":"siswa","disabled":"false"}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/ip/hotspot/active":
			fmt.Fprint(w, `[{".id":"*A1","user":"siswa-001","address":"192.168.88.10","mac-address":"AA:BB:CC:DD:EE:FF","uptime":"1h2m3s"}]`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	services.From(client.Context()).MikroTik = mikrotik.NewClient(server.URL, "user", "pass")

	client.ActingAs(&admin).PostJSON("/users", map[string]any{
		"name":     "siswa-001",
		"password": "secret",
		"profile":  "siswa",
		"disabled": false,
	}).AssertRedirect("/users")

	client.ActingAs(&admin).Get("/users").AssertOK().
		AssertProp("users.0.active", true).
		AssertProp("users.0.uptime", "1h2m3s").
		AssertProp("users.0.address", "192.168.88.10").
		AssertProp("users.0.mac_address", "AA:BB:CC:DD:EE:FF")

	user, err := model.Query[models.HotspotUser]().WhereEq("name", "siswa-001").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.MikrotikID == nil || *user.MikrotikID != "*1" {
		t.Fatalf("unexpected mikrotik id: %v", user.MikrotikID)
	}
	if !hash.Check("secret", user.PasswordHash) {
		t.Fatal("password was not hashed")
	}
}

func TestIndexStoresMikrotikOnlyUsers(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = "admin"
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{".id":"*7","name":"siswa-baru","password":"secret","profile":"Guru","disabled":"true"}]`)
	}))
	t.Cleanup(server.Close)

	services.From(client.Context()).MikroTik = mikrotik.NewClient(server.URL, "user", "pass")

	client.ActingAs(&admin).Get("/users").AssertOK().AssertInertia("Users/Index").
		AssertProp("users.0.name", "siswa-baru").
		AssertProp("users.0.active", false).
		AssertProp("users.0.uptime", "")

	user, err := model.Query[models.HotspotUser]().WhereEq("name", "siswa-baru").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.MikrotikID == nil || *user.MikrotikID != "*7" {
		t.Fatalf("unexpected mikrotik id: %v", user.MikrotikID)
	}
	if user.Profile != models.ProfileGuru {
		t.Fatalf("unexpected profile: %q", user.Profile)
	}
	if !user.Disabled {
		t.Fatal("expected the user to be disabled")
	}
	if !hash.Check("secret", user.PasswordHash) {
		t.Fatal("expected the MikroTik password to be hashed")
	}
}

func TestIndexDoesNotStoreMikrotikUsersWithUnknownProfile(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = "admin"
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/rest/ip/hotspot/user":
			fmt.Fprint(w, `[{".id":"*9","name":"user-default","password":"secret","profile":"default","disabled":"false"}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/ip/hotspot/active":
			fmt.Fprint(w, `[]`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	services.From(client.Context()).MikroTik = mikrotik.NewClient(server.URL, "user", "pass")

	client.ActingAs(&admin).Get("/users").AssertOK().AssertInertia("Users/Index")

	exists, err := model.Query[models.HotspotUser]().WhereEq("name", "user-default").Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("expected users with unsupported profiles to be skipped")
	}
}

func TestHotspotUserCreationRollsBackWhenMikroTikFails(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = "admin"
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":400,"message":"profile not found"}`)
	}))
	t.Cleanup(server.Close)

	services.From(client.Context()).MikroTik = mikrotik.NewClient(server.URL, "user", "pass")

	client.ActingAs(&admin).PostJSON("/users", map[string]any{
		"name":     "siswa-gagal",
		"password": "secret",
		"profile":  "siswa",
		"disabled": false,
	}).AssertStatus(http.StatusUnprocessableEntity).
		AssertInvalid("mikrotik")

	exists, err := model.Query[models.HotspotUser]().WhereEq("name", "siswa-gagal").Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("expected the local user to be rolled back")
	}
}
