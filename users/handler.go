package users

import (
	"encoding/json"
	"errors"
	"net/http"
)

type handler struct {
	repo UsersRepository
}

func NewHandler(r UsersRepository) http.Handler {
	return handler{repo: r}
}

var _ http.Handler = handler{}

func setAsJSON(h http.Header) {
	h.Set("Content-Type", "application/json")
}

func notImplemented(w http.ResponseWriter) {
	setAsJSON(w.Header())
	w.WriteHeader(501)
	w.Write([]byte(`{"error":"not implemented"}`))
}

func badRequest(w http.ResponseWriter) {
	setAsJSON(w.Header())
	w.WriteHeader(400)
	w.Write([]byte(`{"error":"bad request"}`))
}

func internalServiceError(w http.ResponseWriter) {
	setAsJSON(w.Header())
	w.WriteHeader(500)
	w.Write([]byte(`{"error":"internal service error"}`))
}

func notFoundError(w http.ResponseWriter) {
	setAsJSON(w.Header())
	w.WriteHeader(404)
	w.Write([]byte(`{"error":"not found"}`))
}

func ok(w http.ResponseWriter) {
	setAsJSON(w.Header())
	w.WriteHeader(200)
	w.Write([]byte(`{"message":"ok"}`))
}

func (u handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /", u.create)
	mux.HandleFunc("GET /{id}", u.findById)
	mux.HandleFunc("GET /", u.findAll)
	mux.HandleFunc("DELETE /{id}", u.delete)
	mux.HandleFunc("PUT /{id}", u.update)

	mux.ServeHTTP(w, r)
}

func (u handler) create(w http.ResponseWriter, r *http.Request) {
	var details NewUserObject
	err := json.NewDecoder(r.Body).Decode(&details)
	defer r.Body.Close()
	if err != nil {
		badRequest(w)
		return
	}
	id, err := u.repo.CreateUser(details)
	if err != nil {
		internalServiceError(w)
		return
	}
	user, err := u.repo.FindByID(id)
	if err != nil {
		// What if the error because the user associated with the ID is not
		// found? Still an internal service error. How the hell did we get to
		// this stage?
		internalServiceError(w)
		return
	}

	setAsJSON(w.Header())
	w.WriteHeader(200)
	// TODO: handle the exception
	json.NewEncoder(w).Encode(user)
}

func (u handler) findById(w http.ResponseWriter, r *http.Request) {
	user, err := u.repo.FindByID(ID(r.PathValue("id")))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			notFoundError(w)
			return
		}
		internalServiceError(w)
		return
	}
	// TODO: handle the exception
	json.NewEncoder(w).Encode(user)
}

func (u handler) findAll(w http.ResponseWriter, r *http.Request) {
	users, err := u.repo.FindAll(r.URL.Query())
	if err != nil {
		internalServiceError(w)
		return
	}
	// TODO: handle the exception
	json.NewEncoder(w).Encode(users)
}

func (u handler) delete(w http.ResponseWriter, r *http.Request) {
	err := u.repo.Delete(ID(r.PathValue("id")))
	if err != nil {
		internalServiceError(w)
		return
	}
	ok(w)
}

func (u handler) update(w http.ResponseWriter, r *http.Request) {
	var details EditUserobject
	err := json.NewDecoder(r.Body).Decode(&details)
	if err != nil {
		badRequest(w)
		return
	}
	err = u.repo.Update(ID(r.PathValue("id")), details)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			notFoundError(w)
			return
		}
		internalServiceError(w)
		return
	}
	ok(w)
}
