package servers

import (
	"encoding/json"
	"fmt"
	"strings"
	"net/http"
	"testing"

	"github.com/clo-ru/cloapi-go-client/v2/clo"
	intTesting "github.com/clo-ru/cloapi-go-client/v2/internal/testing"
	"github.com/clo-ru/cloapi-go-client/v2/internal/testing/mocks"
)

func TestServerCreateRequest_BuildRequest(t *testing.T) {
	b := ServerCreateBody{Name: "m"}
	ID := "id"
	req := &ServerCreateRequest{Body: b, ProjectID: ID}
	intTesting.BuildTest(req, http.MethodPost, fmt.Sprintf(serverCreateEndpoint, mocks.MockUrl, ID), b, t)
}

func TestServerCreateBody_JSONUserData(t *testing.T) {
	withData := ServerCreateBody{
		Name:     "srv",
		Image:    "img-id",
		Flavor:   ServerFlavorBody{Ram: 2, Vcpus: 1},
		UserData: "YWJj",
	}
	raw, err := json.Marshal(withData)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"user_data":"YWJj"`) {
		t.Fatalf("expected user_data in JSON, got %s", raw)
	}

	empty := ServerCreateBody{Name: "srv", Image: "img-id", Flavor: ServerFlavorBody{Ram: 2, Vcpus: 1}}
	rawEmpty, err := json.Marshal(empty)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawEmpty), "user_data") {
		t.Fatalf("expected empty user_data to be omitted, got %s", rawEmpty)
	}
}

func TestServerCreateRequest_Make(t *testing.T) {
	intTesting.TestDoRequestCases(
		t,
		[]intTesting.DoTestCase{
			{
				Name:           "Success",
				BodyStringFunc: func() (string, int) { return `{"result":{"id":"sid"}}`, http.StatusOK },
				Req:            &ServerCreateRequest{ProjectID: "id"},
				Expected:       &clo.ResponseCreated{Result: clo.IdResult{ID: "sid"}},
				Actual:         &clo.ResponseCreated{},
			},
			{
				Name:           "Error",
				ShouldFail:     true,
				CheckError:     true,
				BodyStringFunc: func() (string, int) { return "", http.StatusInternalServerError },
				Req:            &ServerCreateRequest{ProjectID: "id"},
			},
		},
	)

}

func TestServerCreateRequest_MakeRetry(t *testing.T) {
	intTesting.ConcurrentRetryTest(&ServerCreateRequest{ProjectID: "id"}, t)
}
