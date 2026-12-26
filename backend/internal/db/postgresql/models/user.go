// Package models has a struct for each table, in its own file. They only describe
// a row. Queries are in the queries folder, and nothing outside db/postgresql uses
// these structs.
package models

type User struct {
	ID         int64
	FirstName  string
	LastName   string
	Email      string
	Phone      string
	City       string
	SMSOptIn   bool
	EmailOptIn bool
}
