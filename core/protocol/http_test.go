package protocol

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

// endpoints maps each HTTP endpoint with a body to the Go types of its request and its
// reply, nil for none.
var endpoints = map[string]struct{ request, reply func() any }{
	"POST /v1/auth/one-tap":           {of[CredentialRequest], of[Session]},
	"POST /v1/auth/sms/send":          {of[SmsSendRequest], of[SmsSent]},
	"POST /v1/auth/sms/login":         {of[SmsCodeRequest], of[Session]},
	"POST /v1/auth/wechat":            {of[WechatCodeRequest], of[Session]},
	"POST /v1/auth/qq":                {of[CredentialRequest], of[Session]},
	"POST /v1/auth/logout":            {},
	"GET /v1/me":                      {nil, of[Me]},
	"PATCH /v1/me":                    {of[UpdateMe], of[Me]},
	"DELETE /v1/me":                   {},
	"POST /v1/me/bindings/phone":      {of[SmsCodeRequest], of[Me]}, // or a CredentialRequest
	"POST /v1/me/bindings/wechat":     {of[WechatCodeRequest], of[Me]},
	"POST /v1/me/bindings/qq":         {of[CredentialRequest], of[Me]},
	"DELETE /v1/me/bindings/{method}": {nil, of[Me]},
	"GET /v1/players/{id}":            {nil, of[PublicProfile]},
	"GET /v1/modes":                   {nil, of[Modes]},
	"GET /v1/records":                 {nil, of[RecordPage]},
	"POST /v1/records":                {of[RecordInput], of[Record]},
	"GET /v1/records/{id}":            {nil, of[Record]},
	"PATCH /v1/records/{id}":          {of[RecordRename], of[Record]},
	"DELETE /v1/records/{id}":         {},
	"POST /v1/reports":                {of[ReportRequest], nil},
	"GET /v1/app/version":             {nil, of[AppVersion]},
}

func of[T any]() any { return new(T) }

// TestHTTPExamplesParse is TestExamplesParse for spec/http-examples.json, which the server
// checks its endpoints against.
func TestHTTPExamplesParse(t *testing.T) {
	data, err := os.ReadFile("../../spec/http-examples.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Examples []struct {
			Name, Method, Path string
			Status             int
			Request, Response  json.RawMessage
		}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	// check decodes raw into a value of create's type and writes it back.
	check := func(name string, raw json.RawMessage, create func() any) {
		if (raw == nil) != (create == nil) {
			t.Errorf("%s: body %s, but the client has a type for it: %v", name, raw, create != nil)
			return
		}
		if raw == nil {
			return
		}
		v := create()
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(v); err != nil {
			t.Errorf("%s: %v", name, err)
			return
		}
		again, _ := json.Marshal(v)
		var want, got any
		json.Unmarshal(raw, &want)
		json.Unmarshal(again, &got)
		if e, ok := v.(*Error); ok && e.Code != "" {
			delete(got.(map[string]any), "type") // of the WebSocket form only
		}
		if !reflect.DeepEqual(want, got) {
			t.Errorf("%s: round trip differs\n want %s\n  got %s", name, raw, again)
		}
	}
	seen := map[string]bool{}
	for _, ex := range file.Examples {
		op := ex.Method + " " + ex.Path
		types, ok := endpoints[op]
		if !ok {
			t.Errorf("%s: no Go types for %s", ex.Name, op)
			continue
		}
		if strings.Contains(string(ex.Request), `"credential"`) {
			types.request = of[CredentialRequest]
		}
		if ex.Status >= 400 {
			types.reply = of[Error]
		} else {
			seen[op] = true
		}
		check(ex.Name+" request", ex.Request, types.request)
		check(ex.Name+" reply", ex.Response, types.reply)
	}
	for op := range endpoints {
		if !seen[op] {
			t.Errorf("no example of %s", op)
		}
	}
}

// The masked phone is optional both ways: an answer without it reads as empty,
// and an account without it writes no field.
func TestMeMaskedPhone(t *testing.T) {
	const rest = `"id":"u_1","number":"K7M3PQ9","name":"n","avatar":null,"bindings":["phone"],"ratings":{}`
	for body, want := range map[string]string{
		`{` + rest + `}`:                                "",
		`{` + rest + `,"maskedPhone":""}`:               "",
		`{` + rest + `,"maskedPhone":"138****5678"}`:    "138****5678",
		`{` + rest + `,"maskedPhone":"+65 ****5678"}`:   "+65 ****5678",
		`{` + rest + `,"maskedPhone":"+8613812345678"}`: "+8613812345678", // kept as sent; the page refuses to show it
	} {
		var me Me
		if err := json.Unmarshal([]byte(body), &me); err != nil || me.MaskedPhone != want {
			t.Errorf("%s: %q %v, want %q", body, me.MaskedPhone, err, want)
		}
		if out, _ := json.Marshal(me); (want == "") == bytes.Contains(out, []byte("maskedPhone")) {
			t.Errorf("written back: %s", out)
		}
		if c := me.Clone(); c.MaskedPhone != want {
			t.Errorf("clone: %q", c.MaskedPhone)
		}
	}
}
