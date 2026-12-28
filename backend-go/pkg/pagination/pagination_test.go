package pagination

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLinksKeepFiltersAndStopAtLimit(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "https://app.invalid/adminx/api/v1/accounts/users/?page=2&role=a&role=b&online=false", nil)
	if NextURL(c, MaxPage, 10, MaxPage*10+1) != "" || NextURL(c, 2, 10, 20) != "" || PreviousURL(c, 1, 10) != "" {
		t.Fatal("pagination link past boundary")
	}
	for page, link := range map[string]string{"3": NextURL(c, 2, 10, 21), "1": PreviousURL(c, 2, 10)} {
		if link == "" {
			t.Fatal("missing link")
		}
		u, err := url.Parse(link)
		if err != nil || u.Query().Get("page") != page || len(u.Query()["role"]) != 2 || u.Query().Get("online") != "false" || u.Scheme != "https" {
			t.Fatalf("unexpected pagination link %s", link)
		}
	}
	if c.Query("page") != "2" {
		t.Fatal("pagination changed original query")
	}
}
