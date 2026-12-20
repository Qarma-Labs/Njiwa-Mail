package test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func (e *env) rawBytes(method, path string, hdr map[string]string, body []byte) resp {
	e.t.Helper()
	r := httptest.NewRequest(method, path, bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	return e.roundTrip(r)
}

// Every registered write route must answer malformed, empty or wrongly typed
// JSON with a client error, never 500. Auth, CSRF and missing-resource cases
// sit in TestEveryRouteRequiresAuthAndCSRF and the send-endpoint tests.
func TestWriteRoutesRejectBadJSONWithoutServerError(t *testing.T) {
	e := setup(t)
	k := e.provision("sacas")
	admin := e.user("admin@njiwa.co.tz", "admin")
	bodies := [][]byte{[]byte(`{`), []byte(``), []byte(`[]`), []byte(`{"to":1}`)}
	seen := map[string]bool{}
	checked := 0
	for _, r := range e.h.GetRoutes(true) {
		key := r.Method + " " + r.Path
		if seen[key] || r.Method == "GET" || r.Method == "HEAD" || r.Method == "OPTIONS" || r.Method == "USE" {
			continue
		}
		seen[key] = true
		path := strings.Replace(concrete(r.Path), "/w/nope/", "/w/sacas/", 1)
		hdr := map[string]string{}
		switch {
		case strings.HasPrefix(r.Path, "/admin/v1/"):
			hdr["Cookie"] = admin.cookie
			hdr["X-CSRF-Token"] = admin.csrf
		case strings.HasPrefix(r.Path, "/v1/") && !strings.Contains(r.Path, "/forms/") && !strings.Contains(r.Path, "/chat/") && !strings.Contains(r.Path, "/unsubscribe/"):
			hdr["Authorization"] = "Bearer " + k.live
		}
		for _, body := range bodies {
			res := e.rawBytes(r.Method, path, hdr, body)
			if res.Code >= 500 {
				t.Errorf("%s body %q: %d %s", key, body, res.Code, res.Raw)
			}
		}
		checked++
	}
	if checked < 80 {
		t.Fatalf("only %d write routes checked", checked)
	}
	t.Logf("%d write routes checked", checked)
}

func TestParameterizedReadsOfMissingResourcesAreNotServerErrors(t *testing.T) {
	e := setup(t)
	k := e.provision("sacas")
	admin := e.user("admin@njiwa.co.tz", "admin")
	seen := map[string]bool{}
	checked := 0
	for _, r := range e.h.GetRoutes(true) {
		if r.Method != http.MethodGet || !strings.Contains(r.Path, ":") {
			continue
		}
		key := r.Method + " " + r.Path
		if seen[key] {
			continue
		}
		seen[key] = true
		path := strings.Replace(concrete(r.Path), "/w/nope/", "/w/sacas/", 1)
		hdr := map[string]string{}
		switch {
		case strings.HasPrefix(r.Path, "/admin/v1/"):
			hdr["Cookie"] = admin.cookie
		case strings.HasPrefix(r.Path, "/v1/") && !strings.Contains(r.Path, "/forms/") && !strings.Contains(r.Path, "/chat/") && !strings.Contains(r.Path, "/view/") && !strings.Contains(r.Path, "/t/") && !strings.Contains(r.Path, "/unsubscribe/"):
			hdr["Authorization"] = "Bearer " + k.live
		}
		res := e.raw("GET", path, hdr, nil)
		if res.Code >= 500 {
			t.Errorf("%s missing resource: %d %s", key, res.Code, res.Raw)
		}
		checked++
	}
	if checked < 20 {
		t.Fatalf("only %d parameterized GET routes checked", checked)
	}
}

func TestSendEmailContractCases(t *testing.T) {
	e := setup(t)
	k := e.provision("sacas")
	ok := e.post(k.live, idem("ok"), resetBody(testRcpt))
	if ok.Code != 202 {
		t.Fatalf("correct request: %d %s", ok.Code, ok.Raw)
	}
	id := str(ok.JSON, "id")

	missing := resetBody(testRcpt)
	delete(missing, "to")
	if r := e.post(k.live, idem("miss"), missing); r.Code != 422 {
		t.Fatalf("missing to: %d %s", r.Code, r.Raw)
	}
	badType := resetBody(testRcpt)
	badType["to"] = 1
	if r := e.post(k.live, idem("type"), badType); r.Code != 422 {
		t.Fatalf("invalid type: %d %s", r.Code, r.Raw)
	}
	empty := resetBody("")
	if r := e.post(k.live, idem("empty"), empty); r.Code != 422 {
		t.Fatalf("empty to: %d %s", r.Code, r.Raw)
	}
	if r := e.do("POST", "/v1/emails", k.live, idem("json"), []byte(`{"from":`)); r.Code != 422 {
		t.Fatalf("malformed JSON: %d %s", r.Code, r.Raw)
	}
	if r := e.post("", idem("noauth"), resetBody(testRcpt)); r.Code != 401 {
		t.Fatalf("unauthorized: %d", r.Code)
	}
	if r := e.post(k.liveRead, idem("scope"), resetBody(testRcpt)); r.Code != 403 {
		t.Fatalf("forbidden: %d %s", r.Code, r.Raw)
	}
	if r := e.get(k.live, "00000000-0000-4000-8000-000000000000"); r.Code != 404 {
		t.Fatalf("missing resource: %d", r.Code)
	}
	dup := e.post(k.live, idem("ok"), resetBody(testRcpt))
	if dup.Code != 202 || str(dup.JSON, "id") != id {
		t.Fatalf("duplicate idempotency: %d %s", dup.Code, dup.Raw)
	}
}
