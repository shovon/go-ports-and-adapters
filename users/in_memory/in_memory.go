package inmemory

import (
	"errors"
	"ports-and-adapters-demo/users"
)

type UserRepositoryInProcessMemory struct {
}

var _ users.UsersRepository = UserRepositoryInProcessMemory{}

var ErrNotImplemented = errors.New("not implemented")

func (u UserRepositoryInProcessMemory) CreateUser(user users.NewUserObject) (users.ID, error) {
	return "", ErrNotImplemented
}

func (u UserRepositoryInProcessMemory) FindByID(id users.ID) (users.User, error) {
	return users.User{}, ErrNotImplemented
}

func (u UserRepositoryInProcessMemory) FindAll(query users.Query) ([]users.User, error) {
	return nil, ErrNotImplemented
}

func (u UserRepositoryInProcessMemory) Delete(id users.ID) error {
	return ErrNotImplemented
}

func (u UserRepositoryInProcessMemory) Update(id users.ID, user users.EditUserobject) error {
	return ErrNotImplemented
}
