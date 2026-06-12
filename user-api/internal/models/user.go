package models

import "time"

// dateLayout is the canonical layout used for parsing and formatting
// date-of-birth values (YYYY-MM-DD).
const dateLayout = "2006-01-02"

// CreateUserRequest is the expected payload for creating a new user.
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	Dob  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// UpdateUserRequest is the expected payload for updating an existing user.
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	Dob  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// UserResponse represents a user without a calculated age, returned from
// create/update operations.
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
}

// UserWithAgeResponse represents a user including a dynamically calculated
// age, returned from get/list operations.
type UserWithAgeResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
	Age  int    `json:"age"`
}

// FormatDob formats a time.Time as a YYYY-MM-DD date string.
func FormatDob(t time.Time) string {
	return t.Format(dateLayout)
}

// ParseDob parses a YYYY-MM-DD date string into a time.Time.
func ParseDob(s string) (time.Time, error) {
	return time.Parse(dateLayout, s)
}

// CalculateAge computes the age in whole years of a person born on dob,
// as of the given reference time "now". It correctly accounts for whether
// the person's birthday has occurred yet in the reference year.
func CalculateAge(dob time.Time, now time.Time) int {
	years := now.Year() - dob.Year()

	// If the birthday hasn't occurred yet this year, subtract one year.
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		years--
	}

	if years < 0 {
		return 0
	}
	return years
}
