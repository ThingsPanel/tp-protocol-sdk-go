package tpprotocolsdkgo

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"regexp"
	"testing"
)

func TestRandomMQTTClientIDFormat(t *testing.T) {
	raw := []byte{0, 1, 2, 3, 4, 5, 0xff, 7, 0xff, 9, 10, 11, 12, 13, 14, 15}
	id, err := randomMQTTClientID(bytes.NewReader(raw))
	if err != nil || id != "00010203-0405-4f07-bf09-0a0b0c0d0e0f" {
		t.Fatalf("unexpected UUID ID format %q, %v", id, err)
	}
}

func TestMQTTClientIDUsesIndependentRandomness(t *testing.T) {
	format := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := make(map[string]bool)
	for i := 0; i < 64; i++ {
		id, err := randomMQTTClientID(rand.Reader)
		if err != nil || !format.MatchString(id) || seen[id] {
			t.Fatal("invalid or repeated random MQTT ID")
		}
		seen[id] = true
	}
	// Constructor sets the generated ID before returning without connecting.
	a := NewMQTTClient("tcp://127.0.0.1:1", "fixture", "synthetic")
	b := NewMQTTClient("tcp://127.0.0.1:1", "fixture", "synthetic")
	if a.initErr != nil || b.initErr != nil {
		t.Fatal("constructor failed")
	}
	ar, br := a.client.OptionsReader(), b.client.OptionsReader()
	if !format.MatchString(ar.ClientID()) || !format.MatchString(br.ClientID()) || ar.ClientID() == br.ClientID() {
		t.Fatal("unexpected Paho client ID")
	}
	if ar.Username() != "fixture" || !ar.AutoReconnect() {
		t.Fatal("changed existing client settings")
	}
}
func TestEntropyFailureFailsEveryOperationBeforeBroker(t *testing.T) {
	c := newMQTTClient("tcp://127.0.0.1:1", "fixture", "synthetic", bytes.NewReader([]byte{1, 2, 3}))
	if c.client != nil || !errors.Is(c.initErr, io.ErrUnexpectedEOF) {
		t.Fatal("entropy failure must not create MQTT client")
	}
	for _, err := range []error{c.Connect(), c.Publish("fixture", "payload", 1), c.Subscribe("fixture", nil, 1), c.SendStatus("fixture", "1")} {
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("expected stored entropy error, got %v", err)
		}
	}
}
