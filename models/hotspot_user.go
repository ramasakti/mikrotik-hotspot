package models

import (
	"time"

	"go.laravel.com/model"
)

type Profile string

const (
	ProfileSiswa   Profile = "siswa"
	ProfileGuru    Profile = "guru"
	ProfileAdmin   Profile = "admin"
	ProfileDefault Profile = "default"
)

func (p Profile) Valid() bool {
	switch p {
	case ProfileSiswa, ProfileGuru, ProfileAdmin:
		return true
	}

	return false
}

type HotspotUser struct {
	model.Model

	ID           int64     `json:"id"`
	MikrotikID   *string   `json:"mikrotik_id"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
	Profile      Profile   `json:"profile"`
	Disabled     bool      `json:"disabled" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
