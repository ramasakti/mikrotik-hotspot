package hotspotusers

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mikrotik"
	"app/models"
	"app/services"
)

type IndexFilters struct {
	Search  string `json:"search"`
	Profile string `json:"profile"`
}

type SyncedHotspotUser struct {
	ID         int64          `json:"id"`
	MikrotikID *string        `json:"mikrotik_id"`
	Name       string         `json:"name"`
	Profile    models.Profile `json:"profile"`
	Disabled   bool           `json:"disabled"`
	Active     bool           `json:"active"`
	Uptime     string         `json:"uptime"`
	Address    string         `json:"address"`
	MacAddress string         `json:"mac_address"`
	Source     string         `json:"source"`
	Suggestion string         `json:"suggestion"`
}

type StoreHotspotUser struct {
	Name     string         `json:"name"`
	Password string         `json:"password"`
	Profile  models.Profile `json:"profile"`
	Disabled bool           `json:"disabled"`
}

func (f *StoreHotspotUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), model.Unique[models.HotspotUser]()),
		rule.Field(&f.Password, rule.Required, hash.Password),
		rule.Field(&f.Profile, rule.Required, rule.In(models.ProfileSiswa, models.ProfileGuru, models.ProfileAdmin)),
	)
}

type UpdateHotspotUser struct {
	Name     string         `json:"name"`
	Password string         `json:"password"`
	Profile  models.Profile `json:"profile"`
	Disabled bool           `json:"disabled"`
}

func (f *UpdateHotspotUser) Rules(r *web.Request) (validation.Rules, error) {
	id, err := r.PathInt("id")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), model.Unique[models.HotspotUser]().Ignore(id)),
		rule.Field(&f.Password, rule.When(f.Password != "", hash.Password)),
		rule.Field(&f.Profile, rule.Required, rule.In(models.ProfileSiswa, models.ProfileGuru, models.ProfileAdmin)),
	), nil
}

func Index(r *web.Request) *web.Response {
	var filters IndexFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	databaseUsers, err := model.Query[models.HotspotUser]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	remoteUsers, err := services.From(r).MikroTik.ListUsers(r)
	if err != nil {
		users := make([]SyncedHotspotUser, 0, len(databaseUsers))
		for _, local := range databaseUsers {
			users = append(users, SyncedHotspotUser{ID: local.ID, MikrotikID: local.MikrotikID, Name: local.Name, Profile: local.Profile, Disabled: local.Disabled, Source: "database", Suggestion: "MikroTik tidak dapat diakses; periksa sinkronisasi"})
		}
		return inertia.Render("Users/Index", inertia.Props{"users": users, "filters": filters, "mikrotik_error": true})
	}

	activeByUser := make(map[string]mikrotik.ActiveUser)
	if activeUsers, activeErr := services.From(r).MikroTik.ActiveUsers(r); activeErr == nil {
		for _, active := range activeUsers {
			activeByUser[strings.ToLower(active.User)] = active
		}
	}

	byName := make(map[string]models.HotspotUser, len(databaseUsers))
	for _, user := range databaseUsers {
		byName[strings.ToLower(user.Name)] = user
	}

	users := make([]SyncedHotspotUser, 0, len(databaseUsers)+len(remoteUsers))
	seen := make(map[string]bool)
	for _, remote := range remoteUsers {
		name := strings.ToLower(remote.Name)
		seen[name] = true
		if local, ok := byName[name]; ok {
			users = append(users, SyncedHotspotUser{ID: local.ID, MikrotikID: &remote.ID, Name: local.Name, Profile: local.Profile, Disabled: local.Disabled, Source: "both"})
			continue
		}

		profile := models.Profile(strings.ToLower(strings.TrimSpace(remote.Profile)))
		disabled, _ := strconv.ParseBool(remote.Disabled)
		if !profile.Valid() {
			users = append(users, SyncedHotspotUser{MikrotikID: &remote.ID, Name: remote.Name, Profile: profile, Disabled: disabled, Source: "mikrotik", Suggestion: fmt.Sprintf("Belum disimpan: profil MikroTik %q tidak dikenali. Ubah profil di MikroTik menjadi siswa, guru, atau admin.", remote.Profile)})
			continue
		}

		passwordHash, hashErr := hash.Make(r, remote.Password)
		if hashErr != nil {
			return web.Fail(hashErr)
		}
		local := models.HotspotUser{MikrotikID: &remote.ID, Name: remote.Name, PasswordHash: passwordHash, Profile: profile, Disabled: disabled}
		if err := model.Create(r, &local); err != nil {
			return web.Fail(err)
		}
		byName[name] = local
		users = append(users, SyncedHotspotUser{ID: local.ID, MikrotikID: &remote.ID, Name: remote.Name, Profile: profile, Disabled: disabled, Source: "mikrotik", Suggestion: "Ditambahkan ke database"})
	}

	for _, local := range databaseUsers {
		if seen[strings.ToLower(local.Name)] {
			continue
		}
		users = append(users, SyncedHotspotUser{ID: local.ID, MikrotikID: local.MikrotikID, Name: local.Name, Profile: local.Profile, Disabled: local.Disabled, Source: "database", Suggestion: "Tambahkan ke MikroTik atau hapus dari database"})
	}

	for i := range users {
		if active, ok := activeByUser[strings.ToLower(users[i].Name)]; ok {
			users[i].Active = true
			users[i].Uptime = active.Uptime
			users[i].Address = active.Address
			users[i].MacAddress = active.MacAddress
		}
	}

	filtered := users[:0]
	for _, user := range users {
		if filters.Search != "" && !strings.Contains(strings.ToLower(user.Name), strings.ToLower(filters.Search)) {
			continue
		}
		if filters.Profile != "" && string(user.Profile) != filters.Profile {
			continue
		}
		filtered = append(filtered, user)
	}

	return inertia.Render("Users/Index", inertia.Props{"users": filtered, "filters": filters})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Users/Create")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreHotspotUser]()
	if err != nil {
		return web.Fail(err)
	}

	passwordHash, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.HotspotUser{
		Name:         form.Name,
		PasswordHash: passwordHash,
		Profile:      form.Profile,
		Disabled:     form.Disabled,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		remote, err := services.From(ctx).MikroTik.CreateUser(ctx, mikrotik.CreateUser{
			Server:   "hotspot1",
			Name:     form.Name,
			Password: form.Password,
			Profile:  string(form.Profile),
			Disabled: strconv.FormatBool(form.Disabled),
		})
		if err != nil {
			return err
		}

		return model.Update(ctx, &user, db.Values{"mikrotik_id": remote.ID})
	})
	if err != nil {
		return failMikroTik(err)
	}

	inertia.Flash(r, "toast", "User hotspot berhasil dibuat.")

	return web.RedirectRoute("users.index")
}

func Edit(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.HotspotUser](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Edit", inertia.Props{"user": user})
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.HotspotUser](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateHotspotUser]()
	if err != nil {
		return web.Fail(err)
	}

	if user.MikrotikID == nil {
		return web.Invalid("mikrotik", "User ini belum tersinkron dengan MikroTik.")
	}

	remote, values, err := updateChanges(r, &user, &form)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &user, values); err != nil {
			return err
		}

		if remote.Empty() {
			return nil
		}

		_, err := services.From(ctx).MikroTik.UpdateUser(ctx, *user.MikrotikID, remote)

		return err
	})
	if err != nil {
		return failMikroTik(err)
	}

	inertia.Flash(r, "toast", "User hotspot berhasil diperbarui.")

	return web.RedirectRoute("users.index")
}

func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.HotspotUser](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Delete(ctx, &user); err != nil {
			return err
		}

		if user.MikrotikID == nil {
			return nil
		}

		return services.From(ctx).MikroTik.DeleteUser(ctx, *user.MikrotikID)
	})
	if err != nil {
		return failMikroTik(err)
	}

	inertia.Flash(r, "toast", "User hotspot berhasil dihapus.")

	return web.RedirectRoute("users.index")
}

func updateChanges(r *web.Request, user *models.HotspotUser, form *UpdateHotspotUser) (mikrotik.UpdateUser, db.Values, error) {
	remote := mikrotik.UpdateUser{}
	values := db.Values{
		"name":     form.Name,
		"profile":  form.Profile,
		"disabled": form.Disabled,
	}

	if form.Name != user.Name {
		remote.Name = &form.Name
	}
	if form.Profile != user.Profile {
		profile := string(form.Profile)
		remote.Profile = &profile
	}
	if form.Disabled != user.Disabled {
		disabled := strconv.FormatBool(form.Disabled)
		remote.Disabled = &disabled
	}
	if form.Password != "" {
		passwordHash, err := hash.Make(r, form.Password)
		if err != nil {
			return mikrotik.UpdateUser{}, nil, err
		}

		values["password_hash"] = passwordHash
		remote.Password = &form.Password
	}

	return remote, values, nil
}

func failMikroTik(err error) *web.Response {
	var apiErr *mikrotik.Error
	if errors.As(err, &apiErr) {
		return web.Invalid("mikrotik", apiErr.Friendly())
	}

	if db.IsUniqueViolation(err) {
		return web.Invalid("name", "Nama user sudah digunakan.")
	}

	return web.Fail(err)
}
