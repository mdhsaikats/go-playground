package handler

import "net/http"

func GetServerhealth(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Server is healty"))
}
