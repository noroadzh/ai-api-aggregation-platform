package httpserver_test

import (
	"net/http"
	"testing"
)

func TestImagesEditsAndSpeechRequireAuth(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()

	res, err := http.Post(ts.URL+"/v1/images/edits", "multipart/form-data; boundary=x", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("edits status=%d", res.StatusCode)
	}

	res2, err := http.Post(ts.URL+"/v1/audio/speech", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("speech status=%d", res2.StatusCode)
	}
}
