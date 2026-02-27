package main

import (
	"net/http"
	"ports-and-adapters-demo/users"
	inmemory "ports-and-adapters-demo/users/in_memory"
)

func handle(mux *http.ServeMux, prefix string, handler http.Handler) {
	mux.Handle(prefix, http.StripPrefix(prefix, handler))
}

func main() {
	mux := http.NewServeMux()

	handle(mux, "/users", users.NewHandler(inmemory.UserRepositoryInProcessMemory{}))

	http.ListenAndServe("localhost:3000", mux)
}
