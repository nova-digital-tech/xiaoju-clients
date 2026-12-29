package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"
)

// requests and received map a message type to its Go type, for messages the
// client sends and for those it receives (replies and pushes).
var requests = map[string]func() any{
	TypeHello:       func() any { return &Hello{} },
	TypePing:        func() any { return &Head{} },
	TypeMatch:       func() any { return &Match{} },
	TypeCancelMatch: func() any { return &Head{} },
	TypeCreateRoom:  func() any { return &CreateRoom{} },
	TypeJoinRoom:    func() any { return &JoinRoom{} },
	TypeReady:       func() any { return &Ready{} },
	TypeUpdateRoom:  func() any { return &UpdateRoom{} },
	TypeStartRoom:   func() any { return &Head{} },
	TypeLeaveRoom:   func() any { return &Head{} },
	TypeCloseRoom:   func() any { return &Head{} },
	TypeMove:        func() any { return &MoveRequest{} },
	TypeSync:        func() any { return &Sync{} },
	TypeGetGame:     func() any { return &Head{} },
	TypeResign:      func() any { return &Head{} },
	TypeQuit:        func() any { return &Head{} },
	TypeAsk:         func() any { return &Ask{} },
	TypeWithdrawAsk: func() any { return &Head{} },
	TypeAnswer:      func() any { return &Answer{} },
	TypeChat:        func() any { return &ChatRequest{} },
	TypeMuteChat:    func() any { return &MuteChat{} },
}

var received = map[string]func() any{
	TypeHelloOK:        func() any { return &HelloOK{} },
	TypeError:          func() any { return &Error{} },
	TypePong:           func() any { return &Pong{} },
	TypeQueued:         func() any { return &Queued{} },
	TypeMatchCancelled: func() any { return &Head{} },
	TypeRoom:           func() any { return &RoomMsg{} },
	TypeRoomLeft:       func() any { return &Head{} },
	TypeRoomClosed:     func() any { return &Head{} },
	TypeGameStart:      func() any { return &GameMsg{} },
	TypeGame:           func() any { return &GameMsg{} },
	TypeMove:           func() any { return &Move{} },
	TypeSteps:          func() any { return &Steps{} },
	TypePresence:       func() any { return &Presence{} },
	TypeAsked:          func() any { return &Asked{} },
	TypeAskClosed:      func() any { return &AskClosed{} },
	TypeTakeback:       func() any { return &Takeback{} },
	TypeChat:           func() any { return &Chat{} },
	TypeChatMuted:      func() any { return &ChatMuted{} },
	TypeGameEnd:        func() any { return &GameEnd{} },
}

// TestExamplesParse decodes every example of spec/ws-examples.json into its Go
// type, rejecting unknown fields, and checks that encoding it again gives the
// same JSON: no field is lost, renamed or changed in kind.
func TestExamplesParse(t *testing.T) {
	data, err := os.ReadFile("../../spec/ws-examples.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Protocol int `json:"protocol"`
		Examples []struct {
			Name    string          `json:"name"`
			Kind    string          `json:"kind"`
			Message json.RawMessage `json:"message"`
		} `json:"examples"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if file.Protocol != Version {
		t.Fatalf("examples are for protocol %d, client speaks %d", file.Protocol, Version)
	}
	if len(file.Examples) == 0 {
		t.Fatal("no examples")
	}
	seen := map[string]bool{}
	for _, ex := range file.Examples {
		var head Head
		if err := json.Unmarshal(ex.Message, &head); err != nil {
			t.Errorf("%s: %v", ex.Name, err)
			continue
		}
		types := received
		if ex.Kind == "request" {
			types = requests
		}
		newMsg, ok := types[head.Type]
		if !ok {
			t.Errorf("%s: no Go type for %s %q", ex.Name, ex.Kind, head.Type)
			continue
		}
		seen[ex.Kind+" "+head.Type] = true
		msg := newMsg()
		dec := json.NewDecoder(bytes.NewReader(ex.Message))
		dec.DisallowUnknownFields()
		if err := dec.Decode(msg); err != nil {
			t.Errorf("%s: %v", ex.Name, err)
			continue
		}
		again, err := json.Marshal(msg)
		if err != nil {
			t.Fatalf("%s: %v", ex.Name, err)
		}
		var want, got any
		json.Unmarshal(ex.Message, &want)
		json.Unmarshal(again, &got)
		if !reflect.DeepEqual(want, got) {
			t.Errorf("%s: round trip differs\n want %s\n  got %s", ex.Name, ex.Message, again)
		}
	}
	// Every Go type is checked by at least one example.
	for typ := range requests {
		if !seen["request "+typ] {
			t.Errorf("no request example for %q", typ)
		}
	}
	for typ := range received {
		if !seen["reply "+typ] && !seen["push "+typ] {
			t.Errorf("no reply or push example for %q", typ)
		}
	}
}

func TestSetID(t *testing.T) {
	m := &MoveRequest{Head: Head{Type: TypeMove}, Seq: 3, Move: "h2e2"}
	m.SetID("c9")
	b, _ := json.Marshal(m)
	if want := `{"type":"move","id":"c9","seq":3,"move":"h2e2"}`; string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestReceivedMatchesTypes(t *testing.T) {
	want := map[string]bool{}
	for typ := range received {
		want[typ] = true
	}
	if !reflect.DeepEqual(Received, want) {
		t.Fatalf("Received = %v, want %v", Received, want)
	}
}

func TestShown(t *testing.T) {
	for _, c := range []struct {
		err  error
		code string
		ok   bool
	}{
		{nil, "", false},
		{&Error{Code: CodeUnauthorized}, CodeUnauthorized, false},
		{&Error{Code: "room-full"}, "room-full", true},
		{errors.New("time-out"), CodeUnavailable, true},
	} {
		if code, ok := Shown(c.err); code != c.code || ok != c.ok {
			t.Errorf("Shown(%v) = %q, %v; want %q, %v", c.err, code, ok, c.code, c.ok)
		}
	}
}
