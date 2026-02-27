package users

import "errors"

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type (
	ID            string
	NewUserObject struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	Query          any
	EditUserobject NewUserObject
)

var ErrNotFound = errors.New("not found")

// UsersRepository serves as a "port" in the "ports and adapters pattern".
type UsersRepository interface {
	CreateUser(NewUserObject) (ID, error)
	FindByID(ID) (User, error)
	FindAll(Query) ([]User, error)
	Delete(ID) error

	// Update updates a specific user in the repository.
	//
	// Here's the fucking problem. What if I need to only send in a delta? this
	// thing does not support that; it expects whole fucking document.
	//
	// The question is: is this really a big problem?
	Update(ID, EditUserobject) error
}
