package storage

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	"hostnow/core/internal/auth"
)

const (
	GuestPath         = "/_hostnow/api/store/"
	HeaderIdempotency = "X-HostNow-Idempotency-Key"
)

var errMediaType = errors.New("expected application/json")

func (s *Store) GuestHandler(manager *auth.Manager) http.Handler {
	bySession := auth.NewIPRateLimiter(s.manifest.Limits.RateLimitPerSec, time.Second)
	byIP := auth.NewIPRateLimiter(s.manifest.Limits.RateLimitPerSec, time.Second)
	mux := http.NewServeMux()
	handle := func(w http.ResponseWriter, r *http.Request) {
		session, ok := auth.SessionFromContext(r.Context())
		if !ok || session.Role != auth.RoleGuest {
			WriteError(w, ErrForbidden)
			return
		}
		now := time.Now()
		if !bySession.Allow(session.ID, now) || !byIP.Allow(manager.ClientIP(r), now) {
			w.Header().Set("Retry-After", "1")
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "store rate limit exceeded"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
		defer cancel()
		s.ServeRecords(w, r.WithContext(ctx), Identity{RunID: session.RunID, SessionID: session.ID}, "")
	}
	mux.HandleFunc(GuestPath+"{collection}", handle)
	mux.HandleFunc(GuestPath+"{collection}/{record}", handle)
	return manager.RequireGuestSession(mux)
}

// ServeRecords implements the common JSON record protocol. Its callers supply
// the identity from their own trust boundary.
func (s *Store) ServeRecords(w http.ResponseWriter, r *http.Request, who Identity, runFilter string) {
	collection, id := r.PathValue("collection"), r.PathValue("record")
	if id != "" {
		var err error
		id, err = canonicalUUID(id)
		if err != nil {
			WriteError(w, ErrBadRequest)
			return
		}
	}
	if r.Method == http.MethodGet {
		opts := Filter{RunID: runFilter, ID: id}
		var err error
		query := r.URL.Query()
		if raw := query.Get("since"); raw != "" {
			opts.Since, err = strconv.ParseUint(raw, 10, 64)
			if err != nil {
				WriteError(w, ErrBadRequest)
				return
			}
		}
		if raw := query.Get("cursor"); raw != "" {
			opts.After, err = strconv.ParseInt(raw, 10, 64)
			if err != nil {
				WriteError(w, ErrBadRequest)
				return
			}
		}
		if raw := query.Get("limit"); raw != "" {
			opts.Limit, err = strconv.Atoi(raw)
			if err != nil {
				WriteError(w, ErrBadRequest)
				return
			}
		}
		page, err := s.List(r.Context(), who, collection, opts)
		if err != nil {
			WriteError(w, err)
			return
		}
		if id != "" {
			if len(page.Records) == 0 {
				WriteError(w, ErrNotFound)
				return
			}
			writeJSON(w, http.StatusOK, page.Records[0])
			return
		}
		writeJSON(w, http.StatusOK, page)
		return
	}

	var operation Operation
	switch {
	case r.Method == http.MethodPost && id == "":
		operation = Insert
	case r.Method == http.MethodPut && id != "":
		operation = Replace
	case r.Method == http.MethodDelete && id != "":
		operation = Delete
	default:
		if id == "" {
			w.Header().Set("Allow", "GET, POST")
		} else {
			w.Header().Set("Allow", "GET, PUT, DELETE")
		}
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	change := Mutation{Operation: operation, RecordID: id, Key: r.Header.Get(HeaderIdempotency)}
	if operation != Delete {
		contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if contentType != "application/json" {
			WriteError(w, errMediaType)
			return
		}
	}
	var err error
	change.Payload, err = io.ReadAll(http.MaxBytesReader(w, r.Body, int64(s.manifest.Limits.MaxPayloadKB)*1024))
	if err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			err = ErrPayloadTooLarge
		} else {
			err = ErrBadRequest
		}
		WriteError(w, err)
		return
	}
	if operation == Delete && len(change.Payload) != 0 {
		WriteError(w, ErrBadRequest)
		return
	}
	result, err := s.Write(r.Context(), who, collection, change)
	if err != nil {
		WriteError(w, err)
		return
	}
	status := http.StatusOK
	if operation == Insert && !result.Replayed {
		status = http.StatusCreated
	}
	writeJSON(w, status, result)
}

func WriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "site storage error"
	switch {
	case errors.Is(err, ErrPublication):
		status, message = http.StatusConflict, ErrPublication.Error()
	case errors.Is(err, ErrBadRequest):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, ErrNotFound):
		status, message = http.StatusNotFound, ErrNotFound.Error()
	case errors.Is(err, ErrForbidden):
		status, message = http.StatusForbidden, ErrForbidden.Error()
	case errors.Is(err, ErrFrozen):
		status, message = http.StatusLocked, ErrFrozen.Error()
	case errors.Is(err, ErrTicketState):
		status, message = http.StatusConflict, ErrTicketState.Error()
	case errors.Is(err, ErrConflict):
		status, message = http.StatusConflict, ErrConflict.Error()
	case errors.Is(err, ErrPayloadTooLarge):
		status, message = http.StatusRequestEntityTooLarge, ErrPayloadTooLarge.Error()
	case errors.Is(err, errMediaType):
		status, message = http.StatusUnsupportedMediaType, errMediaType.Error()
	case errors.Is(err, ErrQuota):
		status, message = http.StatusTooManyRequests, ErrQuota.Error()
	case errors.Is(err, ErrFull):
		status, message = http.StatusInsufficientStorage, ErrFull.Error()
	case errors.Is(err, ErrBusy), errors.Is(err, context.DeadlineExceeded):
		status, message = http.StatusServiceUnavailable, ErrBusy.Error()
		w.Header().Set("Retry-After", "1")
	}
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
