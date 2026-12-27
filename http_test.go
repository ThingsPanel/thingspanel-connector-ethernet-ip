package main

import (
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPEntryPoints(t *testing.T) {
	info := sdk.ConnectorInfo{ServiceIdentifier: "fixture", InstanceID: "fixture"}
	s := sdk.NewServer(info, newHandler(info))
	for _, url := range []string{"/health", "/api/v1/form/config?form_type=SVCR"} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", url, w.Code, w.Body.String())
		}
	}
}
