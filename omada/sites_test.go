package omada

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSitesFallsBackToBasicOnOmada64(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/info":
			fmt.Fprint(w, `{"result":{"omadacId":"controller"}}`)
		case "/controller/api/v2/login":
			fmt.Fprint(w, `{"result":{"token":"csrf"}}`)
		case "/controller/api/v2/sites":
			if r.URL.Query().Get("currentPage") != "1" {
				t.Error("legacy endpoint retried on a later page")
			}
			fmt.Fprint(w, `{"errorCode":-1600,"msg":"Unsupported request path."}`)
		case "/controller/api/v2/sites/basic":
			if r.URL.Query().Get("token") != "csrf" || r.URL.Query().Get("currentPageSize") != "100" {
				t.Errorf("missing token or page size: %s", r.URL.RawQuery)
			}
			switch r.URL.Query().Get("currentPage") {
			case "1":
				fmt.Fprint(w, `{"result":{"totalRows":2,"data":[{"id":"home","name":"Home"}]}}`)
			case "2":
				fmt.Fprint(w, `{"result":{"totalRows":2,"data":[{"id":"office","name":"Office"}]}}`)
			default:
				t.Error("unexpected page")
				http.NotFound(w, r)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "user", "password", false)
	if err != nil {
		t.Fatal(err)
	}
	sites, err := client.Sites()
	if err != nil {
		t.Fatal(err)
	}
	if len(sites) != 2 || sites[0].SiteID() != "home" || sites[1].SiteID() != "office" {
		t.Fatalf("unexpected sites: %+v", sites)
	}
}
