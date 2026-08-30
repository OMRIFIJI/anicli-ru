package kodik

import (
	"net/url"
	"testing"
)

func TestGetApiPayloadSupportsCurrentVInfo(t *testing.T) {
	body := []byte(`
var domain = "animego.me";
var d_sign = "d-sign";
var pd = "kodikplayer.com";
var pd_sign = "pd-sign";
var ref = "https://animego.me/?a=1&b=2";
var ref_sign = "ref-sign";
var vInfo = {};
vInfo.type = 'seria';
vInfo.hash = 'hash-value';
vInfo.id = '123';
`)

	payload, err := NewKodik().getApiPayload(body)
	if err != nil {
		t.Fatal(err)
	}
	values, err := url.ParseQuery(string(payload))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"d": "animego.me", "d_sign": "d-sign", "pd": "kodikplayer.com",
		"pd_sign": "pd-sign", "ref": "https://animego.me/?a=1&b=2",
		"ref_sign": "ref-sign", "type": "seria", "hash": "hash-value", "id": "123",
	}
	for key, expected := range want {
		if got := values.Get(key); got != expected {
			t.Errorf("payload[%q] = %q, want %q", key, got, expected)
		}
	}
}

func TestGetApiPayloadSupportsLegacyVideoInfo(t *testing.T) {
	body := []byte(`
var domain = "animego.org";
var d_sign = "1";
var pd = "kodik.info";
var pd_sign = "2";
var ref = "https://animego.org";
var ref_sign = "3";
videoInfo.type = 'video';
videoInfo.hash = 'legacy-hash';
videoInfo.id = '42';
`)

	if _, err := NewKodik().getApiPayload(body); err != nil {
		t.Fatal(err)
	}
}
