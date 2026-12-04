package soap

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExplicitSOAPAction(t *testing.T) {
	const namespace = "https://example.test/service"
	cases := []struct {
		name      string
		action    string
		excludeNS bool
		want      string
	}{
		{"absolute HTTP action", namespace + "/Get", false, namespace + "/Get"},
		{"absolute action in another namespace", "https://actions.example.test/Get", false, "https://actions.example.test/Get"},
		{"URN action", "urn:example:Get", false, "urn:example:Get"},
		{"relative action", "Get", false, namespace + "/Get"},
		{"relative action without namespace", "Get", true, "Get"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got, want := r.Header.Get("SOAPAction"), fmt.Sprintf("%q", tc.want); got != want {
					t.Errorf("SOAPAction = %q, want %q", got, want)
				}
				io.WriteString(w, "<Envelope><Body/></Envelope>")
			}))
			defer server.Close()
			client := &Client{
				URL:                    server.URL,
				Namespace:              namespace,
				ExcludeActionNamespace: tc.excludeNS,
			}
			if err := client.RoundTripWithAction(tc.action, &struct{}{}, nil); err != nil {
				t.Fatal(err)
			}
			if _, err := client.RoundTripMIME(tc.action, &struct{}{}, nil, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}
