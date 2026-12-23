package controller

import (
	"net/http"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/service"
)

// AccountController handles sign-up, login sessions, credential checks, users and API keys.
type AccountController struct {
	auth     *service.AuthService
	sessions *service.SessionService
	users    *service.UserService
	keys     *service.APIKeyService
}

func NewAccountController(auth *service.AuthService, sessions *service.SessionService, users *service.UserService,
	keys *service.APIKeyService) *AccountController {
	return &AccountController{auth: auth, sessions: sessions, users: users, keys: keys}
}

func (c *AccountController) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /coord/auth/verify", c.verify)
	mux.HandleFunc("GET /coord/access", c.access)
	mux.HandleFunc("POST /coord/sessions", c.login)
	mux.HandleFunc("DELETE /coord/sessions", c.logout)
	mux.HandleFunc("POST /coord/users", c.signUp)
	mux.HandleFunc("GET /coord/users", c.listUsers)
	mux.HandleFunc("GET /coord/users/{id}", c.getUser)
	mux.HandleFunc("DELETE /coord/users/{id}", c.deleteUser)
	mux.HandleFunc("POST /coord/users/{id}/keys", c.createKey)
	mux.HandleFunc("GET /coord/users/{id}/keys", c.listKeys)
	mux.HandleFunc("DELETE /coord/users/{id}/keys/{keyId}", c.revokeKey)
}

// verify resolves a session token or API key to its user.
func (c *AccountController) verify(w http.ResponseWriter, r *http.Request) {
	var req model.TokenRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	user, err := c.auth.Verify(r.Context(), req.Token)
	respond(w, http.StatusOK, user, err)
}

func (c *AccountController) access(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	access, err := c.auth.Access(r.Context(), q.Get("user_id"), q.Get("bucket"), q.Get("object_id"), q.Get("path"))
	respond(w, http.StatusOK, access, err)
}

func (c *AccountController) login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	session, err := c.sessions.Login(r.Context(), req)
	respond(w, http.StatusCreated, session, err)
}

func (c *AccountController) logout(w http.ResponseWriter, r *http.Request) {
	var req model.TokenRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil, c.sessions.Logout(r.Context(), req.Token))
}

func (c *AccountController) signUp(w http.ResponseWriter, r *http.Request) {
	var req model.SignUpRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	user, err := c.users.SignUp(r.Context(), req)
	respond(w, http.StatusCreated, user, err)
}

func (c *AccountController) listUsers(w http.ResponseWriter, r *http.Request) {
	limit, err := queryInt(r, "limit", 50)
	if err != nil {
		writeError(w, err)
		return
	}
	offset, err := queryInt(r, "offset", 0)
	if err != nil {
		writeError(w, err)
		return
	}
	users, err := c.users.List(r.Context(), limit, offset)
	respond(w, http.StatusOK, users, err)
}

func (c *AccountController) getUser(w http.ResponseWriter, r *http.Request) {
	user, err := c.users.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user.ToResponse())
}

func (c *AccountController) deleteUser(w http.ResponseWriter, r *http.Request) {
	err := c.users.Delete(r.Context(), r.PathValue("id"), r.URL.Query().Get("acting_user_id"))
	respond(w, http.StatusNoContent, nil, err)
}

// createKey issues an API key for a signed-in user who re-entered their password.
func (c *AccountController) createKey(w http.ResponseWriter, r *http.Request) {
	var req model.CreateKeyRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	key, err := c.keys.CreateForUser(r.Context(), r.PathValue("id"), req)
	respond(w, http.StatusCreated, key, err)
}

func (c *AccountController) listKeys(w http.ResponseWriter, r *http.Request) {
	keys, err := c.keys.List(r.Context(), r.PathValue("id"))
	if keys == nil {
		keys = []model.APIKeyInfo{}
	}
	respond(w, http.StatusOK, keys, err)
}

func (c *AccountController) revokeKey(w http.ResponseWriter, r *http.Request) {
	err := c.keys.Revoke(r.Context(), r.PathValue("id"), r.PathValue("keyId"))
	respond(w, http.StatusNoContent, nil, err)
}
