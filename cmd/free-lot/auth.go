package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"unicode"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/shyun-cc/free-lot/internal/dbutil"
)

type role string

const (
	admin    role = "admin"
	operator role = "operator"
	gate     role = "gate"
	charger  role = "charging"
	reporter role = "reporter"
	owner    role = "owner"
)

type credential struct {
	Token  string   `json:"token"`
	Role   role     `json:"role"`
	LotIDs []string `json:"lotIds"`
	Plate  string   `json:"plate,omitempty"`
}

type access map[[sha256.Size]byte]credential

func loadAccess(adminToken, scopedJSON string) (access, error) {
	validToken := func(token string) bool {
		return len(token) >= 32 && strings.IndexFunc(token, unicode.IsSpace) < 0
	}
	if !validToken(adminToken) {
		return nil, errors.New("FREE_LOT_ADMIN_TOKEN must contain at least 32 characters and no whitespace")
	}
	entries := access{sha256.Sum256([]byte(adminToken)): {Role: admin}}
	if scopedJSON == "" {
		return entries, nil
	}
	var scoped []credential
	if err := json.Unmarshal([]byte(scopedJSON), &scoped); err != nil {
		return nil, errors.New("FREE_LOT_SCOPED_TOKENS must be a JSON array of credentials")
	}
	for _, entry := range scoped {
		if !validToken(entry.Token) || len(entry.LotIDs) == 0 ||
			!slices.Contains([]role{operator, gate, charger, reporter, owner}, entry.Role) {
			return nil, errors.New("invalid scoped credential")
		}
		entry.Plate = dbutil.Plate(entry.Plate)
		if (entry.Role == owner && (len(entry.LotIDs) != 1 || !dbutil.Text(entry.Plate, 32))) ||
			(entry.Role != owner && entry.Plate != "") {
			return nil, errors.New("invalid owner credential scope")
		}
		for _, id := range entry.LotIDs {
			if !dbutil.ValidID(id) {
				return nil, errors.New("invalid lot ID in scoped credential")
			}
		}
		digest := sha256.Sum256([]byte(entry.Token))
		if _, exists := entries[digest]; exists {
			return nil, errors.New("duplicate access credential")
		}
		entry.Token = ""
		entries[digest] = entry
	}
	return entries, nil
}

func (a access) authenticate(r *ghttp.Request) (credential, bool) {
	r.Response.Header().Set("Cache-Control", "no-store")
	scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if strings.EqualFold(scheme, "Bearer") && token != "" {
		if entry, ok := a[sha256.Sum256([]byte(token))]; ok {
			return entry, true
		}
	}
	r.Response.Header().Set("WWW-Authenticate", "Bearer")
	writeJSON(r, http.StatusUnauthorized, map[string]string{"error": "valid bearer credential required"})
	return credential{}, false
}

func (c credential) allows(lot string, roles ...role) bool {
	return c.Role == admin || (slices.Contains(roles, c.Role) && (lot == "" || slices.Contains(c.LotIDs, lot)))
}

func forbidden(r *ghttp.Request) {
	writeJSON(r, http.StatusForbidden, map[string]string{"error": "access denied"})
}

func (a access) require(handle func(*ghttp.Request), roles ...role) func(*ghttp.Request) {
	return func(r *ghttp.Request) {
		entry, ok := a.authenticate(r)
		if !ok {
			return
		}
		if !entry.allows(r.GetRouter("lotID").String(), roles...) {
			forbidden(r)
			return
		}
		handle(r)
	}
}
