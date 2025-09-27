package user

import "time"

type User struct {
	UUID      string
	Name      string
	Email     string
	Phone     string
	BirthDate time.Time
}
