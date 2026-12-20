package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Counts struct {
	Siswa int `json:"siswa"`
	Guru  int `json:"guru"`
	Admin int `json:"admin"`
}

func Show(r *web.Request) *web.Response {
	counts, err := profileCounts(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{"counts": counts})
}

func profileCounts(r *web.Request) (Counts, error) {
	siswa, err := countProfile(r, models.ProfileSiswa)
	if err != nil {
		return Counts{}, err
	}

	guru, err := countProfile(r, models.ProfileGuru)
	if err != nil {
		return Counts{}, err
	}

	admin, err := countProfile(r, models.ProfileAdmin)
	if err != nil {
		return Counts{}, err
	}

	return Counts{Siswa: siswa, Guru: guru, Admin: admin}, nil
}

func countProfile(r *web.Request, profile models.Profile) (int, error) {
	return model.Query[models.HotspotUser]().WhereEq("profile", profile).Count(r)
}
