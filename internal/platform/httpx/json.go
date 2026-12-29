package httpx

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// maxBodyBytes caps request bodies. Our requests are tiny, and the cap stops a
// client from making us read a huge body into memory
const maxBodyBytes = 1 << 20 //1 MiB

// WriteJSON sends v as JSON with the given status. It encodes v before writing
// anything so an encoding bug becomes a clean 500 instead of half a response
func WriteJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		Error(w, r, fmt.Errorf("encode response: %w", err))
		return
	}
	writeBody(w, status, body)
}

func writeBody(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(body, '\n'))
}
