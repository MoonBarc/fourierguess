package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"runtime"
)

func jsonResp(w http.ResponseWriter, j any) {
	bytes, err := json.Marshal(j)
	if err != nil {
		panic(err)
	}

	w.Write(bytes)
}

func errResp(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	jsonResp(w, map[string]any{
		"ok":    false,
		"code":  code,
		"error": message,
	})
}

func okResp(w http.ResponseWriter) {
	jsonResp(w, map[string]any{
		"ok": true,
	})
}

func internalServerError(w http.ResponseWriter, err error) {
	log.Printf("INTERNAL SERVER ERROR: %v", err)
	for i := range 3 {
		_, file, line, ok := runtime.Caller(i + 1)
		if ok {
			log.Printf("@ %v:%v", file, line)
		}
	}
	errResp(w, http.StatusInternalServerError, "internal server error")
}

func getIdString(w http.ResponseWriter, r *http.Request, name string) *string {
	id := r.PathValue(name)
	if len(id) == 0 {
		errResp(w, http.StatusBadRequest, "invalid ID")
		return nil
	}
	return &id
}

func getJSONBody[T any](w http.ResponseWriter, r *http.Request) *T {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		errResp(w, http.StatusBadRequest, "failed to read body")
		return nil
	}

	var t T
	err = json.Unmarshal(body, &t)
	if err != nil {
		errResp(w, http.StatusBadRequest, "invalid JSON")
	}

	return &t
}

func encodableCoefficients(coeffs []complex128) [][2]float64 {
	jcoeffs := make([][2]float64, 0, len(coeffs))
	for _, c := range coeffs {
		jcoeffs = append(jcoeffs, [2]float64{real(c), imag(c)})
	}
	return jcoeffs
}
